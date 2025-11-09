package config

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
)

// Config represents the configuration for the central swagger server
type Config struct {
	Server struct {
		Port string `json:"port" yaml:"port"`
		Host string `json:"host" yaml:"host"`
	} `json:"server" yaml:"server"`
	Microservices []MicroserviceConfig `json:"microservices" yaml:"microservices"`
}

// MicroserviceConfig represents configuration for a single microservice
type MicroserviceConfig struct {
	Name        string `json:"name" yaml:"name"`
	BaseURL     string `json:"base_url" yaml:"base_url"`
	SwaggerPath string `json:"swagger_path" yaml:"swagger_path"`
	Enabled     bool   `json:"enabled" yaml:"enabled"`
}

// LoadConfig loads configuration from a file
func LoadConfig(filename string) (*Config, error) {
	data, err := ioutil.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config

	// Try JSON first, then return error if it fails
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file as JSON: %w", err)
	}

	return &config, nil
}

// DefaultConfig returns a default configuration
func DefaultConfig() *Config {
	return &Config{
		Server: struct {
			Port string `json:"port" yaml:"port"`
			Host string `json:"host" yaml:"host"`
		}{
			Port: "8080",
			Host: "0.0.0.0",
		},
		Microservices: []MicroserviceConfig{
			{
				Name:        "auth-go",
				BaseURL:     "http://localhost:8081",
				SwaggerPath: "/swagger/doc.json",
				Enabled:     true,
			},
			{
				Name:        "email-go",
				BaseURL:     "http://localhost:8082",
				SwaggerPath: "/swagger/doc.json",
				Enabled:     true,
			},
			{
				Name:        "profile-go",
				BaseURL:     "http://localhost:8083",
				SwaggerPath: "/swagger/doc.json",
				Enabled:     true,
			},
		},
	}
}
