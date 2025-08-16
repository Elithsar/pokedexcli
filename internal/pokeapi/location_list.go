package pokeapi

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func (c Client) GetLocationAreas(pageURL *string) (LocationAreaResponse, error) {
	url := baseURL + "/location-area"
	if pageURL != nil {
		url = *pageURL
	}

	// Check cache first
	data, ok := c.cache.Get(url)
	if ok {
		var cachedResponse LocationAreaResponse
		if err := json.Unmarshal(data, &cachedResponse); err == nil {
			return cachedResponse, nil
		}
	}

	res, err := http.Get(url)
	if err != nil {
		return LocationAreaResponse{}, fmt.Errorf("failed to fetch map data: %w", err)
	}

	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return LocationAreaResponse{}, fmt.Errorf("failed to fetch map data: %s", res.Status)
	}
	var response LocationAreaResponse
	decoder := json.NewDecoder(res.Body)
	if err := decoder.Decode(&response); err != nil {
		return LocationAreaResponse{}, fmt.Errorf("failed to decode map data: %w", err)
	}

	data, err = json.Marshal(response)
	if err != nil {
		return LocationAreaResponse{}, fmt.Errorf("failed to marshal map data: %w", err)
	}
	c.cache.Add(url, data)

	return response, nil
}
