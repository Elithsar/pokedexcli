package main

import (
	"fmt"
)

type commandMapAction string

const (
	NEXT_PAGE commandMapAction = "next"
	PREV_PAGE commandMapAction = "prev"
)

func commandMapf(cfg *config, params ...string) error {
	return commandMap(cfg, NEXT_PAGE)
}

func commandMapb(cfg *config, params ...string) error {
	return commandMap(cfg, PREV_PAGE)
}

func commandMap(cfg *config, action commandMapAction) error {
	var fullURL *string
	switch action {
	case NEXT_PAGE:
		{
			fullURL = cfg.mapNextPage
		}
	case PREV_PAGE:
		{
			fullURL = cfg.mapPrevPage
		}
	}

	res, err := cfg.pokeapiClient.GetLocationAreas(fullURL)

	if err != nil {
		return fmt.Errorf("failed to fetch map data: %w", err)
	}

	cfg.mapNextPage = res.Next
	cfg.mapPrevPage = res.Previous
	for _, area := range res.Results {
		fmt.Println(area.Name)
	}

	return nil
}
