package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	cacheTTL       = 12 * time.Hour
	requestTimeout = 10 * time.Second
)

// WeatherService answers from the cache and asks the weather API when the cache has no answer.
type WeatherService struct {
	cache   *redis.Client
	http    *http.Client
	baseURL string
	apiKey  string
}

func NewWeatherService(cache *redis.Client, baseURL, apiKey string) *WeatherService {
	return &WeatherService{
		cache:   cache,
		http:    &http.Client{Timeout: requestTimeout},
		baseURL: baseURL,
		apiKey:  apiKey,
	}
}

// GetWeather returns the JSON document of the weather API unchanged.
func (s *WeatherService) GetWeather(ctx context.Context, city string) (json.RawMessage, error) {
	key := "weather:" + city

	cached, err := s.cache.Get(ctx, key).Bytes()
	if err == nil {
		log.Printf("Cache hit for %q", city)
		return cached, nil
	}
	if !errors.Is(err, redis.Nil) {
		log.Printf("Cache read failed: %v", err)
	}

	log.Printf("Cache miss for %q", city)
	weather, err := s.fetch(ctx, city)
	if err != nil {
		return nil, err
	}
	if err := s.cache.Set(ctx, key, []byte(weather), cacheTTL).Err(); err != nil {
		log.Printf("Cache write failed: %v", err)
	}
	return weather, nil
}

func (s *WeatherService) fetch(ctx context.Context, city string) (json.RawMessage, error) {
	query := url.Values{
		"key":         {s.apiKey},
		"unitGroup":   {"metric"},
		"contentType": {"json"},
	}
	address := fmt.Sprintf("%s/%s?%s", s.baseURL, url.PathEscape(city), query.Encode())
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, errors.New("invalid weather API address")
	}

	response, err := s.http.Do(request)
	if err != nil {
		return nil, withoutURL(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("weather API answered %s", response.Status)
	}

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	if !json.Valid(body) {
		return nil, errors.New("weather API did not answer with JSON")
	}
	return body, nil
}

// withoutURL drops the address from a request error, because it contains the API key.
func withoutURL(err error) error {
	var urlError *url.Error
	if errors.As(err, &urlError) {
		return urlError.Err
	}
	return err
}
