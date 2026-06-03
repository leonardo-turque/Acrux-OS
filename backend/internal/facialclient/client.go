package facialclient

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

type Config struct {
	URL             string
	Secret          string
	Timeout         time.Duration
	Model           string
	DetectorBackend string
	DistanceMetric  string
}

type Client struct {
	baseURL  string
	secret   string
	http     *http.Client
	model    string
	detector string
	metric   string
}

type EnrollResponse struct {
	FaceDetected    bool      `json:"face_detected"`
	FaceCount       int       `json:"face_count"`
	Embedding       []float64 `json:"embedding"`
	Model           string    `json:"model"`
	DetectorBackend string    `json:"detector_backend"`
}

type VerifyResponse struct {
	Verified     bool    `json:"verified"`
	Distance     float64 `json:"distance"`
	Threshold    float64 `json:"threshold"`
	FaceDetected bool    `json:"face_detected"`
	Confidence   float64 `json:"confidence"`
}

type StatusResponse struct {
	Status         string `json:"status"`
	ModelLoaded    bool   `json:"model_loaded"`
	DetectorLoaded bool   `json:"detector_loaded"`
}

type VerifyOptions struct {
	Model           string
	DetectorBackend string
	DistanceMetric  string
}

type Error struct {
	StatusCode int
	Message    string
	Kind       string
}

func (e *Error) Error() string { return e.Message }

func New(cfg Config) *Client {
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 60 * time.Second
	}
	return &Client{
		baseURL:  strings.TrimRight(cfg.URL, "/"),
		secret:   cfg.Secret,
		http:     &http.Client{Timeout: timeout},
		model:    cfg.Model,
		detector: cfg.DetectorBackend,
		metric:   cfg.DistanceMetric,
	}
}

func (c *Client) Health(ctx context.Context) (string, error) {
	var out StatusResponse
	if err := c.get(ctx, "/health", &out); err != nil {
		return "", err
	}
	return out.Status, nil
}

func (c *Client) Ready(ctx context.Context) (StatusResponse, error) {
	var out StatusResponse
	err := c.get(ctx, "/ready", &out)
	return out, err
}

func (c *Client) Enroll(ctx context.Context, imageBase64 string) (EnrollResponse, error) {
	var out EnrollResponse
	err := c.post(ctx, "/v1/face/enroll", map[string]any{"image_base64": imageBase64}, &out)
	return out, err
}

func (c *Client) Represent(ctx context.Context, imageBase64 string) (EnrollResponse, error) {
	var out EnrollResponse
	err := c.post(ctx, "/v1/face/represent", map[string]any{"image_base64": imageBase64}, &out)
	return out, err
}

func (c *Client) Verify(ctx context.Context, imageBase64 string, storedEmbedding []float64, options VerifyOptions) (VerifyResponse, error) {
	var out VerifyResponse
	err := c.post(ctx, "/v1/face/verify", map[string]any{
		"image_base64":     imageBase64,
		"stored_embedding": storedEmbedding,
		"model":            firstNonEmpty(options.Model, c.model),
		"detector_backend": firstNonEmpty(options.DetectorBackend, c.detector),
		"distance_metric":  firstNonEmpty(options.DistanceMetric, c.metric),
	}, &out)
	return out, err
}

func (c *Client) get(ctx context.Context, path string, out any) error {
	if c.baseURL == "" {
		return &Error{StatusCode: http.StatusServiceUnavailable, Message: "serviço facial indisponível", Kind: "unavailable"}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return fmt.Errorf("criar requisição facial: %w", err)
	}
	if c.secret != "" {
		req.Header.Set("X-Internal-Secret", c.secret)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return classifyRequestError(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return decodeErrorResponse(resp)
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("decodificar resposta facial: %w", err)
	}
	return nil
}

func (c *Client) post(ctx context.Context, path string, payload any, out any) error {
	if c.baseURL == "" || c.secret == "" {
		return &Error{StatusCode: http.StatusServiceUnavailable, Message: "serviço facial indisponível", Kind: "unavailable"}
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("serializar payload facial: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("criar requisição facial: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Internal-Secret", c.secret)

	resp, err := c.http.Do(req)
	if err != nil {
		return classifyRequestError(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return decodeErrorResponse(resp)
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("decodificar resposta facial: %w", err)
	}
	return nil
}

func classifyRequestError(err error) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return &Error{StatusCode: http.StatusGatewayTimeout, Message: "a verificação demorou demais", Kind: "timeout"}
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return &Error{StatusCode: http.StatusGatewayTimeout, Message: "a verificação demorou demais", Kind: "timeout"}
	}
	return &Error{StatusCode: http.StatusServiceUnavailable, Message: "serviço facial indisponível", Kind: "unavailable"}
}

func decodeErrorResponse(resp *http.Response) error {
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	var errorBody struct {
		Error  string `json:"error"`
		Detail any    `json:"detail"`
		Status string `json:"status"`
	}
	_ = json.Unmarshal(raw, &errorBody)
	message := strings.TrimSpace(errorBody.Error)
	if message == "" {
		if detail, ok := errorBody.Detail.(string); ok {
			message = strings.TrimSpace(detail)
		}
		if detail, ok := errorBody.Detail.(map[string]any); ok {
			if status, _ := detail["status"].(string); status == "warming_up" {
				message = "serviço facial ainda está carregando"
			}
		}
	}
	if message == "" && errorBody.Status == "warming_up" {
		message = "serviço facial ainda está carregando"
	}
	if message == "" {
		message = "não foi possível validar a face"
	}
	kind := "invalid_face"
	if resp.StatusCode == http.StatusServiceUnavailable {
		kind = "warming_up"
	}
	if resp.StatusCode == http.StatusGatewayTimeout {
		kind = "timeout"
	}
	return &Error{StatusCode: resp.StatusCode, Message: message, Kind: kind}
}

func firstNonEmpty(value, fallback string) string {
	if strings.TrimSpace(value) != "" {
		return value
	}
	return fallback
}
