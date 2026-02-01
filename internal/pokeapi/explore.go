package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func (c *Client) ExploreLocation(area string) (Explore, error) {
	emptyResponse := Explore{}
	raw := []byte{}
	url := BaseUrl + "/location-area/" + area
	if data, ok := c.cache.Get(url); ok {
		raw = data
	} else {
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return emptyResponse, fmt.Errorf("Error: %w", err)
		}

		res, err := c.httpClient.Do(req)
		if err != nil {
			return emptyResponse, fmt.Errorf("Error: %w", err)
		}
		defer res.Body.Close()
		raw, err = io.ReadAll(res.Body)
		c.cache.Add(url, raw)
	}
	explore := Explore{}
	if err := json.Unmarshal(raw, &explore); err != nil {
		return emptyResponse, fmt.Errorf("Error: %w", err)
	}

	return explore, nil
}
