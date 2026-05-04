package utils

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

type NominatimResponse struct {
	Address struct {
		Country     string `json:"country"`
		CountryCode string `json:"country_code,omitempty"`
	} `json:"address"`
}

func ReturnLocation(lat, lon string) (result NominatimResponse, err error) {
	baseURL := "https://nominatim.openstreetmap.org/reverse"

	params := url.Values{}
	params.Add("lat", lat)
	params.Add("lon", lon)
	params.Add("format", "json")
	params.Add("zoom", "3")
	url := fmt.Sprintf("%s?%s", baseURL, params.Encode())

	resp, err := http.Get(url)
	if err != nil {
		return
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return
	}
	err = json.Unmarshal(body, &result)

	return
}
