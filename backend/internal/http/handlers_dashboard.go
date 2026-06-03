package http

import "net/http"

func (s *Server) dashboardMe(w http.ResponseWriter, r *http.Request) {
	claims, ok := claimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "sessão inválida")
		return
	}
	u, err := s.users.FindUserByID(r.Context(), claims.UserID)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "sessão inválida")
		return
	}
	writeJSON(w, http.StatusOK, s.serializeAuthenticatedUser(r.Context(), u))
}
