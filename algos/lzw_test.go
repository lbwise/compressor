package algos

import (
	"fmt"
	"testing"
)

func TestLzwCompress(t *testing.T) {
	tests := []struct{ input, want string }{
		{"geekific-geekific", "103,101,101,107,105,102,105,99,45,256,258,260,262"},
	}

	for _, tt := range tests {
		a := new(LZW)
		actual, err := a.Compress([]byte(tt.input))
		fmt.Println(actual, err)
		if err != nil {
			t.Errorf("Unable to compress input: %s", err)
		} else if string(actual) != tt.want {
			t.Errorf("Expected %s, got %s\n", tt.want, actual)
		}
	}
}
