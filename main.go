package main

import (
	"time"

	"github.com/elithsar/pokedexcli/internal/pokeapi"
)

func main() {
	pokeClient := pokeapi.NewClient(10 * time.Second)
	cfg := &config{
		pokeapiClient: &pokeClient,
		pokemonCaught: make(map[string]pokeapi.Pokemon),
	}
	startRepl(cfg)
}
