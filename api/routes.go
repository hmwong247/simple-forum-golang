package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/rs/zerolog/log"
)

type APIServer struct {
	addr string
}

func NewAPIServer(addr string) *APIServer {
	return &APIServer{
		addr: addr,
	}
}

func (s *APIServer) Run() {
	r := chi.NewRouter()
	r.Use(middleware.Logger)

	// public api
	r.Get("/", handleRoot)
	r.Get("/browse", Browse)

	// account api
	r.Group(func(r chi.Router) {
		r.Use(requireAuth)
		r.Post("/account/delete", DeleteAccount)
	})
	r.Post("/account/register", Register)
	r.Post("/account/login", Login)

	log.Info().Msgf("listening on port %s", s.addr)
	http.ListenAndServe(s.addr, r)
}

func handleRoot(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("ok"))
}
