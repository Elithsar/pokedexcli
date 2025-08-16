package main

import (
	"fmt"
)

func commandExplore(cfg *config, params ...string) error {
	if len(params) == 0 {
		return fmt.Errorf("please provide a pokemon name to explore")
	}
	pokemon := params[0]

	res, err := cfg.pokeapiClient.GetPokemonInLocationAreas(pokemon)

	if err != nil {
		return fmt.Errorf("failed to fetch pokemon in this area: %w", err)
	}

	for _, area := range res.PokemonEncounters {
		fmt.Println(area.Pokemon.Name)
	}

	return nil
}
