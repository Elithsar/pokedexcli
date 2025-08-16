package main

import (
	"fmt"
)

// Prints every caucht pokemon in the pokedex
func commandPokedex(cfg *config, params ...string) error {
	if len(cfg.pokemonCaught) == 0 {
		fmt.Println("You have not caught any pokemon yet.")
		return nil
	}

	fmt.Println("Your Pokedex:")
	for name, _ := range cfg.pokemonCaught {
		fmt.Printf("- %s \n", name)
	}

	return nil
}
