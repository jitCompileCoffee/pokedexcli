// Package pokeapi handles all network requests, data structures,
// and interactions with the remote PokeAPI service
package pokeapi

import (
	"net/http"
	"time"

	"github.com/jitCompileCoffee/pokedexcli/internal/pokecache"
)

const baseURL = "https://pokeapi.co/api/v2"

type Client struct {
	httpClient http.Client
	cache      *pokecache.Cache
}

func NewClient(timeout time.Duration, pokeCache *pokecache.Cache) Client {
	return Client{
		httpClient: http.Client{
			Timeout: timeout,
		},
		cache: pokeCache,
	}
}
