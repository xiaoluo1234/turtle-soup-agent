package main

import (
	"log"
	"turtle/internal/bootstrap"
	"turtle/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	if err := bootstrap.Run(cfg); err != nil {
		log.Fatal(err)
	}
}
