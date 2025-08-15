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

	return response, nil
}
