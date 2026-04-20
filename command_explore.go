package main

import (
	"errors"
	"fmt"
	"strings"
)

// commandExplore loads a location area by slug and prints Pokémon that can be encountered there.
func commandExplore(cfg *config, args []string) error {
	if len(args) < 1 {
		return errors.New("usage: explore <location-area-name>")
	}

	areaName := strings.Join(args, "-")
	fmt.Printf("Exploring %s...\n", areaName)

	area, err := cfg.pokeapiClient.GetLocationArea(areaName)
	if err != nil {
		return err
	}

	fmt.Println("Found Pokemon:")
	for _, enc := range area.PokemonEncounters {
		fmt.Printf(" - %s\n", enc.Pokemon.Name)
	}
	return nil
}
