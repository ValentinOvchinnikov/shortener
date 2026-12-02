// Команда shortener запускает HTTP-сервис сокращения URL.
package main

import (
	"log"
	"net/http"
	"time"

	"shortener/internal/app"
)

const (
	// addr — адрес, на котором сервис принимает запросы.
	addr = ":8080"
	// baseURL — адрес сервиса, из которого строятся короткие ссылки.
	baseURL = "http://localhost:8080"
)

func main() {
	server := &http.Server{
		Addr:              addr,
		Handler:           app.New(baseURL).Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("URL shortener listening on %s", addr)
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
