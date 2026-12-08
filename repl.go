package main

import (
	"fmt"
	"strings"
)

func cleanInput(text string) []string {
	var words []string
	var current []rune
	lowerText := strings.ToLower(text)
	inWord := false

	if len(text) == 0 {
		return words
	}

	for i, r := range lowerText {
		if lowerText[i] == ' ' {
			if inWord {
				words = append(words, string(current))
				current = current[:0]
				inWord = false
			}
		} else {
			current = append(current, r)
			inWord = true
		}
		fmt.Printf("%v", current)
	}
	if inWord {
		words = append(words, string(current))
	}
	return words
}
