package main

import (
	"fmt"
	"pokedex/internal/pokeapi"
)

func commandMap(config *Config) error {
	pageURL := ""

	if config.Next == nil {
		pageURL = "https://pokeapi.co/api/v2/location-area"
	} else {
		pageURL = *config.Next
	}

	page, err := pokeapi.GetLocationAreas(pageURL, config.Cache)
	if err != nil {
		return err
	}
	config.Next = page.Next
	config.Previous = page.Previous

	for _, location := range page.Results {
		fmt.Println(location.Name)
	}
	return nil
}
