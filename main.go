package main

import (
	"bufio"
	"fmt"
	"os"
	"pokecache"
	"pokedex/internal/pokecache"
	"time"
)

type Config struct {
	Cache    *pokecache.Cache
	Next     *string
	Previous *string
}

type cliCommand struct {
	name        string
	description string
	callback    func(*Config) error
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
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Displays the next page of location areas.",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays the previous page of location areas.",
			callback:    commandMapb,
		},
	}
}

func main() {
	commands := getCommands()
	scanner := bufio.NewScanner(os.Stdin)
	config := Config{
		Cache: pokecache.NewCache(5 * time.Minute),
	}

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		text := cleanInput(scanner.Text())
		if len(text) == 0 {
			continue
		}
		value, ok := commands[text[0]]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}
		err := value.callback(&config)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
		}
	}
}
