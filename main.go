package main

// import "fmt"

type cliCommand struct {
	name			string
	description		string
	callback		func(*config) error
}

type config struct {
	registry	map[string]cliCommand
	nextLoc		*string
	prevLoc		*string
}


func main() {

	var commands = map[string]cliCommand{
		"exit" : {
			name:			"exit",
			description:	"Exit the Pokedex",
			callback:		commandExit,
		},
		"help" : {
			name:			"help",
			description:	"Displays a help message",
			callback:		commandHelp,
		},
		"map" : {
			name: "map",
			description: "Displays the list of locations",
			callback: commandMap,
		},
		"mapb" : {
			name:	"map",
			description: "Displays the previous list of locations",
			callback: commandMapb,
		},
	}

	var cfg = config{
		registry: commands,
		nextLoc: nil,
		prevLoc: nil,
	}

	 startRepl(&cfg)
}
