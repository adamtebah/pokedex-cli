package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/adamtebah/pokedexcli/internal/pokeapi"
)

// PokemonStat is one base stat line for a caught Pokémon (for inspect output).
type PokemonStat struct {
	Name string
	Base int
}

// Pokemon is a caught species entry stored in the player's Pokédex.
type Pokemon struct {
	Name           string
	BaseExperience int
	Height         int
	Weight         int
	Stats          []PokemonStat
	Types          []string
}

// config holds shared runtime state for REPL commands (API client and location pagination).
type config struct {
	pokeapiClient    pokeapi.Client
	nextLocationsURL *string
	prevLocationsURL *string
	pokedex          map[string]Pokemon
	caughtOrder      []string // names in first-caught order for pokedex command output
}

// startRepl reads stdin in a loop, dispatches commands, and prints errors from callbacks.
func startRepl(cfg *config) {
	reader := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		reader.Scan()

		words := cleanInput(reader.Text())
		if len(words) == 0 {
			continue
		}

		commandName := words[0]

		command, exists := getCommands()[commandName]
		if exists {
			var args []string
			if len(words) > 1 {
				args = words[1:]
			}
			err := command.callback(cfg, args)
			if err != nil {
				fmt.Println(err)
			}
			continue
		} else {
			fmt.Println("Unknown command")
			continue
		}
	}
}

// cleanInput lowercases input and splits it into whitespace-separated words.
func cleanInput(text string) []string {
	output := strings.ToLower(text)
	words := strings.Fields(output)
	return words
}

// cliCommand describes a user-facing command name, help text, and handler.
type cliCommand struct {
	name        string
	description string
	callback    func(*config, []string) error
}

// getCommands returns the command registry keyed by the primary token users type.
func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Get the next page of locations",
			callback:    commandMapf,
		},
		"mapb": {
			name:        "mapb",
			description: "Get the previous page of locations",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "Explore a location area and list Pokémon you can find there",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Try to catch a Pokémon by name and add it to your Pokédex",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Show details for a Pokémon you have caught",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "List the names of all Pokémon you have caught",
			callback:    commandPokedex,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
	}
}
