package pokeapi

type LocationAreaPage struct {
	Results  []LocationArea `json:"results"`
	Next     *string        `json:"next"`
	Previous *string        `json:"previous"`
}

type LocationArea struct {
	Name string `json:"name"`
}
