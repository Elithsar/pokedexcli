package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/elithsar/pokedexcli/internal/pokeapi"
)

type config struct {
	pokeapiClient *pokeapi.Client
	mapNextPage   *string
	mapPrevPage   *string
	pokemonCaught map[string]pokeapi.Pokemon
}

func startRepl(cfg *config) {
	fmt.Println("Welcome to the Pokedex!")
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		if err := scanner.Err(); err != nil {
			fmt.Println("Error reading input:", err)
		}

		input := cleanInput(scanner.Text())

		if len(input) == 0 {
			continue
		}
		command := input[0]
		params := input[1:]

		var found bool
		for cmd, c := range getCommands() {
			if cmd == command {
				found = true
				if err := c.callback(cfg, params...); err != nil {
					fmt.Println("Error executing command:", err)
				}
				break
			}
		}
		if !found {
			fmt.Println("Unknown command")
			continue
		}
	}
}

/* The purpose of this function will be to split the user's input into "words" based on whitespace.
 * It should also lowercase the input and trim any leading or trailing whitespace
 * For example:
 *
 * hello world -> ["hello", "world"]
 * Charmander Bulbasaur PIKACHU -> ["charmander", "bulbasaur", "pikachu"]
 */
func cleanInput(text string) []string {
	fields := strings.Fields(text)
	for i, word := range fields {
		fields[i] = strings.ToLower(word)
	}
	return fields
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config, ...string) error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Provides help to the user",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Displays the names of 20 location areas in the Pokemon world. Each subsequent call to map should display the next 20 locations, and so on.",
			callback:    commandMapf,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays the names of 20 previous location areas in the Pokemon world.",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "Usage explore <area>\nLists all of the pokemons located in this area.",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Usage catch <pokemon-name>\nTries to catch a pokemon.",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect <pokemon-name>",
			description: "Explores a pokemon in the current area.",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Lists all of the caught pokemons.",
			callback:    commandPokedex,
		},
	}
}
