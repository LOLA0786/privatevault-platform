package api

import (
	"encoding/json"
	"net/http"

	"github.com/LOLA0786/privatevault-platform/auth"
)

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token string `json:"token"`
	Org   string `json:"org"`
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req LoginRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", 400)
		return
	}

	// Demo users
	if req.Email != "admin@demo.com" || req.Password != "admin123" {
		http.Error(w, "invalid credentials", 401)
		return
	}

	orgID := "demo-org"

	token, err := auth.GenerateToken(req.Email, orgID)
	if err != nil {
		http.Error(w, "token error", 500)
		return
	}

	resp := LoginResponse{
		Token: token,
		Org:   orgID,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
