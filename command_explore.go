package main

import (
	"fmt"
	"errors"
)

func commandExplore(c *config, args ...string) error {
	if len(args) < 1 {
		return errors.New("Provide a location name")
	}
	locationData, err := c.Client.ExploreLocation(args[0])
	if err != nil {
		return err
	}
	for _, pokemonEncounter := range locationData.PokemonEncounters {
		fmt.Println(pokemonEncounter.Pokemon.Name)
	}
	return nil
}
