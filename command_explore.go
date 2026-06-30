package main

import (
	"errors"
	"fmt"
)

func commandExplore(cfg *config, args []string) error {
	if len(args) == 0 {
		return errors.New("no area name was provided")
	}
	areaName := args[0]
	fmt.Printf("Exploring %s...\n", areaName)
	resp, err := cfg.pokeapiClient.GetLocationArea(areaName)
	if err != nil {
		return err
	}
	fmt.Println("Found Pokemon:")
	for _, pokemon := range resp.PokemonEncounters {
		fmt.Printf(" - %s \n", pokemon.Pokemon.Name)
	}

	return nil
}
