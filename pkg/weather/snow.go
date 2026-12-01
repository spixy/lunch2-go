package weather

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// Brno, Czech Republic
const (
	brnoLatitude  = 49.1951
	brnoLongitude = 16.6068
	cacheDuration = 10 * time.Minute
)

type Snow struct {
	Snowing     bool      `json:"snowing"`
	SnowfallCm  float64   `json:"snowfall_cm"`
	Temperature float64   `json:"temperature"`
	Updated     time.Time `json:"updated"`
}

type openMeteoResponse struct {
	Current struct {
		Time          string  `json:"time"`
		Snowfall      float64 `json:"snowfall"`
		WeatherCode   int     `json:"weather_code"`
		Temperature2m float64 `json:"temperature_2m"`
	} `json:"current"`
}

var (
	mutex     sync.Mutex
	cached    *Snow
	fetchedAt time.Time
	client    = &http.Client{Timeout: 10 * time.Second}
)

// WMO weather codes meaning snow: 71-77 snow fall / grains, 85-86 snow showers
func isSnowCode(code int) bool {
	return (code >= 71 && code <= 77) || code == 85 || code == 86
}

func fetch() (*Snow, error) {
	url := fmt.Sprintf(
		"https://api.open-meteo.com/v1/forecast?latitude=%.4f&longitude=%.4f&current=snowfall,weather_code,temperature_2m&timezone=GMT",
		brnoLatitude, brnoLongitude,
	)
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("open-meteo returned status %d", resp.StatusCode)
	}

	var data openMeteoResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, err
	}

	updated, err := time.Parse("2006-01-02T15:04", data.Current.Time)
	if err != nil {
		updated = time.Now().UTC()
	}

	return &Snow{
		Snowing:     data.Current.Snowfall > 0 || isSnowCode(data.Current.WeatherCode),
		SnowfallCm:  data.Current.Snowfall,
		Temperature: data.Current.Temperature2m,
		Updated:     updated,
	}, nil
}

// GetSnow returns current snow info for Brno, cached for cacheDuration.
// If refreshing fails, the last known value is returned when available.
func GetSnow() (*Snow, error) {
	mutex.Lock()
	defer mutex.Unlock()

	if cached != nil && time.Since(fetchedAt) < cacheDuration {
		return cached, nil
	}

	snow, err := fetch()
	if err != nil {
		if cached != nil {
			return cached, nil
		}
		return nil, err
	}

	cached = snow
	fetchedAt = time.Now()
	return cached, nil
}
