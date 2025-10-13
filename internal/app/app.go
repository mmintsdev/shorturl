package app

import (
	"net/http"

	"shorturl/internal/httpserver"
	"shorturl/internal/storage/memory"
)

func NewServer() http.Handler {
	store := memory.New()
	return httpserver.New(store)
}
