package splitter

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/onozaty/filep/test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSplit(t *testing.T) {
	longLine := strings.Repeat("a", 70000) + "\n"
	for _, tc := range []struct {
		name        string
		newSplitter func() (*Splitter, error)
		parts       []string
	}{
		{"binary", func() (*Splitter, error) { return NewByteSplitter(2, 3) }, []string{"\x00\xff", "\x80a", "b"}},
		{"characters", func() (*Splitter, error) { return NewCharSplitter(2, 3, "UTF-8") }, []string{"a日", "本🌸"}},
		{"lines", func() (*Splitter, error) { return NewLineSplitter(2, 3, "UTF-8") }, []string{"a\r\n\n", "b\nc\n", "last"}},
		{"long line", func() (*Splitter, error) { return NewLineSplitter(1, 3, "UTF-8") }, []string{longLine, "b\n"}},
		{"empty", func() (*Splitter, error) { return NewByteSplitter(2, 3) }, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			input := test.CreateFileWriteString(t, dir, "input", strings.Join(tc.parts, ""))
			output := filepath.Join(dir, "part")
			s, err := tc.newSplitter()
			require.NoError(t, err)
			require.NoError(t, s.Split(input, output))

			for i, part := range tc.parts {
				assert.Equal(t, part, test.ReadString(t, fmt.Sprintf("%s.%03d", output, i+1)))
			}
			assert.NoFileExists(t, fmt.Sprintf("%s.%03d", output, len(tc.parts)+1))
		})
	}
}

func TestSplit_ExistingPart(t *testing.T) {
	dir := t.TempDir()
	input := test.CreateFileWriteString(t, dir, "input", "abc")
	existing := test.CreateFileWriteString(t, dir, "part.001", "keep")

	s, err := NewByteSplitter(1, 3)
	require.NoError(t, err)
	err = s.Split(input, filepath.Join(dir, "part"))
	require.ErrorIs(t, err, os.ErrExist)
	assert.Equal(t, "keep", test.ReadString(t, existing))
}

func TestSplit_EncodingError(t *testing.T) {
	dir := t.TempDir()
	input := test.CreateFileWriteString(t, dir, "input", "abcd\x81")
	output := filepath.Join(dir, "part")
	s, err := NewCharSplitter(4, 3, "sjis")
	require.NoError(t, err)

	require.Error(t, s.Split(input, output))
	assert.Equal(t, "abcd", test.ReadString(t, output+".001"))
	assert.NoFileExists(t, output+".002")
}

func TestSplit_Digits(t *testing.T) {
	dir := t.TempDir()
	input := test.CreateFileWriteString(t, dir, "input", "0123456789")
	output := filepath.Join(dir, "part")

	s, err := NewByteSplitter(1, 1)
	require.NoError(t, err)
	require.NoError(t, s.Split(input, output))

	// 桁数を超えた場合は、桁を伸ばして続ける
	assert.Equal(t, "0", test.ReadString(t, output+".1"))
	assert.Equal(t, "8", test.ReadString(t, output+".9"))
	assert.Equal(t, "9", test.ReadString(t, output+".10"))
}

func TestNewSplitter_InvalidDigits(t *testing.T) {
	for _, digits := range []int{-1, 0, MaxDigits + 1} {
		_, err := NewByteSplitter(1, digits)
		require.EqualError(t, err, "digits must be between 1 and 19")
	}
}
