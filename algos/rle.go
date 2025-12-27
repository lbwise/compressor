package algos

import (
	"errors"
	"fmt"
	"strconv"
)

var InvalidInputError = errors.New("invalid input")

type RLE struct {
}

func (*RLE) Compress(input []byte) ([]byte, error) {
	var prev uint8
	var curCount int
	out := ""

	var i int
	for i < len(input) {
		char := rune(input[i])
		_, err := strconv.Atoi(string(char))
		if err == nil {
			return nil, InvalidInputError
		} else if input[i] == prev {
			curCount++
		} else {
			if curCount > 1 {
				out += fmt.Sprintf("%d%c", curCount, char)
			} else {
				out += string(char)
			}
			curCount = 1
		}
		prev = input[i]
		i++
	}

	if curCount > 1 {
		out += strconv.Itoa(curCount)
	}

	return []byte(out), nil
}

func (*RLE) Decompress(input []byte) ([]byte, error) {
	var prev rune
	out := ""

	for _, curByte := range input {
		curChar := rune(curByte)

		count, invalidInt := strconv.Atoi(string(curChar))
		if invalidInt == nil {
			for i := 0; i < count-1; i++ {
				out += string(prev)
			}
		} else {
			out += string(curChar)
		}
		prev = curChar
	}

	return []byte(out), nil
}

func (a *RLE) Set(v string) error {
	return nil
}

func (*RLE) String() string {
	return "RLE"
}

func (*RLE) Type() string {
	return "compression algorithm"
}
