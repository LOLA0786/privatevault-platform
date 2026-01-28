package api

import (
	"context"
	"net/http"
	"strings"

	"github.com/LOLA0786/privatevault-platform/auth"
)

type contextKey string

const (
	userKey contextKey = "userID"
	orgKey  contextKey = "orgID"
)

func (s *Server) authMiddleware(next http.HandlerFunc) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		h := r.Header.Get("Authorization")

		if h == "" {
			http.Error(w, "missing auth header", 401)
			return
		}

		parts := strings.SplitN(h, " ", 2)

		if len(parts) != 2 || parts[0] != "Bearer" {
			http.Error(w, "invalid auth format", 401)
			return
		}

		userID, orgID, err := auth.VerifyToken(parts[1])
		if err != nil {
			http.Error(w, "invalid token", 401)
			return
		}

		ctx := context.WithValue(r.Context(), userKey, userID)
		ctx = context.WithValue(ctx, orgKey, orgID)

		next(w, r.WithContext(ctx))
	}
}
