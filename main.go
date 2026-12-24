// Compatibility entry point for go build . and go run .
package main

import (
	"log"

	"turtle/internal/bootstrap"
	"turtle/internal/config"
)

func main() {
	if err := bootstrap.Run(config.Parse()); err != nil {
		log.Fatal(err)
	}
}
