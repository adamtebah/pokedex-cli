package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// GetLocationArea fetches a single location area by name or numeric id.
// Results are served from the cache when the same URL was requested before.
func (c *Client) GetLocationArea(nameOrID string) (RespLocationArea, error) {
	u := fmt.Sprintf("%s/location-area/%s", baseURL, url.PathEscape(nameOrID))

	if val, ok := c.cache.Get(u); ok {
		var area RespLocationArea
		if err := json.Unmarshal(val, &area); err != nil {
			return RespLocationArea{}, err
		}
		return area, nil
	}

	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return RespLocationArea{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return RespLocationArea{}, err
	}
	defer resp.Body.Close()

	dat, err := io.ReadAll(resp.Body)
	if err != nil {
		return RespLocationArea{}, err
	}

	if resp.StatusCode != http.StatusOK {
		return RespLocationArea{}, fmt.Errorf("location area request failed with status %d", resp.StatusCode)
	}

	var area RespLocationArea
	if err := json.Unmarshal(dat, &area); err != nil {
		return RespLocationArea{}, err
	}

	c.cache.Add(u, dat)
	return area, nil
}
