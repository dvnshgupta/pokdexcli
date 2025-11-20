package commands

import (
	"fmt"

	"github.com/dvnshgupta/pokedexcli/location"
)

func ExecuteCommand(command string) error {
	command_def, commandExists := commandRegistry[command]
	if commandExists {
		command_def.callback(&location.CurrentLocations)
	} else {
		fmt.Println("Unknown command")
	}
	return nil
}
