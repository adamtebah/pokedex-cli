package main

import (
	"fmt"
	"os"
)

// commandExit prints a farewell message and terminates the process.
func commandExit(cfg *config, _ []string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}
