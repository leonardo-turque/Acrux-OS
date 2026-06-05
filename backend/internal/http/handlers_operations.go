package http

import (
	"database/sql"
	"encoding/csv"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"

	"acrux-os/backend/internal/auth"
	emailservice "acrux-os/backend/internal/email"
	"acrux-os/backend/internal/facialclient"
	"acrux-os/backend/internal/identity"
	"acrux-os/backend/internal/operations"
	"acrux-os/backend/internal/users"
)

const adminDBActorID = "00000000-0000-0000-0000-000000000000"

type principal struct {
	ID    string
	Admin bool
}

type eventRequest struct {
	Title           string   `json:"title"`
	Description     string   `json:"description"`
	AreaID          string   `json:"area_id"`
	AreaIDCamel     string   `json:"areaId"`
	EventType       string   `json:"event_type"`
	TargetType      string   `json:"target_type"`
	TargetTypeCamel string   `json:"targetType"`
	TargetUserID    string   `json:"target_user_id"`
	TargetUserCamel string   `json:"targetUserId"`
	StartsAt        string   `json:"starts_at"`
	StartsAtCamel   string   `json:"startsAt"`
	EndsAt          string   `json:"ends_at"`
	EndsAtCamel     string   `json:"endsAt"`
	Location        string   `json:"location"`
	MeetingURL      string   `json:"meeting_url"`
	MeetingURLCamel string   `json:"meetingUrl"`
	AssigneeIDs     []string `json:"assignee_ids"`
	AssigneeCamel   []string `json:"assigneeIds"`
}
type eventParticipantRequest struct {
	Status string `json:"status"`
	Notes  string `json:"notes"`
}
type scheduleRequest struct {
	AreaID    string `json:"area_id"`
	UserID    string `json:"user_id"`
	Weekday   int    `json:"weekday"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
}
type attendanceStartRequest struct {
	AreaID      string `json:"area_id"`
	ImageBase64 string `json:"image_base64"`
}
type attendanceFinishRequest struct {
	ImageBase64 string                       `json:"image_base64"`
	AreaID      string                       `json:"area_id"`
	ReportText  string                       `json:"report_text"`
	Links       []string                     `json:"links"`
	Attachments []operations.AttachmentInput `json:"attachments"`
}
type adjustmentRequest struct {
	WorkSessionID       string `json:"work_session_id"`
	AreaID              string `json:"area_id"`
	RequestedStartAt    string `json:"requested_start_at"`
	RequestedStartedAt  string `json:"requestedStartedAt"`
	RequestedEndAt      string `json:"requested_end_at"`
	RequestedFinishedAt string `json:"requestedFinishedAt"`
	Reason              string `json:"reason"`
}
type adjustmentReviewRequest struct {
	Note            string `json:"note"`
	ReviewNote      string `json:"reviewNote"`
	ReviewNoteSnake string `json:"review_note"`
}
type blockUserRequest struct {
	Reason string `json:"reason"`
	EndsAt string `json:"ends_at"`
}
type minimumHoursRequest struct {
	MinimumHours float64 `json:"minimum_hours"`
}
type changeEmailStartRequest struct {
	Email       string `json:"email"`
	ImageBase64 string `json:"image_base64"`
}
type changeEmailVerifyRequest struct {
	Email string `json:"email"`
	Code  string `json:"code"`
}
type changePasswordRequest struct {
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
	ImageBase64          string `json:"image_base64"`
}

func (s *Server) requestPrincipal(r *http.Request) (principal, bool) {
	if claims, err := s.extractClaimsFromRequest(r); err == nil {
		return principal{ID: claims.UserID}, true
	}
	if _, err := s.extractAdminClaimsFromRequest(r); err == nil {
		return principal{ID: adminDBActorID, Admin: true}, true
	}
	return principal{}, false
}

func writeOperationError(w http.ResponseWriter, err error) {
	if errors.Is(err, operations.ErrForbidden) {
		writeError(w, http.StatusForbidden, "acesso negado")
		return
	}
	if errors.Is(err, operations.ErrInvalidInput) {
		writeError(w, http.StatusBadRequest, "dados inválidos")
		return
	}
	if errors.Is(err, operations.ErrConflict) {
		writeError(w, http.StatusConflict, "solicitação já revisada ou não está mais pendente")
		return
	}
	if errors.Is(err, operations.ErrNotFound) || errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "registro não encontrado")
		return
	}
	if errors.Is(err, operations.ErrOpenSessionExists) {
		writeError(w, http.StatusConflict, "já existe uma jornada em andamento")
		return
	}
	writeError(w, http.StatusInternalServerError, "erro interno")
}

func statusLabel(status string) string {
	switch status {
	case "open":
		return "Em andamento"
	case "completed":
		return "Concluído"
	case "adjustment_pending":
		return "Ajuste pendente"
	case "adjusted":
		return "Ajustado"
	case "pending":
		return "Pendente"
	case "approved":
		return "Aprovado"
	case "rejected":
		return "Rejeitado"
	case "active":
		return "Ativo"
	case "blocked":
		return "Bloqueado"
	case "disabled":
		return "Desativado"
	default:
		return status
	}
}

func parseOptionalTime(value string) (sql.NullTime, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return sql.NullTime{}, nil
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04", "2006-01-02 15:04"} {
		if t, err := time.Parse(layout, value); err == nil {
			return sql.NullTime{Time: t, Valid: true}, nil
		}
	}
	return sql.NullTime{}, fmt.Errorf("horário inválido")
}

func parseRequiredTime(value string) (time.Time, error) {
	nt, err := parseOptionalTime(value)
	if err != nil || !nt.Valid {
		return time.Time{}, fmt.Errorf("horário inválido")
	}
	return nt.Time, nil
}

func firstText(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func (s *Server) verifyOwnFace(r *http.Request, userID, imageBase64 string) error {
	if strings.TrimSpace(imageBase64) == "" {
		return &facialclient.Error{StatusCode: http.StatusBadRequest, Kind: "invalid_face", Message: "imagem facial obrigatória"}
	}
	tpl, err := s.users.GetActiveFaceTemplateByUserID(r.Context(), userID)
	if err != nil {
		return err
	}
	verified, err := s.facialClient.Verify(r.Context(), imageBase64, tpl.Embedding, facialclient.VerifyOptions{Model: tpl.Model, DetectorBackend: tpl.DetectorBackend, DistanceMetric: tpl.DistanceMetric})
	if err != nil {
		return err
	}
	if !verified.FaceDetected || !verified.Verified || verified.Distance > s.cfg.Face.VerifyThreshold {
		return &facialclient.Error{StatusCode: http.StatusUnauthorized, Kind: "invalid_face", Message: "facial inválido"}
	}
	return nil
}

func (s *Server) areasList(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	items, err := s.ops.ListAreasForActor(r.Context(), p.ID, p.Admin)
	if err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) managedAreasList(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	items, err := s.ops.ListManagedAreasForActor(r.Context(), p.ID, p.Admin)
	if err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) areasMembers(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	items, err := s.ops.AreaMembers(r.Context(), p.ID, r.PathValue("id"), p.Admin)
	if err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) calendarEvents(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	q := r.URL.Query()
	items, err := s.ops.ListEvents(r.Context(), p.ID, p.Admin, q.Get("area_id"), q.Get("member_id"), q.Get("from"), q.Get("to"), "")
	if err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) calendarGetEvent(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	item, err := s.ops.GetEvent(r.Context(), p.ID, p.Admin, r.PathValue("id"))
	if err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) calendarCreateEvent(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	var req eventRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "dados inválidos")
		return
	}
	startsAt, err := parseRequiredTime(firstText(req.StartsAt, req.StartsAtCamel))
	if err != nil {
		writeError(w, http.StatusBadRequest, "horário inicial inválido")
		return
	}
	endsAt, err := parseOptionalTime(firstText(req.EndsAt, req.EndsAtCamel))
	if err != nil {
		writeError(w, http.StatusBadRequest, "horário final inválido")
		return
	}
	assignees := req.AssigneeIDs
	if len(assignees) == 0 {
		assignees = req.AssigneeCamel
	}
	item, err := s.ops.CreateEvent(r.Context(), p.ID, p.Admin, operations.EventInput{
		Title: strings.TrimSpace(req.Title), Description: req.Description,
		AreaID: firstText(req.AreaID, req.AreaIDCamel), EventType: req.EventType,
		TargetType: firstText(req.TargetType, req.TargetTypeCamel), TargetUserID: firstText(req.TargetUserID, req.TargetUserCamel),
		StartsAt: startsAt, EndsAt: endsAt, Location: req.Location, MeetingURL: firstText(req.MeetingURL, req.MeetingURLCamel), AssigneeIDs: assignees,
	})
	if err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) managerEvents(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	items, err := s.ops.ListManagerEvents(r.Context(), p.ID, p.Admin)
	if err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) managerGetEvent(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	item, err := s.ops.GetManagerEvent(r.Context(), p.ID, p.Admin, r.PathValue("id"))
	if err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) managerCreateEvent(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	var req eventRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "dados inválidos")
		return
	}
	startsAt, err := parseRequiredTime(firstText(req.StartsAt, req.StartsAtCamel))
	if err != nil {
		writeError(w, http.StatusBadRequest, "horário inicial inválido")
		return
	}
	endsAt, err := parseOptionalTime(firstText(req.EndsAt, req.EndsAtCamel))
	if err != nil || !endsAt.Valid {
		writeError(w, http.StatusBadRequest, "horário final inválido")
		return
	}
	if !endsAt.Time.After(startsAt) {
		writeError(w, http.StatusBadRequest, "horário final deve ser depois do início")
		return
	}
	assignees := req.AssigneeIDs
	if len(assignees) == 0 {
		assignees = req.AssigneeCamel
	}
	item, err := s.ops.CreateEvent(r.Context(), p.ID, p.Admin, operations.EventInput{
		Title: strings.TrimSpace(req.Title), Description: req.Description,
		AreaID: firstText(req.AreaID, req.AreaIDCamel), EventType: req.EventType,
		TargetType: firstText(req.TargetType, req.TargetTypeCamel), TargetUserID: firstText(req.TargetUserID, req.TargetUserCamel),
		StartsAt: startsAt, EndsAt: endsAt, Location: req.Location, MeetingURL: firstText(req.MeetingURL, req.MeetingURLCamel), AssigneeIDs: assignees,
	})
	if err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) managerUpdateEvent(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	var req eventRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "dados inválidos")
		return
	}
	startsAt, err := parseRequiredTime(firstText(req.StartsAt, req.StartsAtCamel))
	if err != nil {
		writeError(w, http.StatusBadRequest, "horário inicial inválido")
		return
	}
	endsAt, err := parseOptionalTime(firstText(req.EndsAt, req.EndsAtCamel))
	if err != nil || !endsAt.Valid {
		writeError(w, http.StatusBadRequest, "horário final inválido")
		return
	}
	item, err := s.ops.UpdateEvent(r.Context(), p.ID, p.Admin, r.PathValue("id"), operations.EventInput{
		Title: strings.TrimSpace(req.Title), Description: req.Description,
		AreaID:     firstText(req.AreaID, req.AreaIDCamel),
		TargetType: firstText(req.TargetType, req.TargetTypeCamel), TargetUserID: firstText(req.TargetUserID, req.TargetUserCamel),
		StartsAt: startsAt, EndsAt: endsAt, Location: req.Location, MeetingURL: firstText(req.MeetingURL, req.MeetingURLCamel),
	})
	if err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) managerEventAttendance(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	report, err := s.ops.EventAttendanceReport(r.Context(), p.ID, p.Admin, r.PathValue("id"))
	if err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, report)
}

func (s *Server) managerEventAttendanceCSV(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	report, err := s.ops.EventAttendanceReport(r.Context(), p.ID, p.Admin, r.PathValue("id"))
	if err != nil {
		writeOperationError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="comparecimento-evento-acrux-os.csv"`)
	writer := csv.NewWriter(w)
	_ = writer.Write([]string{"Evento", "Área", "Início", "Fim", "Participante", "Email", "Status", "Fonte", "Entrada", "Saída", "Observação"})
	endsAt := ""
	if report.Event.EndsAt.Valid {
		endsAt = report.Event.EndsAt.Time.UTC().Format(time.RFC3339)
	}
	for _, participant := range report.Participants {
		checkedIn := ""
		if participant.CheckedInAt.Valid {
			checkedIn = participant.CheckedInAt.Time.UTC().Format(time.RFC3339)
		}
		checkedOut := ""
		if participant.CheckedOutAt.Valid {
			checkedOut = participant.CheckedOutAt.Time.UTC().Format(time.RFC3339)
		}
		_ = writer.Write([]string{
			report.Event.Title,
			report.Event.AreaName,
			report.Event.StartsAt.UTC().Format(time.RFC3339),
			endsAt,
			participant.FullName,
			participant.Email,
			participant.Status,
			participant.AttendanceSource,
			checkedIn,
			checkedOut,
			participant.Notes,
		})
	}
	writer.Flush()
}

func (s *Server) managerEventParticipantUpdate(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	var req eventParticipantRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "dados inválidos")
		return
	}
	report, err := s.ops.UpdateEventParticipant(r.Context(), p.ID, p.Admin, r.PathValue("id"), r.PathValue("userId"), operations.EventParticipantUpdateInput{Status: req.Status, Notes: req.Notes})
	if err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, report)
}

func (s *Server) managerEventCancel(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	if err := s.ops.CancelEvent(r.Context(), p.ID, p.Admin, r.PathValue("id")); err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"message": "evento cancelado"})
}

func (s *Server) managerEventDelete(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	if err := s.ops.DeleteEvent(r.Context(), p.ID, p.Admin, r.PathValue("id")); err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"message": "evento excluído"})
}

func (s *Server) calendarDeleteEvent(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	if err := s.ops.DeleteEvent(r.Context(), p.ID, p.Admin, r.PathValue("id")); err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"message": "evento removido"})
}

func (s *Server) requiredSchedules(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	q := r.URL.Query()
	items, err := s.ops.ListRequiredSchedules(r.Context(), p.ID, p.Admin, q.Get("area_id"), q.Get("user_id"))
	if err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) requiredScheduleAreaCreate(w http.ResponseWriter, r *http.Request) {
	s.createRequiredSchedule(w, r, false)
}
func (s *Server) requiredScheduleMemberCreate(w http.ResponseWriter, r *http.Request) {
	s.createRequiredSchedule(w, r, true)
}
func (s *Server) createRequiredSchedule(w http.ResponseWriter, r *http.Request, member bool) {
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	var req scheduleRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "dados inválidos")
		return
	}
	var item operations.RequiredSchedule
	var err error
	input := operations.ScheduleInput{AreaID: req.AreaID, UserID: req.UserID, Weekday: req.Weekday, StartTime: req.StartTime, EndTime: req.EndTime}
	if member {
		item, err = s.ops.CreateMemberSchedule(r.Context(), p.ID, p.Admin, input)
	} else {
		item, err = s.ops.CreateAreaSchedule(r.Context(), p.ID, p.Admin, input)
	}
	if err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) attendanceMe(w http.ResponseWriter, r *http.Request) {
	claims, _ := claimsFromContext(r.Context())
	items, err := s.ops.ListMyAttendance(r.Context(), claims.UserID)
	if err != nil {
		writeOperationError(w, err)
		return
	}
	current, _ := s.ops.CurrentWorkSession(r.Context(), claims.UserID)
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "current": current})
}

func (s *Server) attendanceGet(w http.ResponseWriter, r *http.Request) {
	claims, _ := claimsFromContext(r.Context())
	item, err := s.ops.GetWorkSession(r.Context(), claims.UserID, r.PathValue("id"))
	if err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) attendanceStart(w http.ResponseWriter, r *http.Request) {
	claims, _ := claimsFromContext(r.Context())
	var req attendanceStartRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "dados inválidos")
		return
	}
	if err := s.verifyOwnFace(r, claims.UserID, req.ImageBase64); err != nil {
		writeFacialClientError(w, err)
		return
	}
	item, err := s.ops.OpenWorkSession(r.Context(), claims.UserID, req.AreaID)
	if err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) attendanceFinish(w http.ResponseWriter, r *http.Request) {
	claims, _ := claimsFromContext(r.Context())
	var req attendanceFinishRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "dados inválidos")
		return
	}
	if strings.TrimSpace(req.ReportText) == "" {
		writeError(w, http.StatusBadRequest, "relatório obrigatório")
		return
	}
	if err := s.verifyOwnFace(r, claims.UserID, req.ImageBase64); err != nil {
		writeFacialClientError(w, err)
		return
	}
	item, err := s.ops.FinishWorkSession(r.Context(), claims.UserID, operations.FinishWorkSessionInput{
		AreaID: req.AreaID, ReportText: req.ReportText, Links: req.Links, Attachments: req.Attachments,
	})
	if err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) attendanceAdjustmentCreate(w http.ResponseWriter, r *http.Request) {
	claims, _ := claimsFromContext(r.Context())
	var req adjustmentRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "dados inválidos")
		return
	}
	start, err := parseRequiredTime(firstText(req.RequestedStartAt, req.RequestedStartedAt))
	if err != nil {
		writeError(w, http.StatusBadRequest, "entrada inválida")
		return
	}
	end, err := parseOptionalTime(firstText(req.RequestedEndAt, req.RequestedFinishedAt))
	if err != nil {
		writeError(w, http.StatusBadRequest, "saída inválida")
		return
	}
	item, err := s.ops.RequestAdjustment(r.Context(), claims.UserID, operations.AdjustmentInput{WorkSessionID: req.WorkSessionID, AreaID: req.AreaID, RequestedStartAt: start, RequestedEndAt: end, Reason: req.Reason})
	if err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) attendanceAdjustmentCreateForSession(w http.ResponseWriter, r *http.Request) {
	claims, _ := claimsFromContext(r.Context())
	var req adjustmentRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "dados inválidos")
		return
	}
	req.WorkSessionID = r.PathValue("id")
	startValue := firstText(req.RequestedStartAt, req.RequestedStartedAt)
	endValue := firstText(req.RequestedEndAt, req.RequestedFinishedAt)
	start, err := parseOptionalTime(startValue)
	if err != nil {
		writeError(w, http.StatusBadRequest, "entrada inválida")
		return
	}
	end, err := parseOptionalTime(endValue)
	if err != nil {
		writeError(w, http.StatusBadRequest, "saída inválida")
		return
	}
	item, err := s.ops.RequestAdjustment(r.Context(), claims.UserID, operations.AdjustmentInput{WorkSessionID: req.WorkSessionID, AreaID: req.AreaID, RequestedStartAt: start.Time, RequestedEndAt: end, Reason: req.Reason})
	if err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) attendanceAdjustments(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	items, err := s.ops.ListAdjustments(r.Context(), p.ID, p.Admin, r.URL.Query().Get("status"))
	if err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) attendancePendingAdjustments(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	items, err := s.ops.ListPendingReviewAdjustments(r.Context(), p.ID, p.Admin)
	if err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) attendanceAdjustmentApprove(w http.ResponseWriter, r *http.Request) {
	s.reviewAdjustment(w, r, "approved")
}
func (s *Server) attendanceAdjustmentReject(w http.ResponseWriter, r *http.Request) {
	s.reviewAdjustment(w, r, "rejected")
}
func (s *Server) reviewAdjustment(w http.ResponseWriter, r *http.Request, status string) {
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	var req adjustmentReviewRequest
	_ = decodeJSON(w, r, &req)
	item, err := s.ops.ReviewAdjustment(r.Context(), p.ID, p.Admin, r.PathValue("id"), status, firstText(req.Note, req.ReviewNote, req.ReviewNoteSnake))
	if err != nil {
		writeOperationError(w, err)
		return
	}
	if user, err := s.users.FindUserByID(r.Context(), item.RequestedByUserID); err == nil {
		_ = s.emailer.SendAdjustmentReviewed(r.Context(), user.Email, status == "approved")
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) reportsDashboard(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	q := r.URL.Query()
	data, err := s.ops.ReportDashboard(r.Context(), p.ID, p.Admin, q.Get("area_id"), q.Get("from"), q.Get("to"))
	if err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, data)
}

func (s *Server) dashboardActivity(w http.ResponseWriter, r *http.Request) {
	claims, _ := claimsFromContext(r.Context())
	data, err := s.ops.UserActivity(r.Context(), claims.UserID, 90)
	if err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, data)
}

func (s *Server) areaMemberMinimumHoursUpdate(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	var req minimumHoursRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "dados inválidos")
		return
	}
	if req.MinimumHours < 0 || math.IsNaN(req.MinimumHours) || math.IsInf(req.MinimumHours, 0) {
		writeError(w, http.StatusBadRequest, "mínimo inválido")
		return
	}
	item, err := s.ops.UpsertMemberHourRequirement(r.Context(), p.ID, p.Admin, r.PathValue("id"), r.PathValue("userId"), req.MinimumHours)
	if err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) reportsExportCSV(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	q := r.URL.Query()
	rows, err := s.ops.ExportAttendanceRows(r.Context(), p.ID, p.Admin, q.Get("area_id"), q.Get("from"), q.Get("to"))
	if err != nil {
		writeOperationError(w, err)
		return
	}
	_ = s.ops.RecordExport(r.Context(), p.ID, "attendance", "csv", map[string]any{
		"area_id": q.Get("area_id"),
		"from":    q.Get("from"),
		"to":      q.Get("to"),
	})
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="relatorio-presenca-acrux-os.csv"`)
	writer := csv.NewWriter(w)
	_ = writer.Write([]string{"Membro", "Email", "Área", "Início", "Fim", "Status", "Horas", "Relatório"})
	for _, row := range rows {
		endedAt := ""
		if row.EndedAt.Valid {
			endedAt = row.EndedAt.Time.UTC().Format(time.RFC3339)
		}
		report := ""
		if row.ReportText.Valid {
			report = row.ReportText.String
		}
		_ = writer.Write([]string{
			row.MemberName,
			row.MemberEmail,
			row.AreaName,
			row.StartedAt.UTC().Format(time.RFC3339),
			endedAt,
			statusLabel(row.Status),
			fmt.Sprintf("%.2f", row.Hours),
			report,
		})
	}
	writer.Flush()
}

func (s *Server) managerBlockUser(w http.ResponseWriter, r *http.Request) {
	claims, _ := claimsFromContext(r.Context())
	var req blockUserRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "dados inválidos")
		return
	}
	endsAt, err := parseOptionalTime(req.EndsAt)
	if err != nil || !endsAt.Valid {
		writeError(w, http.StatusBadRequest, "bloqueio de gestor exige data final")
		return
	}
	ok, err := s.ops.CanManageUser(r.Context(), claims.UserID, r.PathValue("id"))
	if err != nil || !ok {
		writeError(w, http.StatusForbidden, "acesso negado")
		return
	}
	if err := s.ops.BlockUser(r.Context(), claims.UserID, r.PathValue("id"), req.Reason, endsAt); err != nil {
		writeOperationError(w, err)
		return
	}
	if user, err := s.users.FindUserByID(r.Context(), r.PathValue("id")); err == nil {
		_ = s.emailer.SendAccountBlocked(r.Context(), user.Email, req.Reason)
	}
	writeJSON(w, http.StatusOK, map[string]any{"message": "membro bloqueado temporariamente"})
}

func (s *Server) adminBlockUser(w http.ResponseWriter, r *http.Request) {
	var req blockUserRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "dados inválidos")
		return
	}
	endsAt, err := parseOptionalTime(req.EndsAt)
	if err != nil {
		writeError(w, http.StatusBadRequest, "data de desbloqueio inválida")
		return
	}
	if err := s.ops.BlockUser(r.Context(), adminDBActorID, r.PathValue("id"), req.Reason, endsAt); err != nil {
		writeOperationError(w, err)
		return
	}
	if user, err := s.users.FindUserByID(r.Context(), r.PathValue("id")); err == nil {
		_ = s.emailer.SendAccountBlocked(r.Context(), user.Email, req.Reason)
	}
	writeJSON(w, http.StatusOK, map[string]any{"message": "usuário bloqueado"})
}

func (s *Server) adminUnblockUser(w http.ResponseWriter, r *http.Request) {
	if err := s.ops.UnblockUser(r.Context(), adminDBActorID, r.PathValue("id")); err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"message": "usuário desbloqueado"})
}

func (s *Server) adminDeleteUser(w http.ResponseWriter, r *http.Request) {
	if err := s.ops.DeleteUser(r.Context(), adminDBActorID, r.PathValue("id")); err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"message": "usuário removido"})
}

func (s *Server) accountChangeEmailStart(w http.ResponseWriter, r *http.Request) {
	claims, _ := claimsFromContext(r.Context())
	var req changeEmailStartRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "dados inválidos")
		return
	}
	email, err := identity.NormalizeMemberEmail(req.Email)
	if err != nil {
		writeError(w, http.StatusBadRequest, "email do membro deve usar @"+identity.MemberEmailDomain)
		return
	}
	inUse, err := s.users.EmailInUse(r.Context(), email, claims.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "erro interno")
		return
	}
	if inUse {
		writeError(w, http.StatusConflict, "email já cadastrado")
		return
	}
	if err := s.verifyOwnFace(r, claims.UserID, req.ImageBase64); err != nil {
		writeFacialClientError(w, err)
		return
	}
	code, err := emailservice.NewCode()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "erro interno")
		return
	}
	if err := s.users.SaveAccountEmailChangeCode(r.Context(), claims.UserID, email, auth.HashOpaqueToken(code), time.Now().Add(s.cfg.Email.CodeTTL)); err != nil {
		writeError(w, http.StatusBadRequest, "não foi possível iniciar alteração de email")
		return
	}
	if err := s.emailer.SendVerificationCode(r.Context(), email, code); err != nil {
		writeError(w, http.StatusServiceUnavailable, "Não foi possível enviar o código neste momento. Verifique se o e-mail informado está correto e tente novamente.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"message": "Enviamos um código de verificação para o e-mail informado."})
}

func (s *Server) accountChangeEmailVerify(w http.ResponseWriter, r *http.Request) {
	claims, _ := claimsFromContext(r.Context())
	var req changeEmailVerifyRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "dados inválidos")
		return
	}
	email, err := identity.NormalizeMemberEmail(req.Email)
	if err != nil {
		writeError(w, http.StatusBadRequest, "email do membro deve usar @"+identity.MemberEmailDomain)
		return
	}
	if err := s.users.VerifyAccountEmailChange(r.Context(), claims.UserID, email, auth.HashOpaqueToken(strings.TrimSpace(req.Code)), time.Now()); err != nil {
		if errors.Is(err, users.ErrDuplicateUser) {
			writeError(w, http.StatusConflict, "email já cadastrado")
			return
		}
		writeError(w, http.StatusBadRequest, "Código inválido ou expirado. Confira o código recebido ou solicite um novo envio.")
		return
	}
	_ = s.ops.Audit(r.Context(), "user", claims.UserID, "account.email_changed", "user", claims.UserID, getClientIP(r), nil)
	writeJSON(w, http.StatusOK, map[string]any{"message": "email alterado"})
}

func (s *Server) accountChangePassword(w http.ResponseWriter, r *http.Request) {
	claims, _ := claimsFromContext(r.Context())
	var req changePasswordRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "dados inválidos")
		return
	}
	if req.Password != req.PasswordConfirmation {
		writeError(w, http.StatusBadRequest, "senhas não conferem")
		return
	}
	if err := auth.ValidatePasswordStrength(req.Password); err != nil {
		writeWeakPasswordError(w)
		return
	}
	if err := s.verifyOwnFace(r, claims.UserID, req.ImageBase64); err != nil {
		writeFacialClientError(w, err)
		return
	}
	hash, err := auth.HashPassword(req.Password, s.argon2Conf)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "erro interno")
		return
	}
	if err := s.users.ChangePassword(r.Context(), claims.UserID, hash); err != nil {
		writeError(w, http.StatusInternalServerError, "erro interno")
		return
	}
	_ = s.ops.Audit(r.Context(), "user", claims.UserID, "account.password_changed", "user", claims.UserID, getClientIP(r), nil)
	writeJSON(w, http.StatusOK, map[string]any{"message": "senha alterada"})
}
