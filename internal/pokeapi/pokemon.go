package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// GetPokemon fetches a Pokémon by name or numeric id.
// Responses are cached by request URL like other Client methods.
func (c *Client) GetPokemon(nameOrID string) (RespPokemon, error) {
	u := fmt.Sprintf("%s/pokemon/%s", baseURL, url.PathEscape(nameOrID))

	if val, ok := c.cache.Get(u); ok {
		var p RespPokemon
		if err := json.Unmarshal(val, &p); err != nil {
			return RespPokemon{}, err
		}
		return p, nil
	}

	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return RespPokemon{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return RespPokemon{}, err
	}
	defer resp.Body.Close()

	dat, err := io.ReadAll(resp.Body)
	if err != nil {
		return RespPokemon{}, err
	}

	if resp.StatusCode != http.StatusOK {
		return RespPokemon{}, fmt.Errorf("pokemon request failed with status %d", resp.StatusCode)
	}

	var p RespPokemon
	if err := json.Unmarshal(dat, &p); err != nil {
		return RespPokemon{}, err
	}

	c.cache.Add(u, dat)
	return p, nil
}
