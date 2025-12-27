package algos

import (
	"errors"
	"testing"
)

func TestRleCompress(t *testing.T) {
	tests := []struct{ input, want string }{
		{"abbbdddbdbsssaaadfs", "ab3d3bdbs3a3dfs"},
		{"zzzzzzz", "z7"},
		{"adfjklskdjgnxkd", "adfjklskdjgnxkd"},
		{"", ""},
	}

	for _, tt := range tests {
		a := new(RLE)
		actual, err := a.Compress([]byte(tt.input))
		if err != nil {
			t.Errorf("Unable to compress input: %s", err)
		} else if string(actual) != tt.want {
			t.Errorf("Expected %s, got %s\n", tt.want, actual)
		}
	}
}

func TestInvalidInputRleCompress(t *testing.T) {
	a := new(RLE)
	input := "ab3d3bdbs3a3dfs"
	_, err := a.Compress([]byte(input))
	if err == nil {
		t.Errorf("Input: %s, should return an error", input)
	} else if !errors.Is(err, InvalidInputError) {
		t.Errorf("incorrect error returned: %s", err)
	}
}

func TestRleDecompress(t *testing.T) {
	tests := []struct{ input, want string }{
		{"ab3d3bdbs3a3dfs", "abbbdddbdbsssaaadfs"},
		{"z7", "zzzzzzz"},
		{"adfjklskdjgnxkd", "adfjklskdjgnxkd"},
		{"", ""},
	}

	a := new(RLE)

	for _, tt := range tests {
		actual, err := a.Decompress([]byte(tt.input))
		if err != nil {
			t.Errorf("Unable to decompress input: %s", err)
		} else if string(actual) != tt.want {
			t.Errorf("Expected %s, got %s\n", tt.want, actual)
		}
	}
}
