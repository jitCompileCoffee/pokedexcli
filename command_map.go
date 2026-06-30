package main

import "fmt"

func commandMap(cfg *config, args []string) error {
	resp, err := cfg.pokeapiClient.ListLocationAreas(cfg.nextURL)
	if err != nil {
		return err
	}

	for _, area := range resp.Results {
		fmt.Printf("%s \n", area.Name)
	}
	cfg.nextURL = &resp.Next
	cfg.previousURL = resp.Previous

	return nil
}
