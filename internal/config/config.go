package config

import (
	"errors"
	"os"
)

type Configuration struct {
	Port        string
	DatabaseURL string
}

func NewConfig() (Configuration, error) {
	newPort := os.Getenv("PORT")
	newURL := os.Getenv("DATABASE_URL")

	if newPort == "" {
		newPort = "8080"
	}

	if newURL == "" {
		return Configuration{}, errors.New("не задан DATABASE_URL")
	}

	return Configuration{
		Port:        newPort,
		DatabaseURL: newURL,
	}, nil
}
