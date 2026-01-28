package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
)

type SignRequest struct {
	Input  string `json:"input"`
	Output string `json:"output"`
	Policy string `json:"policy"`
}

type SignResponse struct {
	Receipt json.RawMessage `json:"receipt"`
	Status  string          `json:"status"`
	User    string          `json:"user"`
	Org     string          `json:"org"`
	Output  string          `json:"output"`
}

func (s *Server) handleSign(w http.ResponseWriter, r *http.Request) {

	userID, _ := r.Context().Value(userKey).(string)
	orgID, _ := r.Context().Value(orgKey).(string)

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req SignRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", 400)
		return
	}

	binPath, err := filepath.Abs("./bin/privatevault")
	if err != nil {
		http.Error(w, "binary path error", 500)
		return
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	cmd := exec.Command(
		binPath,
		"run",
		"demo",
	)

	cmd.Env = os.Environ()
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		http.Error(w, stderr.String(), 500)
		return
	}

	data, err := os.ReadFile("receipt.json")
	if err != nil {
		http.Error(w, "receipt not found", 500)
		return
	}

	resp := SignResponse{
		Receipt: json.RawMessage(data),
		Status:  "signed",
		User:    userID,
		Org:     orgID,
		Output:  stdout.String(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
