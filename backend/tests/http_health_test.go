package tests

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"sirius-os/backend/internal/config"
	httpserver "sirius-os/backend/internal/http"
)

func TestHealthEndpoint(t *testing.T) {
	cfg := config.Config{
		AppEnv: "test",
		HTTP: config.HTTPConfig{
			Port:           "8080",
			AllowedOrigins: []string{"http://localhost:5173"},
		},
		Auth: config.AuthConfig{
			JWTSigningKey:          "test",
			CPFHashPepper:          "test",
			BiometricEncryptionKey: "0123456789abcdef",
		},
		Rate: config.RateLimitConfig{Requests: 5},
		Face: config.FaceConfig{
			APIURL:           "http://127.0.0.1:8090",
			APISecret:        "test-secret",
			Model:            "ArcFace",
			DetectorBackend:  "retinaface",
			DistanceMetric:   "cosine",
			VerifyThreshold:  0.68,
		},
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	srv := httpserver.NewServer(cfg, logger, nil)
	handler := srv.Handler()

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	resp := httptest.NewRecorder()

	handler.ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.Code)
	}
}
