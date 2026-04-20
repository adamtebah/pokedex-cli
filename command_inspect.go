package main

import (
	"errors"
	"fmt"
	"strings"
)

// commandInspect prints stored details for a caught Pokémon without calling the API.
func commandInspect(cfg *config, args []string) error {
	if len(args) < 1 {
		return errors.New("usage: inspect <pokemon-name>")
	}

	name := strings.Join(args, "-")
	p, ok := cfg.pokedex[name]
	if !ok {
		fmt.Println("you have not caught that pokemon")
		return nil
	}

	fmt.Printf("Name: %s\n", p.Name)
	fmt.Printf("Height: %d\n", p.Height)
	fmt.Printf("Weight: %d\n", p.Weight)
	fmt.Println("Stats:")
	for _, s := range p.Stats {
		fmt.Printf("  -%s: %d\n", s.Name, s.Base)
	}
	fmt.Println("Types:")
	for _, t := range p.Types {
		fmt.Printf("  - %s\n", t)
	}
	return nil
}
