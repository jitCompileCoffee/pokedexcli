package main

import (
	"fmt"
)

func commandMapBack(cfg *config, args []string) error {
	if cfg.previousURL == nil {
		fmt.Println("you're on the first page")
		return nil
	}

	resp, err := cfg.pokeapiClient.ListLocationAreas(cfg.previousURL)
	if err != nil {
		return err
	}

	for _, area := range resp.Results {
		fmt.Printf("%s \n", area.Name)
	}

	cfg.nextURL = &resp.Next
	if resp.Previous != nil {
		cfg.previousURL = resp.Previous
	} else {
		cfg.previousURL = nil
	}

	return nil
}
