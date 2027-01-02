package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/onozaty/filep/test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/text/encoding/japanese"
)

func executeSplit(input, output string, flags ...string) error {
	cmd := newRootCmd()
	cmd.SetArgs(append([]string{"split", "-i", input, "-o", output}, flags...))
	return cmd.Execute()
}

func TestSplitCmd_File(t *testing.T) {
	dir := t.TempDir()
	input := test.CreateFileWriteString(t, dir, "input", "ab\ncd")
	for _, tc := range []struct {
		flag  string
		first string
	}{
		{"-b", "a"},
		{"-l", "ab\n"},
	} {
		output := filepath.Join(dir, "part"+tc.flag)
		require.NoError(t, executeSplit(input, output, tc.flag, "1"))
		assert.Equal(t, tc.first, test.ReadString(t, output+".001"))
	}
}

func TestSplitCmd_RecursiveShiftJIS(t *testing.T) {
	dir := t.TempDir()
	input := test.CreateDir(t, dir, "input")
	sub := test.CreateDir(t, input, "sub")
	sjis := japanese.ShiftJIS
	test.CreateFileWriteBytes(t, sub, "data.txt", test.StringToByte(t, "日本語", sjis))
	output := filepath.Join(dir, "out")

	require.NoError(t, executeSplit(input, output, "-c", "2", "--encoding", "sjis", "--recursive"))
	assert.Equal(t, test.StringToByte(t, "日本", sjis), test.ReadBytes(t, filepath.Join(output, "sub", "data.txt.001")))
	assert.Equal(t, test.StringToByte(t, "語", sjis), test.ReadBytes(t, filepath.Join(output, "sub", "data.txt.002")))
}

func TestSplitCmd_InvalidArguments(t *testing.T) {
	dir := t.TempDir()
	input := test.CreateFileWriteString(t, dir, "input", "abc")
	output := filepath.Join(dir, "part")
	for _, flags := range [][]string{nil, {"-b", "1", "-c", "2"}, {"-l", "0"}, {"-c", "-1"}, {"-c", "1", "--encoding", "invalid"}} {
		require.Error(t, executeSplit(input, output, flags...))
		assert.NoFileExists(t, output+".001")
	}
}

func TestSplitCmd_RejectsNestedOutput(t *testing.T) {
	input := t.TempDir()
	test.CreateFileWriteString(t, input, "data", "abcd")
	sub := test.CreateDir(t, input, "sub")
	require.Error(t, executeSplit(input, sub, "-b", "2", "--recursive"))
	assert.NoFileExists(t, filepath.Join(sub, "data.001"))
	require.Error(t, validateSplitOutput(input, filepath.Join(sub, "parts"), true))
	require.NoError(t, validateSplitOutput(input, input, true))
}

func TestSplitCmd_RejectsRecursiveOutputAboveInput(t *testing.T) {
	output := t.TempDir()
	input := test.CreateDir(t, output, "in")
	early := test.CreateDir(t, test.CreateDir(t, input, "in"), "z")
	late := test.CreateDir(t, input, "z")
	test.CreateFileWriteString(t, early, "a", "a")
	test.CreateFileWriteString(t, late, "b", "b")

	// Otherwise in/in/z/a writes in/z/a.001 before the walk visits in/z.
	require.Error(t, executeSplit(input, output, "-b", "2", "--recursive"))
	assert.NoFileExists(t, filepath.Join(late, "a.001"))
	assert.NoDirExists(t, filepath.Join(output, "z"))
	require.NoError(t, validateSplitOutput(input, output, false))
}

func TestSplitCmd_RecursiveSameDirectory(t *testing.T) {
	input := t.TempDir()
	sub := test.CreateDir(t, input, "sub")
	file := test.CreateFileWriteString(t, sub, "data", "abc")

	require.NoError(t, executeSplit(input, input, "-b", "2", "--recursive"))
	assert.Equal(t, "ab", test.ReadString(t, file+".001"))
	assert.Equal(t, "c", test.ReadString(t, file+".002"))
	assert.NoFileExists(t, file+".001.001")
	require.Error(t, executeSplit(input, input, "-b", "1", "--recursive"))
	assert.Equal(t, "abc", test.ReadString(t, file))
	assert.Equal(t, "ab", test.ReadString(t, file+".001"))
}

func TestSplitCmd_InvalidOutput(t *testing.T) {
	dir := t.TempDir()
	file := test.CreateFileWriteString(t, dir, "data", "abcd")
	empty := test.CreateDir(t, dir, "empty")
	t.Chdir(dir)

	require.Error(t, executeSplit(file, "", "-b", "1"))
	assert.NoFileExists(t, ".001")
	require.Error(t, executeSplit(empty, file, "-l", "1"))
	assert.Equal(t, "abcd", test.ReadString(t, file))
}

func TestSplitCmd_Digits(t *testing.T) {
	dir := t.TempDir()
	input := test.CreateFileWriteString(t, dir, "input", "abc")
	output := filepath.Join(dir, "part")

	require.NoError(t, executeSplit(input, output, "-b", "2", "--digits", "5"))
	assert.Equal(t, "ab", test.ReadString(t, output+".00001"))
	assert.Equal(t, "c", test.ReadString(t, output+".00002"))
}

func TestSplitCmd_File_Line_SJIS(t *testing.T) {
	dir := t.TempDir()
	sjis := japanese.ShiftJIS
	input := test.CreateFileWriteBytes(t, dir, "input", test.StringToByte(t, "あ\r\nい\nう", sjis))
	output := filepath.Join(dir, "part")

	require.NoError(t, executeSplit(input, output, "-l", "2", "--encoding", "sjis"))
	assert.Equal(t, "あ\r\nい\n", test.ByteToString(t, test.ReadBytes(t, output+".001"), sjis))
	assert.Equal(t, "う", test.ByteToString(t, test.ReadBytes(t, output+".002"), sjis))
}

func TestSplitCmd_Dir(t *testing.T) {
	dir := t.TempDir()
	input := test.CreateDir(t, dir, "input")
	test.CreateFileWriteString(t, input, "a", "123")
	test.CreateFileWriteString(t, input, "b", "4")
	test.CreateFileWriteString(t, test.CreateDir(t, input, "sub"), "c", "5")
	output := filepath.Join(dir, "out")

	require.NoError(t, executeSplit(input, output, "-c", "2"))
	assert.Equal(t, "12", test.ReadString(t, filepath.Join(output, "a.001")))
	assert.Equal(t, "3", test.ReadString(t, filepath.Join(output, "a.002")))
	assert.Equal(t, "4", test.ReadString(t, filepath.Join(output, "b.001")))
	assert.NoDirExists(t, filepath.Join(output, "sub"))
}

func TestSplitCmd_ErrorMessages(t *testing.T) {
	dir := t.TempDir()
	input := test.CreateFileWriteString(t, dir, "input", "abc")
	for _, tc := range []struct {
		name    string
		flags   []string
		message string
		usage   bool
	}{
		{"no number", nil, "specify one of the following: -b, -c, -l", true},
		{"invalid number", []string{"-l", "0"}, "number must be greater than or equal to 1", true},
		{"digits too small", []string{"-l", "1", "--digits", "0"}, "digits must be between 1 and 19", true},
		{"digits too large", []string{"-l", "1", "--digits", "20"}, "digits must be between 1 and 19", true},
		{"invalid encoding", []string{"-l", "1", "--encoding", "xxxx"}, "xxxx is invalid: htmlindex: invalid encoding name", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			cmd := newRootCmd()
			cmd.SetOut(&out)
			cmd.SetErr(&out)
			cmd.SetArgs(append([]string{"split", "-i", input, "-o", filepath.Join(dir, "part")}, tc.flags...))

			require.EqualError(t, cmd.Execute(), tc.message)
			if tc.usage {
				assert.Contains(t, out.String(), "Usage:")
			} else {
				assert.NotContains(t, out.String(), "Usage:")
			}
		})
	}
}

func TestSplitCmd_InputNotFound(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "input") // 存在しない

	err := executeSplit(input, filepath.Join(dir, "part"), "-l", "1")
	var pathErr *os.PathError
	require.ErrorAs(t, err, &pathErr)
	require.ErrorIs(t, err, os.ErrNotExist)
	assert.Equal(t, input, pathErr.Path)
}

func TestSplitCmd_OutputNotFound(t *testing.T) {
	dir := t.TempDir()
	input := test.CreateFileWriteString(t, dir, "input", "abc")
	output := filepath.Join(dir, "a", "part") // 親ディレクトリ自体が無い

	err := executeSplit(input, output, "-l", "1")
	var pathErr *os.PathError
	require.ErrorAs(t, err, &pathErr)
	require.ErrorIs(t, err, os.ErrNotExist)
	assert.Equal(t, output+".001", pathErr.Path)
}
