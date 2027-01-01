package main

import (
	"fmt"
)

func commandHelp(cfg *config) error {
	fmt.Printf("Usage:\n\n")
	for _, value := range cfg.registry {
		fmt.Printf("%v: %v\n", value.name, value.description)
	}
	return nil
}
