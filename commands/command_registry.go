package commands

import "github.com/dvnshgupta/pokedexcli/location"

type cliCommand struct {
	name        string
	description string
	callback    func(*location.LocationResult) error
}

var commandRegistry map[string]cliCommand

func init() {
	commandRegistry = map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Displays next 20 locations",
			callback:    commandMap,
		},
		"mapb": {
			name:        "map",
			description: "Displays previous 20 locations",
			callback:    commandMapb,
		},
	}
}
