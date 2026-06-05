package http

import (
	"encoding/json"
	"errors"
	"net/http"
)

const maxJSONBody = 32 << 20 // 32MB

var (
	errBadRequest   = errors.New("requisição inválida")
	errUnauthorized = errors.New("credenciais inválidas")
	errForbidden    = errors.New("acesso negado")
)

type successResponse struct {
	OK   bool `json:"ok"`
	Data any  `json:"data"`
}

type apiErrorPayload struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type errorResponse struct {
	OK    bool            `json:"ok"`
	Error apiErrorPayload `json:"error"`
}

type internalSuccessResponse struct {
	Success bool   `json:"success"`
	Data    any    `json:"data"`
	Message string `json:"message,omitempty"`
}

type internalErrorResponse struct {
	Success bool            `json:"success"`
	Error   apiErrorPayload `json:"error"`
}

const weakPasswordMessage = "A senha deve conter pelo menos 8 caracteres, uma letra maiúscula, uma letra minúscula, um número e um caractere especial."
const emailSendUnavailableMessage = "Não foi possível enviar o código de verificação no momento. Tente novamente em alguns minutos."

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(successResponse{
		OK:   true,
		Data: payload,
	})
}

func writeInternalJSON(w http.ResponseWriter, status int, payload any, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(internalSuccessResponse{
		Success: true,
		Data:    payload,
		Message: message,
	})
}

func writeInternalError(w http.ResponseWriter, status int, code, msg string) {
	if msg == "" {
		msg = "Não foi possível processar a solicitação."
	}
	if code == "" {
		code = "INTERNAL_ERROR"
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(internalErrorResponse{
		Success: false,
		Error: apiErrorPayload{
			Code:    code,
			Message: msg,
		},
	})
}

func writeWeakPasswordError(w http.ResponseWriter) {
	writeErrorWithCode(w, http.StatusBadRequest, "WEAK_PASSWORD", weakPasswordMessage)
}

func writeInternalWeakPasswordError(w http.ResponseWriter) {
	writeInternalError(w, http.StatusBadRequest, "WEAK_PASSWORD", weakPasswordMessage)
}

func writeErrorWithCode(w http.ResponseWriter, status int, code, msg string) {
	if msg == "" {
		msg = "não foi possível processar a solicitação"
	}
	if code == "" {
		code = defaultErrorCode(status)
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(errorResponse{
		OK: false,
		Error: apiErrorPayload{
			Code:    code,
			Message: msg,
		},
	})
}

func writeError(w http.ResponseWriter, status int, msg string) {
	if msg == "" {
		msg = "não foi possível processar a solicitação"
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(errorResponse{
		OK: false,
		Error: apiErrorPayload{
			Code:    defaultErrorCode(status),
			Message: msg,
		},
	})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxJSONBody)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return errBadRequest
	}
	return nil
}

func defaultErrorCode(status int) string {
	switch status {
	case http.StatusBadRequest:
		return "bad_request"
	case http.StatusUnauthorized:
		return "unauthorized"
	case http.StatusForbidden:
		return "forbidden"
	case http.StatusNotFound:
		return "not_found"
	case http.StatusConflict:
		return "conflict"
	case http.StatusTooManyRequests:
		return "rate_limited"
	case http.StatusGatewayTimeout:
		return "timeout"
	case http.StatusServiceUnavailable:
		return "service_unavailable"
	default:
		return "internal_error"
	}
}
