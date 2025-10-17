package main

import (
	"fmt"
	"os"
	"strings"
	"unicode"
)

const FILENAME = "text.txt"

func main() {
	content, err := os.ReadFile(FILENAME)
	if err != nil {
		panic(err)
	}
	words := strings.Fields(string(content))
	var result int
	for _, word := range words {
		formattedWord := strings.TrimFunc(word, func(r rune) bool {
			return !unicode.IsLetter(r)
		})
		if formattedWord != "" {
			result++
		}
	}
	fmt.Println(result)
}
