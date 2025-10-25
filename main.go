package main

// Main entry point for the API server
import (
	"git-search/config"
)

func main() {
	cfg := config.NewConfig(&config.ConfigOption{})

	print(cfg)
}
