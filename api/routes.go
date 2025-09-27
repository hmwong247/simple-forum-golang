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

	r.Get("/", handleRoot)
	r.Get("/note", Browse)
	// r.Post("/account", handleAccounts)
	r.Post("/register", Register)
	r.Post("/login", Login)
	r.Post("/delete_account", DeleteAccount)

	log.Info().Msgf("listening on port %s", s.addr)
	http.ListenAndServe(s.addr, r)
}

func handleRoot(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("ok"))
}
