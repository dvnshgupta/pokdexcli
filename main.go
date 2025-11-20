package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/dvnshgupta/pokedexcli/commands"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		if !scanner.Scan() {
			break
		}
		command := scanner.Text()

		if err := commands.ExecuteCommand(command); err != nil {
			fmt.Printf("Executing command %s failed: %s", command, err)
		}
	}
}
