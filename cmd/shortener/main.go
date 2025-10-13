package main

import (
	"log"
	"net/http"
	"shorturl/internal/app"
)

func main() {
	handler := app.NewServer()
	log.Println("HTTP server is starting on :8080")
	if err := http.ListenAndServe(":8080", handler); err != nil {
		log.Fatal(err)
	}
}
