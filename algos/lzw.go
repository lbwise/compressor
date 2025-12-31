package algos

import (
	"strconv"
	"strings"
)

type LZW struct {
	dict map[string]int
}

func (a *LZW) Compress(input []byte) ([]byte, error) {
	a.dict = a.getAlphabetDict()
	foundChars := ""
	output := make([]string, 0)

	for _, char := range input {
		newChars := foundChars + string(char)
		if _, ok := a.dict[newChars]; ok {
			foundChars = newChars
		} else {
			output = append(output, strconv.Itoa(a.dict[foundChars]))
			a.dict[newChars] = len(a.dict)
			foundChars = string(char)
		}
	}

	if len(foundChars) != 0 {
		output = append(output, strconv.Itoa(a.dict[foundChars]))
	}

	return []byte(strings.Join(output, ",")), nil
}

func (a *LZW) Decompress(input []byte) ([]byte, error) {
	//103,101,101,107,105,102,105,99,45,256,258,260,262
	a.dict = a.getAlphabetDict()
	output := ""
	prevChars := ""

	for _, i := range input {
		if _, ok := a.dict[string(i)]; ok {
			output += string(i)
			prevChars += string(i)
			a.dict[string(i)] = len(a.dict)
		} else {

		}
	}

	return input, nil
}

func (*LZW) getAlphabetDict() map[string]int {
	buf := make([]byte, 256)
	dict := make(map[string]int)
	for i := range buf {
		dict[string(byte(i))] = i
	}
	return dict
}
