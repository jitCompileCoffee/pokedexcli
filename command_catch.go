package main

import (
	"errors"
	"fmt"
	"math/rand"
)

func commandCatch(cfg *config, args []string) error {
	if len(args) == 0 {
		return errors.New("no pokemon was provided")
	}
	pokemon := args[0]
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon)
	resp, err := cfg.pokeapiClient.GetPokemon(pokemon)
	if err != nil {
		return err
	}
	baseExp := resp.BaseExperience
	roll := rand.Intn(350)
	if roll > baseExp {
		cfg.pokedex[pokemon] = resp
		fmt.Printf("%s was caught!\n", pokemon)
	} else {
		fmt.Printf("%s escaped!\n", pokemon)
	}
	return nil
}
