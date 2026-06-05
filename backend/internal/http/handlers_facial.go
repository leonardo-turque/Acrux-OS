package http

import (
	"errors"
	"net/http"
	"strings"

	"acrux-os/backend/internal/users"
)

type facialImageRequest struct {
	ImageBase64 string `json:"image_base64"`
}

func (s *Server) facialStatus(w http.ResponseWriter, r *http.Request) {
	status, ready := s.facialHealthStatus(r.Context())
	if !ready {
		writeError(w, http.StatusServiceUnavailable, "Serviço facial indisponível no momento.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      ready,
		"service": "facial",
		"status":  status,
		"ready":   ready,
		"message": "Serviço facial disponível.",
	})
}

func (s *Server) facialMe(w http.ResponseWriter, r *http.Request) {
	claims, _ := claimsFromContext(r.Context())
	user, err := s.users.FindUserByID(r.Context(), claims.UserID)
	if err != nil {
		writeError(w, http.StatusNotFound, "usuário não encontrado")
		return
	}
	faceStatus := "missing"
	if user.FaceEnrolled {
		faceStatus = "enrolled"
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"user_id":     user.ID,
		"has_facial":  user.FaceEnrolled,
		"face_status": faceStatus,
	})
}

func (s *Server) facialEnroll(w http.ResponseWriter, r *http.Request) {
	claims, _ := claimsFromContext(r.Context())
	var req facialImageRequest
	if err := decodeJSON(w, r, &req); err != nil || strings.TrimSpace(req.ImageBase64) == "" {
		writeError(w, http.StatusBadRequest, "imagem facial obrigatória")
		return
	}
	enroll, err := s.facialClient.Enroll(r.Context(), req.ImageBase64)
	if err != nil {
		writeFacialClientError(w, err)
		return
	}
	if !enroll.FaceDetected || enroll.FaceCount != 1 || len(enroll.Embedding) == 0 {
		writeError(w, http.StatusBadRequest, "é necessário exatamente um rosto na imagem")
		return
	}
	if err := s.users.SaveUserFaceTemplate(r.Context(), claims.UserID, users.FaceTemplate{
		Model:           firstNonEmpty(enroll.Model, s.cfg.Face.Model),
		DetectorBackend: firstNonEmpty(enroll.DetectorBackend, s.cfg.Face.DetectorBackend),
		DistanceMetric:  s.cfg.Face.DistanceMetric,
		Embedding:       enroll.Embedding,
	}); err != nil {
		if errors.Is(err, users.ErrUserNotFound) {
			writeError(w, http.StatusNotFound, "usuário não encontrado")
			return
		}
		s.logger.Error("erro ao salvar facial do usuário", "error", err)
		writeError(w, http.StatusInternalServerError, "erro interno")
		return
	}
	_ = s.ops.Audit(r.Context(), "user", claims.UserID, "facial.enrolled", "user", claims.UserID, getClientIP(r), nil)
	writeJSON(w, http.StatusOK, map[string]any{"has_facial": true, "message": "facial cadastrada"})
}

func (s *Server) facialVerify(w http.ResponseWriter, r *http.Request) {
	claims, _ := claimsFromContext(r.Context())
	var req facialImageRequest
	if err := decodeJSON(w, r, &req); err != nil || strings.TrimSpace(req.ImageBase64) == "" {
		writeError(w, http.StatusBadRequest, "imagem facial obrigatória")
		return
	}
	if err := s.verifyOwnFace(r, claims.UserID, req.ImageBase64); err != nil {
		writeFacialClientError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"verified": true, "message": "facial verificada"})
}

func (s *Server) facialDeleteMe(w http.ResponseWriter, r *http.Request) {
	claims, _ := claimsFromContext(r.Context())
	if err := s.users.DeleteUserFaceTemplate(r.Context(), claims.UserID); err != nil {
		if errors.Is(err, users.ErrUserNotFound) {
			writeError(w, http.StatusNotFound, "usuário não encontrado")
			return
		}
		s.logger.Error("erro ao remover facial do usuário", "error", err)
		writeError(w, http.StatusInternalServerError, "erro interno")
		return
	}
	_ = s.ops.Audit(r.Context(), "user", claims.UserID, "facial.deleted", "user", claims.UserID, getClientIP(r), nil)
	writeJSON(w, http.StatusOK, map[string]any{"has_facial": false, "message": "facial removida"})
}
