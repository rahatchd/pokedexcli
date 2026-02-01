package main

import (
	"errors"
	"fmt"
)

func commandPokedex(c *config, args ...string) error {
	if len(c.CaughtPokemon) == 0 {
		return errors.New("You haven't caught any pokemon")
	}
	fmt.Println("Your pokedex:")
	for _, pokemon := range c.CaughtPokemon {
		fmt.Printf("  - %s\n", pokemon.Name)
	}
	return nil
}
