package commands

import (
	"fmt"
	"os"

	"github.com/dvnshgupta/pokedexcli/location"
)

func commandExit(_ *location.LocationResult) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(_ *location.LocationResult) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()

	for command, command_def := range commandRegistry {
		fmt.Printf("%v: %v\n", command, command_def.description)
	}
	return nil
}

func commandMap(currentLocations *location.LocationResult) error {
	if currentLocations.Next == "" {
		fmt.Println("you're on the the last page")
		return nil
	}

	jsonData, err := location.GetLocations(currentLocations.Next)
	if err != nil {
		return fmt.Errorf("error fetching locations: %w", err)
	}

	for _, result := range jsonData.Results {
		fmt.Println(result.Name)
	}

	*currentLocations = jsonData

	return nil
}

func commandMapb(currentLocations *location.LocationResult) error {
	if currentLocations.Previous == "" {
		fmt.Println("you're on the the first page")
		return nil
	}

	jsonData, err := location.GetLocations(currentLocations.Previous)
	if err != nil {
		return fmt.Errorf("error fetching locations: %w", err)
	}

	for _, result := range jsonData.Results {
		fmt.Println(result.Name)
	}

	*currentLocations = jsonData

	return nil
}
