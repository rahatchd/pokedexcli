package main

import (
	"bufio"
	"fmt"
	"github.com/rahatchd/pokedexcli/internal/pokeapi"
	"os"
	"strings"
	"time"
)

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(text))
}

type config struct {
	Client               pokeapi.Client
	NextLocationPage     string
	PreviousLocationPage string
	CaughtPokemon		 map[string]pokeapi.Pokemon
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config, ...string) error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"help": {
			name:        "help",
			description: "Display a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Display location areas",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Display previous location areas",
			callback:    commandMapBack,
		},
		"explore": {
			name:        "explore <location-name>",
			description: "Find pokemon in a given area",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch <pokemon-name>",
			description: "Catch a pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect <pokemon-name>",
			description: "Inspect a caught pokemon",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "List caught pokemon",
			callback:    commandPokedex,
		},
		"exit": {
			name:        "exit",
			description: "Exit the pokedex",
			callback:    commandExit,
		},
	}
}

func commandUnknown() {
	fmt.Println("Unknown command")
}

func repl() {
	scanner := bufio.NewScanner(os.Stdin)
	commands := getCommands()
	cfg := config{
		Client: pokeapi.NewClient(5 * time.Second, 10 * time.Second),
		CaughtPokemon: make(map[string]pokeapi.Pokemon),
	}
	for {
		fmt.Print("Pokedex > ")
		if !scanner.Scan() {
			fmt.Println("%w", scanner.Err())
			break
		}
		text := scanner.Text()
		if len(text) == 0 {
			continue
		}
		input := cleanInput(text)
		cmd := input[0]
		args := []string{}
		if len(input) > 1 {
			args = input[1:]
		}
		if c, ok := commands[cmd]; ok {
			if err := c.callback(&cfg, args...); err != nil {
				fmt.Println(err)
			}
		} else {
			commandUnknown()
		}
	}
}
