package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/iammessier/lis-machine-bridge/internal/simulator"
)

func main() {
	host := flag.String("host", "localhost", "bridge host")
	port := flag.Int("port", 5001, "bridge port (BS240E default: 5001, BC760 default: 5002)")
	flag.Parse()

	client := simulator.New(fmt.Sprintf("%s:%d", *host, *port))

	if err := client.Run(); err != nil {
		log.Fatal(err)
	}
}
