package main

import (
	"log"

	"github.com/iammessier/lis-machine-bridge/internal/simulator"
)

func main() {

	client := simulator.New("localhost:5000")

	if err := client.Run(); err != nil {
		log.Fatal(err)
	}

}