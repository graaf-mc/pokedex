package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"pokedex/internal/pokecache"
)

func GetLocationAreas(pageURL string, cache *pokecache.Cache) (LocationAreaPage, error) {
	val, ok := cache.Get(pageURL)
	if ok {
		var page LocationAreaPage
		err := json.Unmarshal(val, &page)
		if err != nil {
			return LocationAreaPage{}, err
		}
		return page, nil
	}

	response, err := http.Get(pageURL)
	if err != nil {
		return LocationAreaPage{}, err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return LocationAreaPage{}, fmt.Errorf("request failed: %s", response.Status)
	}

	var page LocationAreaPage
	data, err := io.ReadAll(response.Body)
	if err != nil {
		return LocationAreaPage{}, err
	}
	err = json.Unmarshal(data, &page)
	if err != nil {
		return LocationAreaPage{}, err
	}
	cache.Add(pageURL, data)
	return page, nil
}
