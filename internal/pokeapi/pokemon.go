package pokeapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

func (c *Client) GetPokemon(pokemonName string) (PokemonResponse, error) {
	var resp PokemonResponse
	if pokemonName == "" {
		return resp, errors.New("no pokemon name was provided")
	}
	url := fmt.Sprintf("%s/pokemon/%s", baseURL, pokemonName)
	if val, ok := c.cache.Get(url); ok {
		if err := json.Unmarshal(val, &resp); err != nil {
			return PokemonResponse{}, err
		}
		return resp, nil
	}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return resp, err
	}
	res, err := c.httpClient.Do(req)
	if err != nil {
		return resp, err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return resp, fmt.Errorf("unexpected status code: %d", res.StatusCode)
	}
	rawBytes, err := io.ReadAll(res.Body)
	if err != nil {
		return resp, err
	}
	c.cache.Add(url, rawBytes)
	if err := json.Unmarshal(rawBytes, &resp); err != nil {
		return PokemonResponse{}, err
	}

	return resp, nil
}
