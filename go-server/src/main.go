// A small HTTP server: GET /weather?city=Paris.
package main

import (
	"context"
	"log"
	"os"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

func main() {
	// The file is optional: the variables can also come from the environment.
	if err := godotenv.Load("../../.env"); err != nil {
		log.Println("No .env file in the repository root, using the environment")
	}

	service := NewWeatherService(
		connectRedis(),
		os.Getenv("WEATHER_API_BASE_URL"),
		os.Getenv("WEATHER_API_KEY"),
	)
	app := fiber.New()
	app.Get("/weather", weatherHandler(service))
	log.Fatal(app.Listen(":" + envOr("PORT", "8080")))
}

func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func connectRedis() *redis.Client {
	client := redis.NewClient(&redis.Options{
		Addr: envOr("REDIS_HOST", "localhost") + ":" + envOr("REDIS_PORT", "6379"),
	})
	if err := client.Ping(context.Background()).Err(); err != nil {
		log.Fatalf("Could not connect to Redis: %v", err)
	}
	return client
}

func weatherHandler(service *WeatherService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Fiber reuses the memory of the query, so the service gets its own copy.
		city := strings.ToLower(strings.TrimSpace(strings.Clone(c.Query("city"))))
		if city == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "City is required"})
		}

		weather, err := service.GetWeather(c.Context(), city)
		if err != nil {
			log.Printf("Weather for %q: %v", city, err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Failed to fetch weather data",
			})
		}
		c.Type("json")
		return c.Send(weather)
	}
}
