package main

import (
	"fmt"
)

func main() {
	fmt.Println("Please input the text to compress:")
	var input string
	_, err := fmt.Scanln(&input)
	if err != nil {
		fmt.Println("Unable to read input provided:")
		fmt.Println(err)
	}

	out, err := RleCompress(input)
	fmt.Printf("\nThe compressed text is:\n%s", out)

	if err != nil {
		panic(err)
	}
}
