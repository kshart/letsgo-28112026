package main

import (
	"log"

	"github.com/kshart/letsgo-28112026/config"
	"github.com/kshart/letsgo-28112026/internal/app"
)

func main() {
	// Configuration
	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatalf("Config error: %s", err)
	}

	// Run
	app.Run(cfg)
}
