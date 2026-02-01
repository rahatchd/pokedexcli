package main

import (
	"errors"
	"fmt"
)

func commandMap(c *config, args ...string) error {
	return printLocations(c, c.NextLocationPage)
}

func commandMapBack(c *config, args ...string) error {
	if c.PreviousLocationPage == "" {
		return errors.New("you're on the first page")
	}
	return printLocations(c, c.PreviousLocationPage)
}

func printLocations(c *config, url string) error {
	locationAreas, err := c.Client.GetLocations(url)
	if err != nil {
		return fmt.Errorf("Error: %w", err)
	}
	c.NextLocationPage = locationAreas.Next;
	c.PreviousLocationPage = locationAreas.Previous;
	for _, area := range locationAreas.Results {
		fmt.Println(area.Name)
	}
	return nil
}
