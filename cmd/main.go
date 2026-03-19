package main

import (
	"log"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	var logger = log.Default()

	var server = server.CreateServer(logger)

	var err = server.Server.ListenAndServe()
	if err != nil {
		logger.Fatal("Unable to start service", err)
	}
}
