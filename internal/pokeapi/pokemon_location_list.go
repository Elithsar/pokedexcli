package pokeapi

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func (c Client) GetPokemonInLocationAreas(name string) (ShallowPokemonLocationAreaResponse, error) {
	if name == "" {
		return ShallowPokemonLocationAreaResponse{}, fmt.Errorf("pokemon name cannot be empty")
	}

	url := fmt.Sprintf("%s/location-area/%s", baseURL, name)

	// Check cache first
	data, ok := c.cache.Get(url)
	if ok {
		var cachedResponse ShallowPokemonLocationAreaResponse
		if err := json.Unmarshal(data, &cachedResponse); err == nil {
			return cachedResponse, nil
		}
	}

	res, err := http.Get(url)
	if err != nil {
		return ShallowPokemonLocationAreaResponse{}, fmt.Errorf("failed to fetch map data: %w", err)
	}

	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return ShallowPokemonLocationAreaResponse{}, fmt.Errorf("failed to fetch map data: %s", res.Status)
	}
	var response ShallowPokemonLocationAreaResponse
	decoder := json.NewDecoder(res.Body)
	if err := decoder.Decode(&response); err != nil {
		return ShallowPokemonLocationAreaResponse{}, fmt.Errorf("failed to decode map data: %w", err)
	}

	data, err = json.Marshal(response)
	if err != nil {
		return ShallowPokemonLocationAreaResponse{}, fmt.Errorf("failed to marshal map data: %w", err)
	}
	c.cache.Add(url, data)

	return response, nil
}
