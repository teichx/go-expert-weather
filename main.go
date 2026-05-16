package main

import (
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"github.com/teichx/go-expert-weather/internal/handlers"
	"github.com/teichx/go-expert-weather/pkg/viacepclient"
	"github.com/teichx/go-expert-weather/pkg/weatherapiclient"
)

func main() {
	_ = godotenv.Load()
	weatherAPIKey, ok := os.LookupEnv("WEATHER_API_KEY")
	if !ok {
		log.Fatal("WEATHER_API_KEY environment variable not set")
	}

	viaCEPClient := viacepclient.New()
	weatherClient := weatherapiclient.New(weatherAPIKey)

	h := handlers.New(viaCEPClient, weatherClient)

	http.HandleFunc("/weather", h.GetWeather)

	port, ok := os.LookupEnv("PORT")
	if !ok {
		port = "8080"
	}

	addr := ":" + port
	log.Printf("Server running on %s", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal(err)
	}
}
