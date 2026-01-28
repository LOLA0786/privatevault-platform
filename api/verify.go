package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/LOLA0786/privatevault-platform/store"
)

type VerifyRequest struct {
	ReceiptID string `json:"receipt_id"`
}

type VerifyResponse struct {
	Valid  bool   `json:"valid"`
	Output string `json:"output"`
}

func (s *Server) handleVerify(w http.ResponseWriter, r *http.Request) {

	userID, _ := r.Context().Value(userKey).(string)
	orgID, _ := r.Context().Value(orgKey).(string)

	_ = userID // reserved for audit

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req VerifyRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", 400)
		return
	}

	data, err := store.LoadReceipt(orgID, req.ReceiptID)
	if err != nil {
		http.Error(w, "receipt not found", 404)
		return
	}

	tmp, err := os.CreateTemp("", "receipt-*.json")
	if err != nil {
		http.Error(w, "temp error", 500)
		return
	}
	defer os.Remove(tmp.Name())

	tmp.Write(data)
	tmp.Close()

	binPath, err := filepath.Abs("./bin/privatevault")
	if err != nil {
		http.Error(w, "binary path error", 500)
		return
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	cmd := exec.Command(binPath, "verify", tmp.Name())

	cmd.Env = os.Environ()
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err = cmd.Run()

	resp := VerifyResponse{
		Valid:  err == nil,
		Output: stdout.String() + stderr.String(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
