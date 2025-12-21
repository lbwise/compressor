package algos

import (
	"fmt"
	"strconv"
)

func RleCompress(input string) (string, error) {
	var prev uint8
	var curCount int
	out := ""

	var i int
	for i < len(input) {
		if input[i] == prev {
			curCount++
		} else {
			if curCount > 1 {
				out += fmt.Sprintf("%d%c", curCount, prev)
			}
			curCount = 1
			out += string(input[i])
		}
		prev = input[i]
		i++
	}
	fmt.Println(curCount)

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
