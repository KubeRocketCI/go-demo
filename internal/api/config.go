package api

import "os"

const defaultPort = "8080"

// Config holds the server settings read from the environment.
type Config struct {
	Port string
}

// GetConfig reads Config from the environment. PORT defaults to 8080.
func GetConfig() Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	return Config{
		Port: port,
	}
}
