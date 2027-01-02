package splitter

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"

	enc "github.com/onozaty/filep/encoding"
	"golang.org/x/text/encoding"
	"golang.org/x/text/transform"
)

type Splitter struct {
	size     int64
	encoding encoding.Encoding
	lines    bool
}

func NewByteSplitter(size int64) (*Splitter, error) {
	return newSplitter(size, nil, false)
}

func NewCharSplitter(size int64, encodingName string) (*Splitter, error) {
	charset, err := enc.Encoding(encodingName)
	if err != nil {
		return nil, err
	}
	return newSplitter(size, charset, false)
}

func NewLineSplitter(size int64, encodingName string) (*Splitter, error) {
	charset, err := enc.Encoding(encodingName)
	if err != nil {
		return nil, err
	}
	return newSplitter(size, charset, true)
}

func newSplitter(size int64, charset encoding.Encoding, lines bool) (*Splitter, error) {
	if size < 1 {
		return nil, fmt.Errorf("part size must be greater than 0")
	}
	return &Splitter{size: size, encoding: charset, lines: lines}, nil
}

// Split writes prefix.001, prefix.002, ... without replacing existing files.
func (s *Splitter) Split(inputPath, prefix string) error {
	if s.size == 0 {
		return fmt.Errorf("uninitialized splitter")
	}
	input, err := os.Open(inputPath)
	if err != nil {
		return err
	}
	defer input.Close()

	var source io.Reader = input
	if s.encoding != nil {
		source = s.encoding.NewDecoder().Reader(input)
	}
	reader := bufio.NewReader(source)
	for part := 1; ; part++ {
		// Only create a part when there is input left to put in it.
		if _, err := reader.Peek(1); err == io.EOF {
			return nil
		} else if err != nil {
			return err
		}

		name := fmt.Sprintf("%s.%03d", prefix, part)
		out, err := os.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0666)
		if err != nil {
			return err
		}
		writeErr := s.writePart(reader, out)
		if err := errors.Join(writeErr, out.Close()); err != nil {
			// O_EXCL ensures this part was created by this invocation.
			return errors.Join(err, os.Remove(name))
		}
	}
}

func (s *Splitter) writePart(reader *bufio.Reader, out io.Writer) error {
	if s.encoding == nil {
		_, err := io.Copy(out, io.LimitReader(reader, s.size))
		return err
	}

	encoder := transform.NewWriter(out, s.encoding.NewEncoder())
	writer := bufio.NewWriter(encoder)
	for remaining := s.size; remaining > 0; {
		c, _, err := reader.ReadRune()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if _, err := writer.WriteRune(c); err != nil {
			return err
		}
		if !s.lines || c == '\n' {
			remaining--
		}
	}
	if err := writer.Flush(); err != nil {
		return err
	}
	return encoder.Close()
}
