package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"medical_history_go_backend/testing"
)

// Config estructura para leer el archivo de configuración
type Config struct {
	Endpoint string `json:"endpoint"`
	Timeout  int    `json:"timeout"`
	Verbose  bool   `json:"verbose"`
	Login    struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	} `json:"login"`
	TestData struct {
		PatientID string `json:"patientId"`
		DoctorID  string `json:"doctorId"`
	} `json:"testData"`
}

// LoadConfig carga la configuración desde un archivo JSON
func LoadConfig(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("error reading config file: %w", err)
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("error parsing config file: %w", err)
	}

	return &config, nil
}

// BuildTesterConfig construye la configuración del tester desde el config
func BuildTesterConfig(config *Config) testing.TestConfig {
	return testing.TestConfig{
		Endpoint: config.Endpoint,
		LoginQuery: `
			query Login($input: LoginInput!) {
				login(input: $input) {
					user {
						_id
						email
						firstName
						lastName
					}
				}
			}
		`,
		LoginVars: map[string]interface{}{
			"input": map[string]interface{}{
				"email":    config.Login.Email,
				"password": config.Login.Password,
			},
		},
		LogoutQuery: `
			query Logout {
				logout {
					user {
						_id
					}
				}
			}
		`,
		Verbose: config.Verbose,
		Timeout: time.Duration(config.Timeout) * time.Second,
	}
}
