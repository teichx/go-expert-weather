package services

import (
	"fmt"
	"regexp"

	"github.com/teichx/go-expert-weather/internal/models"
)

var ErrInvalidZipcode = fmt.Errorf("invalid zipcode")
var ErrCanNotFindZipcode = fmt.Errorf("can not find zipcode")

type ViaCEPClient interface {
	GetLocation(zipcode string) (string, error)
}

type WeatherAPIClient interface {
	GetTemperature(location string) (float64, error)
}

type WeatherService struct {
	viaCEP     ViaCEPClient
	weatherAPI WeatherAPIClient
}

func New(viaCEP ViaCEPClient, weatherAPI WeatherAPIClient) *WeatherService {
	return &WeatherService{
		viaCEP:     viaCEP,
		weatherAPI: weatherAPI,
	}
}

func (s *WeatherService) GetWeatherByZipcode(zipcode string) (*models.Temperature, error) {
	if err := validateZipcode(zipcode); err != nil {
		return nil, err
	}

	location, err := s.viaCEP.GetLocation(zipcode)
	if err != nil {
		return nil, ErrCanNotFindZipcode
	}

	tempC, err := s.weatherAPI.GetTemperature(location)
	if err != nil {
		return nil, fmt.Errorf("can not find weather data: %w", err)
	}
	temperature := models.NewTemperature(tempC)

	return &temperature, nil
}

func validateZipcode(zipcode string) error {
	if len(zipcode) != 8 {
		return ErrInvalidZipcode
	}

	pattern := `^\d{8}$`
	match, _ := regexp.MatchString(pattern, zipcode)
	if !match {
		return ErrInvalidZipcode
	}

	return nil
}
