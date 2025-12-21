package algos

import (
	"testing"

	"github.com/go-git/go-git/utils/diff"
)

func TestRleCompress(t *testing.T) {
	input := "kalsdjfdddjlakdsjlkdjfjjjfslkdjfksltgjdfkljsdlkf"
	expected := "kalsdjfd3jlakdsjlkdjfj3fslkdjfksltgjdfkljsdlkf"
	actual, err := RleCompress(input)
	if err != nil {
		t.Errorf("Unable to compress input: %s", err)
	} else if actual != expected {
		t.Errorf("Expected %s, got %s\n", expected, actual)
		t.Errorf("DIFF:\n%s\n", diff.Do(expected, actual))
	}
}

//kalsdjfd3jlakdsjlkdjfj3fslkdjfksltgjdfkljsdlkf
//kalsdjfd3jlakdsjlkdjfj3fslkdjfksltgjdfkljsdlkf
//kalsdjfd3jlakdsjlkdjfj3fslkdjfksltgjdfkljsdlkf
