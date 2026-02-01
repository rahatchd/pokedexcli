package main

import (
	"errors"
	"fmt"
	"math/rand"
)

func commandCatch(c *config, args ...string) error {
	if len(args) < 1 {
		return errors.New("Provide a pokemon name")
	}
	pokemonName := args[0]
	fmt.Println("Throwing a Pokeball at " + pokemonName + "...")
	pokemon, err := c.Client.Catch(args[0])
	if err != nil {
		return fmt.Errorf("Error: %w", err)
	}
	catchChance := rand.Intn(pokemon.BaseExperience)
	if catchChance > 50 {
		c.CaughtPokemon[pokemonName] = pokemon
		fmt.Println(pokemonName + " was caught!")
		fmt.Println("You may now inspect it with the latest command.")
	} else {
		fmt.Println(pokemonName + " escaped!")
	}
	return nil
}
