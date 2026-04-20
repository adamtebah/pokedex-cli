package pokeapi

// RespLocationArea is the JSON shape for GET /location-area/{name or id}.
type RespLocationArea struct {
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}
