package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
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
