package main

import (
	"fmt"
	"strings"
	"bufio"
	"os"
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
	}
	if inWord {
		words = append(words, string(current))
	}
	return words
}

func startRepl(cfg *config) {

/*	commands := map[string]cliCommand{
		"exit" : {
			name:			"exit",
			description:	"Exit the Pokedex",
			callback:		commandExit,
		},
		"help" : {
			name:			"help",
			description:	"Displays a help message",
			callback: commandHelp,
		},
	} */

	commands := cfg.registry

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		cleanedInput := cleanInput(input)
		command, ok := commands[cleanedInput[0]]
		if !ok {
			fmt.Println("Unknown command")
		}
		command.callback(cfg)
	}
}

