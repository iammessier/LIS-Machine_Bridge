package main

import (
	"log"

	"github.com/iammessier/lis-machine-bridge/internal/server"
)

func main() {
	log.Println("Starting LIS Machine Bridge...")

	srv := server.New(":5000")

	if err := srv.Start(); err != nil {
		log.Fatal(err)
	}
}