package main

import (
	"fmt"
	"math"
	"math/rand"
)

func commandCatch(cfg *config, params ...string) error {
	if len(params) == 0 {
		return fmt.Errorf("please provide a pokemon name to catch")
	}
	pokemon := params[0]
	text := fmt.Sprintf("Throwing a Pokeball at %s...", pokemon)
	fmt.Println(text)

	res, err := cfg.pokeapiClient.GetPokemonInfo(pokemon)

	if err != nil {
		return fmt.Errorf("failed to fetch pokemon in this area: %w", err)
	}

	difficultyLevel := int(math.Log10(float64(res.BaseExperience)))
	threshold := 10*difficultyLevel + 10
	diceRoll := rand.Intn(100) + 1

	if diceRoll < threshold {
		fmt.Println(pokemon, "escaped!")
		return nil
	}
	fmt.Println(pokemon, "was caught!")
	cfg.pokemonCaught[pokemon] = res

	return nil
}
