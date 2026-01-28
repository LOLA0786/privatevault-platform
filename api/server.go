package api

import (
	"log"
	"net/http"
)

type Server struct {
	mux *http.ServeMux
}

func NewServer() *Server {
	s := &Server{
		mux: http.NewServeMux(),
	}

	s.routes()
	return s
}

func (s *Server) routes() {

	// Public
	s.mux.HandleFunc("/health", s.handleHealth)
	s.mux.HandleFunc("/auth/login", s.handleLogin)

	// Protected
	s.mux.HandleFunc("/sign", s.authMiddleware(s.handleSign))
	s.mux.HandleFunc("/verify", s.authMiddleware(s.handleVerify))
}

func (s *Server) Start(addr string) error {
	log.Println("Listening on", addr)
	return http.ListenAndServe(addr, s.mux)
}
