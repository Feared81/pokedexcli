package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func (c *Client) ListLocations(pageURL *string) (RespShallowLocations, error) {
	url := baseURL + "/location-area"
	if pageURL != nil {
		url = *pageURL
	}

	if dat, ok := c.cache.Get(url); ok {
		var locationResp RespShallowLocations
		err := json.Unmarshal(dat, &locationResp)
		if err != nil {
			return RespShallowLocations{}, err
		}
		return locationResp, nil
	}

	// Cache miss: create and send the HTTP request.
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return RespShallowLocations{}, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return RespShallowLocations{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return RespShallowLocations{}, fmt.Errorf(
			"getting locations: %s", resp.Status,
		)
	}

	dat, err := io.ReadAll(resp.Body)
	if err != nil {
		return RespShallowLocations{}, err
	}

	locationsResp := RespShallowLocations{}
	err = json.Unmarshal(dat, &locationsResp)
	if err != nil {
		return RespShallowLocations{}, err
	}

	c.cache.Add(url, dat)
	return locationsResp, nil
}

// [4] Add temporary logging for cache hits and network requests. Run
// map three times, then mapb: the first three commands should fetch
// different pages, and mapb should reuse the second page. Check that the
// location names still print normally.

// Temporarily shorten the interval, wait for the page to be reaped, and
// revisit it. Verify that it makes a new request, then restore the longer
// interval and remove the logging.
