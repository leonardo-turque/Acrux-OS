package http

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"acrux-os/backend/internal/auth"

	"github.com/google/uuid"
)

type contextKey string

const claimsKey contextKey = "claims"
const adminClaimsKey contextKey = "admin_claims"
const requestIDKey contextKey = "request_id"

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (r *statusRecorder) Write(body []byte) (int, error) {
	if r.status == 0 {
		r.WriteHeader(http.StatusOK)
	}
	return r.ResponseWriter.Write(body)
}

func (s *Server) withRecover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				s.logger.Error("panic recuperado", "path", r.URL.Path, "request_id", requestIDFromContext(r.Context()))
				writeError(w, http.StatusInternalServerError, "erro interno")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func (s *Server) withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		requestID := strings.TrimSpace(r.Header.Get("X-Request-ID"))
		if requestID == "" || len(requestID) > 128 {
			requestID = uuid.NewString()
		}
		w.Header().Set("X-Request-ID", requestID)
		ctx := context.WithValue(r.Context(), requestIDKey, requestID)
		recorder := &statusRecorder{ResponseWriter: w}
		next.ServeHTTP(recorder, r.WithContext(ctx))
		status := recorder.status
		if status == 0 {
			status = http.StatusOK
		}
		s.logger.Log(ctx, requestLogLevel(status), "request concluída",
			"request_id", requestID,
			"method", r.Method,
			"path", r.URL.Path,
			"status", status,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}

func (s *Server) withSecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "same-origin")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' blob: data:; connect-src 'self'")
		next.ServeHTTP(w, r)
	})
}

func (s *Server) withCORS(next http.Handler) http.Handler {
	allowMap := make(map[string]struct{}, len(s.cfg.HTTP.AllowedOrigins))
	for _, origin := range s.cfg.HTTP.AllowedOrigins {
		allowMap[origin] = struct{}{}
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" {
			if _, ok := allowMap[origin]; ok {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Access-Control-Allow-Credentials", "true")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Request-ID")
				w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,PATCH,OPTIONS")
			}
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) withAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims, err := s.extractClaimsFromRequest(r)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "autenticação inválida")
			return
		}
		ctx := context.WithValue(r.Context(), claimsKey, claims)
		next(w, r.WithContext(ctx))
	}
}

func (s *Server) withAdminAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims, err := s.extractAdminClaimsFromRequest(r)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "autenticação admin inválida")
			return
		}
		ctx := context.WithValue(r.Context(), adminClaimsKey, claims)
		next(w, r.WithContext(ctx))
	}
}

func (s *Server) withInternalAdminAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims, err := s.extractAdminClaimsFromRequest(r)
		if err != nil {
			writeInternalError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Autenticação administrativa inválida.")
			return
		}
		ctx := context.WithValue(r.Context(), adminClaimsKey, claims)
		next(w, r.WithContext(ctx))
	}
}

func (s *Server) extractClaimsFromRequest(r *http.Request) (auth.Claims, error) {
	cookie, err := r.Cookie("acrux_access")
	if err != nil {
		return auth.Claims{}, err
	}
	claims, err := auth.ParseAndVerifyToken(cookie.Value, s.cfg.Auth.JWTSigningKey, time.Now())
	if err != nil {
		return auth.Claims{}, err
	}
	session, err := s.sessions.GetByID(r.Context(), claims.SessionID)
	if err != nil {
		return auth.Claims{}, err
	}
	if session.RevokedAt.Valid || time.Now().After(session.ExpiresAt) {
		return auth.Claims{}, fmt.Errorf("sessão inválida")
	}
	if ok, err := s.users.UserCanAccess(r.Context(), claims.UserID); err != nil || !ok {
		return auth.Claims{}, fmt.Errorf("acesso bloqueado")
	}
	return claims, nil
}

func (s *Server) extractAdminClaimsFromRequest(r *http.Request) (auth.Claims, error) {
	cookie, err := r.Cookie(adminSessionCookieName)
	if err != nil {
		return auth.Claims{}, err
	}

	claims, err := auth.ParseAndVerifyToken(cookie.Value, s.cfg.Admin.SessionSecret, time.Now())
	if err != nil {
		return auth.Claims{}, err
	}
	s.adminSessionsMu.Lock()
	defer s.adminSessionsMu.Unlock()

	expiresAt, ok := s.adminSessions[claims.SessionID]
	if !ok {
		return auth.Claims{}, fmt.Errorf("sessão admin inválida")
	}
	if time.Now().After(expiresAt) {
		delete(s.adminSessions, claims.SessionID)
		return auth.Claims{}, fmt.Errorf("sessão admin expirada")
	}
	return claims, nil
}

func requestIDFromContext(ctx context.Context) string {
	requestID, _ := ctx.Value(requestIDKey).(string)
	return requestID
}

func requestLogLevel(status int) slog.Level {
	if status >= http.StatusInternalServerError {
		return slog.LevelError
	}
	if status >= http.StatusBadRequest {
		return slog.LevelWarn
	}
	return slog.LevelInfo
}

func getClientIP(r *http.Request) string {
	if forwarded := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); forwarded != "" {
		parts := strings.Split(forwarded, ",")
		if len(parts) > 0 {
			return strings.TrimSpace(parts[0])
		}
	}
	return r.RemoteAddr
}

func claimsFromContext(ctx context.Context) (auth.Claims, bool) {
	claims, ok := ctx.Value(claimsKey).(auth.Claims)
	return claims, ok
}

func adminClaimsFromContext(ctx context.Context) (auth.Claims, bool) {
	claims, ok := ctx.Value(adminClaimsKey).(auth.Claims)
	return claims, ok
}
