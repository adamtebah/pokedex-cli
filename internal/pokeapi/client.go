package pokeapi

import (
	"net/http"
	"time"

	"github.com/adamtebah/pokedexcli/internal/pokecache"
)

// Client wraps an HTTP client and a response cache for PokéAPI requests.
type Client struct {
	cache      pokecache.Cache
	httpClient http.Client
}

// NewClient returns a Client with the given HTTP timeout and cache reap interval.
func NewClient(timeout, cacheInterval time.Duration) Client {
	return Client{
		cache: pokecache.NewCache(cacheInterval),
		httpClient: http.Client{
			Timeout: timeout,
		},
	}
}
