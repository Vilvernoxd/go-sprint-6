package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	fmt.Println(">>> main.go started")

	logger := log.New(os.Stdout, "", log.LstdFlags)

	srv := server.CreateServer(logger)

	logger.Println("Starting server on :8080 ...")

	err := srv.Server.ListenAndServe()
	if err != nil && err != http.ErrServerClosed {
		logger.Println("Server failed to start:", err)
	} else {
		logger.Println("Server stopped")
	}
}
