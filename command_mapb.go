package main

import (
	"fmt"
	"pokedex/internal/pokeapi"
)

func commandMapb(config *Config) error {
	pageURL := ""

	if config.Previous == nil {
		fmt.Println("you're on the first page")
		return nil
	} else {
		pageURL = *config.Previous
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
