package main

import (
	"fmt"
)

func commandInspect(cfg *config, params ...string) error {
	if len(params) == 0 {
		return fmt.Errorf("please provide a pokemon name to inspect")
	}
	pokemon := cfg.pokemonCaught[params[0]]

	if pokemon.Name == "" {
		fmt.Println("you have not caught that pokemon")
		return nil
	}

	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Height: %d\n", pokemon.Height)
	fmt.Printf("Weight: %d\n", pokemon.Weight)
	fmt.Println("Stats:")
	for _, stat := range pokemon.Stats {
		fmt.Printf("  - %s: %d\n", stat.Stat.Name, stat.BaseStat)
	}
	fmt.Println("Types:")
	for _, t := range pokemon.Types {
		fmt.Printf("  - %s\n", t.Type.Name)
	}

	return nil
}
