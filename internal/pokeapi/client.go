package pokeapi

import (
	"net/http"
	"time"
	"github.com/rahatchd/pokedexcli/internal/pokecache"
)

type Client struct {
	httpClient http.Client
	cache *pokecache.Cache
}

func NewClient(timeout, cacheInterval time.Duration) Client {
	client := Client{
		httpClient: http.Client{Timeout: timeout},
		cache: pokecache.NewCache(cacheInterval),
	}
	return client
}
