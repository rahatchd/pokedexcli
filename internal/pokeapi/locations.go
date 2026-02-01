package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func GetDefaultMapUrl() string {
	return BaseUrl + "location-area?limit=20"
}

func (c *Client) GetLocations(pageUrl string) (LocationArea, error) {
	emptyResponse := LocationArea{}
	raw := []byte{}
	url := pageUrl
	if (pageUrl == "") {
		url = GetDefaultMapUrl()
	}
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
	locationAreas := LocationArea{}
	if err := json.Unmarshal(raw, &locationAreas); err != nil {
		return emptyResponse, err
	}

	return locationAreas, nil
}
