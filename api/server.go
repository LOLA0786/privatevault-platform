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
	s.mux.HandleFunc("/health", s.handleHealth)
	s.mux.HandleFunc("/sign", s.handleSign)
	s.mux.HandleFunc("/verify", s.handleVerify)
}


func (s *Server) Start(addr string) error {
	log.Println("Listening on", addr)
	return http.ListenAndServe(addr, s.mux)
}
