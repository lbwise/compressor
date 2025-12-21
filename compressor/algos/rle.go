package algos

import (
	"errors"
	"fmt"
	"strconv"
)

var InvalidInputError = errors.New("invalid input")

func RleCompress(input string) (string, error) {
	var prev uint8
	var curCount int
	out := ""

	var i int
	for i < len(input) {
		_, err := strconv.Atoi(string(input[i]))
		if err == nil {
			return "", InvalidInputError
		} else if input[i] == prev {
			curCount++
		} else {
			if curCount > 1 {
				out += fmt.Sprintf("%d%c", curCount, input[i])
			} else {
				out += string(input[i])
			}
			curCount = 1
		}
		prev = input[i]
		i++
	}

	if curCount > 1 {
		out += strconv.Itoa(curCount)
	}

	return out, nil
}

func RleDecompress(input string) (string, error) {
	var prev rune
	out := ""

	for _, curChar := range input {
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

	return out, nil
}
