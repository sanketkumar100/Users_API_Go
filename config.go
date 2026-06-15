package main

// config.go is a placeholder for application configuration.

import "time"

type Config struct {
    Port        int
    DatabaseURL string
    Timeout     time.Duration
}
