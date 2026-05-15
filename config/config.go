package config

import "os"

type config struct {
	jwtSecret string
}

func LoadConfig() *config {
	return &config{
		jwtSecret: os.Getenv("JWT_SECRET"),
	}
}
