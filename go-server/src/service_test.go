package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/redis/go-redis/v9"
)

// newTestService uses a cache that is never reachable, so every call goes to the API.
func newTestService(baseURL string) *WeatherService {
	unreachable := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1", MaxRetries: -1})
	return NewWeatherService(unreachable, baseURL, "secret-key")
}

func TestGetWeatherEscapesTheCity(t *testing.T) {
	var path, key string
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path, key = r.URL.EscapedPath(), r.URL.Query().Get("key")
		w.Write([]byte(`{"days":[]}`))
	}))
	defer api.Close()

	weather, err := newTestService(api.URL).GetWeather(context.Background(), "../new york?x")
	if err != nil {
		t.Fatal(err)
	}
	if string(weather) != `{"days":[]}` {
		t.Errorf("weather = %s", weather)
	}
	if path != "/..%2Fnew%20york%3Fx" || key != "secret-key" {
		t.Errorf("path = %s, key = %s", path, key)
	}
}

func TestGetWeatherReportsAPIErrors(t *testing.T) {
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "quota exceeded", http.StatusTooManyRequests)
	}))
	defer api.Close()

	if _, err := newTestService(api.URL).GetWeather(context.Background(), "paris"); err == nil {
		t.Error("an error status was accepted as weather data")
	}
}

func TestErrorsDoNotContainTheKey(t *testing.T) {
	_, err := newTestService("http://127.0.0.1:1").GetWeather(context.Background(), "paris")
	if err == nil || strings.Contains(err.Error(), "secret-key") {
		t.Errorf("err = %v", err)
	}
}
