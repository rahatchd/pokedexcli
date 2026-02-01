package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func (c *Client) Catch(pokemonName string) (Pokemon, error) {
	emptyResponse := Pokemon{}
	raw := []byte{}
	url := BaseUrl + "/pokemon/" + pokemonName
	if data, ok := c.cache.Get(url); ok {
		raw = data
	} else {
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return emptyResponse, err
		}

		res, err := c.httpClient.Do(req)
		if err != nil {
			return emptyResponse, err
		}
		defer res.Body.Close()
		raw, err = io.ReadAll(res.Body)
		c.cache.Add(url, raw)
	}
	pokemon := Pokemon{}
	if err := json.Unmarshal(raw, &pokemon); err != nil {
		return emptyResponse, err
	}

	return pokemon, nil
}
