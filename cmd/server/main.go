package main

import (
	"log"

	"github.com/LOLA0786/privatevault-platform/api"
)

func main() {
	log.Println("Starting PrivateVault Platform...")

	server := api.NewServer()

	if err := server.Start(":8080"); err != nil {
		log.Fatal(err)
	}
}
