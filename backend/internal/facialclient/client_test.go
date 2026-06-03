package facialclient

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestClientAddsInternalSecretAndEnrolls(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Internal-Secret") != "secret" {
			t.Fatalf("missing internal secret")
		}
		if r.URL.Path != "/v1/face/enroll" {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(EnrollResponse{
			FaceDetected:    true,
			Embedding:       []float64{0.1, 0.2},
			Model:           "ArcFace",
			DetectorBackend: "retinaface",
		})
	}))
	defer server.Close()

	client := New(Config{URL: server.URL, Secret: "secret", Timeout: time.Second})
	resp, err := client.Enroll(context.Background(), "image")
	if err != nil {
		t.Fatalf("enroll: %v", err)
	}
	if !resp.FaceDetected || len(resp.Embedding) != 2 {
		t.Fatalf("unexpected response: %#v", resp)
	}
}

func TestClientReturnsSafeError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		_ = json.NewEncoder(w).Encode(map[string]string{"detail": "nenhum rosto detectado"})
	}))
	defer server.Close()

	client := New(Config{URL: server.URL, Secret: "secret", Timeout: time.Second})
	_, err := client.Enroll(context.Background(), "image")
	if err == nil {
		t.Fatalf("expected error")
	}
	clientErr, ok := err.(*Error)
	if !ok {
		t.Fatalf("expected facialclient.Error, got %T", err)
	}
	if clientErr.Message != "nenhum rosto detectado" {
		t.Fatalf("unexpected message %q", clientErr.Message)
	}
}
