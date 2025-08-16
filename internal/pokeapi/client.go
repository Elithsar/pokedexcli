package pokeapi

import (
	"net/http"
	"time"

	"github.com/elithsar/pokedexcli/internal/pokecache"
)

type Client struct {
	httpClient http.Client
	cache      *pokecache.Cache
}

func NewClient(timeout time.Duration) Client {
	pokeCache := pokecache.NewCache(10 * time.Second)
	return Client{
		httpClient: http.Client{
			Timeout: timeout,
		},
		cache: pokeCache,
	}
}
