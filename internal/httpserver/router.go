package httpserver

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Store interface {
	Save(id, url string)
	Get(id string) (string, bool)
}

type Server struct {
	router chi.Router
	store  Store
}

func New(store Store) http.Handler {
	srv := &Server{
		router: chi.NewRouter(),
		store:  store,
	}

	srv.router.Use(
		middleware.RequestID,
		middleware.RealIP,
		middleware.Logger,
		middleware.Recoverer,
	)

	srv.router.Get("/", srv.badRequest)
	srv.router.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
	})
	srv.router.NotFound(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	})

	srv.router.Post("/", srv.createHandler)
	srv.router.Get("/{id}", srv.redirectHandler)

	return srv.router
}

func (s *Server) badRequest(w http.ResponseWriter, _ *http.Request) {
	http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
}
