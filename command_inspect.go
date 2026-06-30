package main

import (
	"errors"
	"fmt"
)

func commandInspect(cfg *config, args []string) error {
	if len(args) == 0 {
		return errors.New("no pokemon name was provided")
	}
	pokemonName := args[0]

	if val, ok := cfg.pokedex[pokemonName]; !ok {
		fmt.Println("you have not caught that pokemon")
		return nil
	} else {
		fmt.Printf("Name: %s\n", val.Name)
		fmt.Printf("Height: %d\n", val.Height)
		fmt.Printf("Weight: %d\n", val.Weight)
		fmt.Println("Stats:")
		for _, stat := range val.Stats {
			fmt.Printf(" -%s: %d\n", stat.Stat.Name, stat.BaseStat)
		}
		fmt.Println("Types:")
		for _, t := range val.Types {
			fmt.Printf(" - %s\n", t.Type.Name)
		}
	}
	return nil
}
