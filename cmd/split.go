package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/onozaty/filep/split/splitter"
	"github.com/spf13/cobra"
)

func newSplitCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "split",
		Short: "Split files into numbered parts",
		RunE: func(cmd *cobra.Command, args []string) error {
			flags := cmd.Flags()
			input, _ := flags.GetString("input")
			output, _ := flags.GetString("output")
			recursive, _ := flags.GetBool("recursive")
			encoding, _ := flags.GetString("encoding")
			unit, number, err := getFlagCountingTypeWithNumber(flags)
			if err != nil {
				return err
			}

			digits, _ := flags.GetInt("digits")

			if number < 1 {
				return fmt.Errorf("number must be greater than or equal to 1")
			}
			if digits < 1 || digits > splitter.MaxDigits {
				return fmt.Errorf("digits must be between 1 and %d", splitter.MaxDigits)
			}

			// 引数の解析に成功した時点で、エラーが起きてもUsageは表示しない
			cmd.SilenceUsage = true

			var s *splitter.Splitter
			switch unit {
			case Bytes:
				s, err = splitter.NewByteSplitter(number, digits)
			case Chars:
				s, err = splitter.NewCharSplitter(number, digits, encoding)
			case Lines:
				s, err = splitter.NewLineSplitter(number, digits, encoding)
			}
			if err != nil {
				return err
			}

			if err := validateSplitOutput(input, output, recursive); err != nil {
				return err
			}
			return handle(input, output, s.Split, recursive)
		},
	}

	cmd.Flags().StringP("input", "i", "", "Input file/dir path.")
	cmd.MarkFlagRequired("input")
	cmd.Flags().StringP("output", "o", "", "Output file prefix or directory.")
	cmd.MarkFlagRequired("output")
	cmd.Flags().Int64P("byte", "b", 0, "Bytes per part.")
	cmd.Flags().Int64P("char", "c", 0, "Characters per part.")
	cmd.Flags().Int64P("line", "l", 0, "Lines per part.")
	cmd.Flags().Int("digits", 3, "Minimum number of digits in the part number.")
	cmd.Flags().Bool("recursive", false, "Recursively traverse the input dir.")
	cmd.Flags().String("encoding", "UTF-8", "Encoding.")
	return cmd
}

func validateSplitOutput(input, output string, recursive bool) error {
	if output == "" {
		return fmt.Errorf("output must not be empty")
	}
	src, err := os.Stat(input)
	if err != nil || !src.IsDir() {
		return err
	}

	dest, err := os.Stat(output)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if dest != nil && !dest.IsDir() {
		return fmt.Errorf("output must be a directory: %s", output)
	}
	if !recursive || (dest != nil && os.SameFile(src, dest)) {
		return nil
	}

	// handleFiles reads each directory as it reaches it. Nesting in either
	// direction can write parts into a directory the walk has yet to visit.
	if dest == nil {
		output = filepath.Dir(filepath.Clean(output))
	} else if inside, err := splitDirectoryContains(dest, input); err != nil {
		return err
	} else if inside {
		return fmt.Errorf("recursive input must not be inside the output directory")
	}
	inside, err := splitDirectoryContains(src, output)
	if err != nil {
		return err
	}
	if inside {
		return fmt.Errorf("recursive output must not be inside the input directory")
	}
	return nil
}

// splitDirectoryContains includes the directory itself.
func splitDirectoryContains(ancestor os.FileInfo, path string) (bool, error) {
	dir, err := filepath.Abs(path)
	if err != nil {
		return false, err
	}
	dir, err = filepath.EvalSymlinks(dir)
	if err != nil {
		return false, err
	}
	for {
		info, err := os.Stat(dir)
		if err != nil {
			return false, err
		}
		if os.SameFile(ancestor, info) {
			return true, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return false, nil
		}
		dir = parent
	}
}
