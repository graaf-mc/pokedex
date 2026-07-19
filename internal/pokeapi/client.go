package pokeapi

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func GetLocationAreas(pageURL string) (LocationAreaPage, error) {
	response, err := http.Get(pageURL)
	if err != nil {
		return LocationAreaPage{}, err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return LocationAreaPage{}, fmt.Errorf("request failed: %s", response.Status)
	}

	var page LocationAreaPage
	err = json.NewDecoder(response.Body).Decode(&page)
	if err != nil {
		return LocationAreaPage{}, err
	}
	return page, nil
}
