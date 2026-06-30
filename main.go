package main

import (
	"time"

	"github.com/jitCompileCoffee/pokedexcli/internal/pokeapi"
	"github.com/jitCompileCoffee/pokedexcli/internal/pokecache"
)

func main() {
	pokeCache := pokecache.NewCache(5 * time.Second)
	pokeClient := pokeapi.NewClient(5*time.Second, pokeCache)
	cfg := &config{
		pokeapiClient: pokeClient,
		pokedex:       make(map[string]pokeapi.PokemonResponse),
	}
	startRepl(cfg)
}
