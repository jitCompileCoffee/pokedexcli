package pokeapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

func (c *Client) ListLocationAreas(pageURL *string) (ResourceResponse[ShallowResult], error) {
	url := baseURL + "/location-area"
	if pageURL != nil {
		url = *pageURL
	}
	var resp ResourceResponse[ShallowResult]
	if val, ok := c.cache.Get(url); ok {
		if err := json.Unmarshal(val, &resp); err != nil {
			return ResourceResponse[ShallowResult]{}, err
		}
		return resp, nil
	}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return ResourceResponse[ShallowResult]{}, err
	}
	res, err := c.httpClient.Do(req)
	if err != nil {
		return ResourceResponse[ShallowResult]{}, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return ResourceResponse[ShallowResult]{}, fmt.Errorf("unexpected status code: %d", res.StatusCode)
	}
	rawBytes, err := io.ReadAll(res.Body)
	if err != nil {
		return ResourceResponse[ShallowResult]{}, err
	}
	c.cache.Add(url, rawBytes)
	if err := json.Unmarshal(rawBytes, &resp); err != nil {
		return ResourceResponse[ShallowResult]{}, err
	}

	return resp, nil
}

func (c *Client) GetLocationArea(areaName string) (LocationAreaResponse, error) {
	if areaName == "" {
		return LocationAreaResponse{}, errors.New("no area name was provided")
	}
	resp := LocationAreaResponse{}
	url := fmt.Sprintf("%s/location-area/%s", baseURL, areaName)
	if val, ok := c.cache.Get(url); ok {
		if err := json.Unmarshal(val, &resp); err != nil {
			return resp, err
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
		return LocationAreaResponse{}, err
	}
	return resp, nil
}
