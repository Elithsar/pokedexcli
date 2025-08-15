package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	fmt.Println("Welcome to the Pokedex!")
	InitCommands()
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

		var found bool
		for _, cmd := range commands {
			if cmd.name == command {
				found = true
				if err := cmd.callback(); err != nil {
					fmt.Println("Error executing command:", err)
				}
				break
			}
		}
		if !found {
			fmt.Println("Unknown command")
			continue
		}

		fmt.Println("Your command was:", input[0])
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
