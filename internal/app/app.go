package app

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

type Server struct {
	muxRouter *http.ServeMux
	urlStore  *memoryStore
}

func NewServer() http.Handler {
	server := &Server{
		muxRouter: http.NewServeMux(),
		urlStore:  newMemoryStore(),
	}
	server.muxRouter.HandleFunc("/", server.rootHandler)
	return withLogging(server.muxRouter)
}

func (server *Server) rootHandler(responseWriter http.ResponseWriter, request *http.Request) {
	requestPath := request.URL.Path

	switch request.Method {
	case http.MethodPost:
		if requestPath != "/" {
			http.Error(responseWriter, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
			return
		}
		server.handleCreate(responseWriter, request)
		return
	case http.MethodGet:
		if requestPath == "/" {
			http.Error(responseWriter, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
			return
		}
		shortID := strings.TrimPrefix(requestPath, "/")
		if shortID == "" {
			http.Error(responseWriter, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
			return
		}
		server.handleRedirect(responseWriter, shortID)
		return
	default:
		http.Error(responseWriter, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}
}

func (server *Server) handleCreate(responseWriter http.ResponseWriter, request *http.Request) {
	contentType := strings.ToLower(request.Header.Get("Content-Type"))
	if contentType != "" && !strings.HasPrefix(contentType, "text/plain") {
		http.Error(responseWriter, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	requestBody, readErr := io.ReadAll(request.Body)
	if readErr != nil {
		http.Error(responseWriter, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	originalURL := strings.TrimSpace(string(requestBody))
	if validationErr := validateURL(originalURL); validationErr != nil {
		http.Error(responseWriter, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	shortID := generateShortID()
	server.urlStore.save(shortID, originalURL)

	shortURL := "http://localhost:8080/" + shortID
	responseWriter.Header().Set("Content-Type", "text/plain")
	responseWriter.WriteHeader(http.StatusCreated)
	_, _ = responseWriter.Write([]byte(shortURL))
}

func (server *Server) handleRedirect(responseWriter http.ResponseWriter, shortID string) {
	originalURL, exists := server.urlStore.get(shortID)
	if !exists {
		http.Error(responseWriter, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}
	responseWriter.Header().Set("Location", originalURL)
	responseWriter.WriteHeader(http.StatusTemporaryRedirect)
}

func withLogging(nextHandler http.Handler) http.Handler {
	return http.HandlerFunc(func(responseWriter http.ResponseWriter, request *http.Request) {
		startTime := time.Now()
		defer func() {
			requestDuration := time.Since(startTime)
			log.Printf("%s %s (%s)", request.Method, request.URL.Path, requestDuration.Truncate(time.Microsecond))
		}()
		nextHandler.ServeHTTP(responseWriter, request)
	})
}

type memoryStore struct {
	mutex sync.RWMutex
	data  map[string]string
}

func newMemoryStore() *memoryStore {
	return &memoryStore{data: make(map[string]string)}
}

func (store *memoryStore) save(shortID, originalURL string) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	store.data[shortID] = originalURL
}

func (store *memoryStore) get(shortID string) (string, bool) {
	store.mutex.RLock()
	defer store.mutex.RUnlock()
	originalURL, exists := store.data[shortID]
	return originalURL, exists
}

func validateURL(rawURL string) error {
	if strings.TrimSpace(rawURL) == "" {
		return errors.New("empty url")
	}

	parsedURL, parseErr := url.ParseRequestURI(rawURL)
	if parseErr != nil {
		return fmt.Errorf("parse: %w", parseErr)
	}

	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return errors.New("unsupported scheme")
	}

	if parsedURL.Host == "" {
		return errors.New("empty host")
	}

	return nil
}

func generateShortID() string {
	randomBytes := make([]byte, 6)
	if _, err := rand.Read(randomBytes); err != nil {
		log.Printf("rand.Read failed: %v", err)
		return "fallback"
	}
	encodedID := base64.RawURLEncoding.EncodeToString(randomBytes)
	if len(encodedID) < 8 {
		encodedID += "0"
	}
	return encodedID[:8]
}
