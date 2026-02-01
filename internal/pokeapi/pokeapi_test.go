package pokeapi

import (
	"testing"
	"time"
)

func TestExplore(t *testing.T) {
	client := NewClient(1*time.Second, 1*time.Second)
	area := "wayward-cave-1f"
	explore, err := client.ExploreLocation(area)
	if err != nil {
		t.Errorf("Failed to explore '%s'", area)
	}
	if explore.Name != area {
		t.Errorf("Expected to explore '%s', instead got '%s'", area, explore.Name)
		return
	}
	found := false
	pokemonName := "zubat"
	for _, pokemonEncounter := range explore.PokemonEncounters {
		if pokemonEncounter.Pokemon.Name == pokemonName {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("Pokemon '%s' not found in '%s'", pokemonName, area)
	}
}

func TestGetLocations(t *testing.T) {
	client := NewClient(1*time.Second, 1*time.Second)
	locations, err := client.GetLocations("")
	if err != nil {
		t.Errorf("Locations not found: %v", err)
		return
	}
	if len(locations.Results) != 20 {
		t.Errorf("Expected 20 locations; got: %d", len(locations.Results))
	}
}

func TestCatch( t*testing.T) {
	client := NewClient(1*time.Second, 1*time.Second)
	pokemonName := "pikachu"
	pokemon, err := client.Catch(pokemonName)
	if err != nil {
		t.Errorf("Catch request failed: %v", err)
		return
	}
	if pokemon.Name != pokemonName {
		t.Errorf("Expected to catch '%s'; got '%s'", pokemonName, pokemon.Name)
	}
}
