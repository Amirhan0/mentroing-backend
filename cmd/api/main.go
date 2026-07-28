package main

import (
	"log"

	"github.com/Amirhan0/mentoring-backend/config"
)

func main() {
	cfg, err := config.New()
	if err != nil {
		log.Fatalf("config.New: %s", err.Error(),)
	}


}
