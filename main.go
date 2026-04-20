// Command pokedexcli is an interactive CLI that lists Pokémon location areas via PokéAPI.
package main

import (
	"time"

	"github.com/adamtebah/pokedexcli/internal/pokeapi"
)

// main constructs the API client with HTTP and cache settings and runs the REPL.
func main() {
	pokeClient := pokeapi.NewClient(5*time.Second, time.Minute*5)
	cfg := &config{
		pokeapiClient: pokeClient,
		pokedex:       make(map[string]Pokemon),
	}

	startRepl(cfg)
}
