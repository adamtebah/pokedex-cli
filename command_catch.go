package main

import (
	"errors"
	"fmt"
	"math/rand"
	"strings"
)

// catchDifficultyScale tunes how strongly base experience lowers catch odds (higher = easier overall).
const catchDifficultyScale = 300.0

// commandCatch attempts to catch a Pokémon by name and stores it in the local Pokédex on success.
func commandCatch(cfg *config, args []string) error {
	if len(args) < 1 {
		return errors.New("usage: catch <pokemon-name>")
	}

	name := strings.Join(args, "-")
	pokemon, err := cfg.pokeapiClient.GetPokemon(name)
	if err != nil {
		return err
	}

	if _, ok := cfg.pokedex[pokemon.Name]; ok {
		fmt.Printf("You already caught %s!\n", pokemon.Name)
		return nil
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon.Name)

	baseExp := pokemon.BaseExperience
	if baseExp < 1 {
		baseExp = 1
	}
	catchChance := catchDifficultyScale / (catchDifficultyScale + float64(baseExp))

	if rand.Float64() > catchChance {
		fmt.Printf("%s escaped!\n", pokemon.Name)
		return nil
	}

	cfg.pokedex[pokemon.Name] = pokedexPokemonFromAPI(pokemon)
	cfg.caughtOrder = append(cfg.caughtOrder, pokemon.Name)
	fmt.Printf("%s was caught!\n", pokemon.Name)
	fmt.Println("You may now inspect it with the inspect command.")
	return nil
}
