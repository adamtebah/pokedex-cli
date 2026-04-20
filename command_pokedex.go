package main

import (
	"errors"
	"fmt"
)

// commandPokedex prints every caught Pokémon name in catch order.
func commandPokedex(cfg *config, args []string) error {
	if len(args) != 0 {
		return errors.New("usage: pokedex")
	}

	fmt.Println("Your Pokedex:")
	for _, name := range cfg.caughtOrder {
		fmt.Printf(" - %s\n", name)
	}
	return nil
}
