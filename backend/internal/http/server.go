package http

import (
	"context"
	"database/sql"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"acrux-os/backend/internal/adminprofile"
	"acrux-os/backend/internal/auth"
	"acrux-os/backend/internal/config"
	emailservice "acrux-os/backend/internal/email"
	"acrux-os/backend/internal/facialclient"
	"acrux-os/backend/internal/identity"
	"acrux-os/backend/internal/operations"
	"acrux-os/backend/internal/security"
	"acrux-os/backend/internal/sessions"
	"acrux-os/backend/internal/users"
)

type pendingRegistration struct {
	Email        string
	FullName     string
	BirthDate    time.Time
	CPFHash      string
	CPFLast4     string
	PasswordHash string
	ExpiresAt    time.Time
}

type Server struct {
	cfg                config.Config
	logger             *slog.Logger
	db                 *sql.DB
	identity           *identity.Repository
	facialClient       *facialclient.Client
	emailer            *emailservice.Service
	users              *users.Repository
	ops                *operations.Repository
	sessions           *sessions.Repository
	limiter            *security.Limiter
	argon2Conf         auth.Argon2Config
	adminProfile       *adminprofile.Repository
	adminCredentialsMu sync.RWMutex
	adminEmail         string
	adminPasswordHash  string

	pendingMu sync.Mutex
	pending   map[string]pendingRegistration

	adminSessionsMu sync.Mutex
	adminSessions   map[string]time.Time
}

func NewServer(cfg config.Config, logger *slog.Logger, db *sql.DB) *Server {
	argon2Conf := auth.DefaultArgon2Config()
	adminPasswordHash := ""
	if strings.TrimSpace(cfg.Admin.Password) != "" {
		hash, err := auth.HashPassword(cfg.Admin.Password, argon2Conf)
		if err != nil {
			panic(err)
		}
		adminPasswordHash = hash
	}
	sanitizedCfg := cfg
	sanitizedCfg.Admin.Password = ""
	if strings.TrimSpace(cfg.Admin.Email) != "" && strings.TrimSpace(cfg.Admin.Password) != "" {
		logger.Info("admin credentials loaded: true")
	} else {
		logger.Info("admin credentials loaded: false")
	}

	return &Server{
		cfg:      sanitizedCfg,
		logger:   logger,
		db:       db,
		identity: identity.NewRepository(db),
		facialClient: facialclient.New(facialclient.Config{
			URL:             cfg.Face.APIURL,
			Secret:          cfg.Face.APISecret,
			Timeout:         cfg.Face.APITimeout,
			Model:           cfg.Face.Model,
			DetectorBackend: cfg.Face.DetectorBackend,
			DistanceMetric:  cfg.Face.DistanceMetric,
		}),
		users:             users.NewRepository(db),
		ops:               operations.NewRepository(db, operations.WithAttachmentStorage(cfg.Upload.Dir, cfg.Upload.MaxAttachments, cfg.Upload.MaxAttachmentBytes)),
		sessions:          sessions.NewRepository(db),
		emailer:           emailservice.NewService(cfg.Email, logger),
		limiter:           security.NewLimiter(cfg.Rate.Requests, cfg.Rate.Window, cfg.Auth.LockoutAttempts, cfg.Auth.LockoutWindow),
		argon2Conf:        argon2Conf,
		adminProfile:      adminprofile.NewRepository(db),
		adminEmail:        strings.ToLower(strings.TrimSpace(cfg.Admin.Email)),
		adminPasswordHash: adminPasswordHash,
		pending:           make(map[string]pendingRegistration),
		adminSessions:     make(map[string]time.Time),
	}
}

func (s *Server) InitializeAdminProfile(ctx context.Context) error {
	if err := s.adminProfile.Ensure(ctx, s.adminEmail, s.adminPasswordHash); err != nil {
		return err
	}
	profile, err := s.adminProfile.Get(ctx)
	if err != nil {
		return err
	}
	s.adminCredentialsMu.Lock()
	s.adminEmail = profile.Email
	s.adminPasswordHash = profile.PasswordHash
	s.adminCredentialsMu.Unlock()
	return nil
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", s.health)
	mux.HandleFunc("GET /ready", s.ready)
	mux.HandleFunc("GET /api/v1/system/status", s.systemStatus)
	mux.HandleFunc("POST /api/v1/auth/register/start", s.registerStart)
	mux.HandleFunc("POST /api/v1/auth/register/precheck", s.registerPrecheck)
	mux.HandleFunc("POST /api/v1/auth/register/face", s.registerFace)
	mux.HandleFunc("POST /api/v1/auth/register/email/verify", s.registerEmailVerify)
	mux.HandleFunc("GET /api/v1/auth/register/status/{id}", s.registerStatus)
	mux.HandleFunc("POST /api/v1/auth/email/send-code", s.resendEmailCode)
	mux.HandleFunc("POST /api/v1/auth/email/verify-code", s.registerEmailVerify)
	mux.HandleFunc("POST /api/v1/auth/login", s.login)
	mux.HandleFunc("POST /api/v1/auth/login/face", s.loginFace)
	mux.HandleFunc("POST /api/v1/auth/logout", s.withAuth(s.logout))
	mux.HandleFunc("GET /api/v1/auth/me", s.withAuth(s.session))
	mux.HandleFunc("GET /api/v1/auth/session", s.withAuth(s.session))
	mux.HandleFunc("POST /api/v1/auth/password/forgot", s.passwordForgot)
	mux.HandleFunc("POST /api/v1/auth/password/verify-code", s.passwordVerifyCode)
	mux.HandleFunc("POST /api/v1/auth/password/reset", s.passwordReset)
	mux.HandleFunc("GET /api/v1/facial/status", s.facialStatus)
	mux.HandleFunc("GET /api/v1/facial/me", s.withAuth(s.facialMe))
	mux.HandleFunc("POST /api/v1/facial/enroll", s.withAuth(s.facialEnroll))
	mux.HandleFunc("POST /api/v1/facial/verify", s.withAuth(s.facialVerify))
	mux.HandleFunc("DELETE /api/v1/facial/me", s.withAuth(s.facialDeleteMe))
	mux.HandleFunc("GET /api/v1/dashboard/me", s.withAuth(s.dashboardMe))
	mux.HandleFunc("GET /api/v1/dashboard/me/activity", s.withAuth(s.dashboardActivity))
	mux.HandleFunc("POST /api/v1/admin/login", s.adminLogin)
	mux.HandleFunc("POST /api/v1/admin/logout", s.withAdminAuth(s.adminLogout))
	mux.HandleFunc("GET /api/v1/admin/me", s.withAdminAuth(s.adminMe))
	mux.HandleFunc("GET /api/v1/admin/dashboard", s.withAdminAuth(s.adminDashboard))
	mux.HandleFunc("GET /api/v1/admin/registrations", s.withAdminAuth(s.adminListRegistrations))
	mux.HandleFunc("GET /api/v1/admin/registrations/{id}", s.withAdminAuth(s.adminGetRegistration))
	mux.HandleFunc("POST /api/v1/admin/registrations/{id}/approve", s.withAdminAuth(s.adminApproveRegistration))
	mux.HandleFunc("POST /api/v1/admin/registrations/{id}/reject", s.withAdminAuth(s.adminRejectRegistration))
	mux.HandleFunc("GET /api/v1/admin/users", s.withAdminAuth(s.adminListUsers))
	mux.HandleFunc("POST /api/v1/admin/users/{id}/block", s.withAdminAuth(s.adminBlockUser))
	mux.HandleFunc("POST /api/v1/admin/users/{id}/unblock", s.withAdminAuth(s.adminUnblockUser))
	mux.HandleFunc("DELETE /api/v1/admin/users/{id}", s.withAdminAuth(s.adminDeleteUser))
	mux.HandleFunc("GET /api/v1/areas", s.areasList)
	mux.HandleFunc("GET /api/v1/managed-areas", s.managedAreasList)
	mux.HandleFunc("GET /api/v1/areas/{id}/members", s.areasMembers)
	mux.HandleFunc("GET /api/v1/calendar/events", s.calendarEvents)
	mux.HandleFunc("POST /api/v1/calendar/events", s.calendarCreateEvent)
	mux.HandleFunc("GET /api/v1/calendar/events/{id}", s.calendarGetEvent)
	mux.HandleFunc("DELETE /api/v1/calendar/events/{id}", s.calendarDeleteEvent)
	mux.HandleFunc("GET /api/v1/manager/events", s.managerEvents)
	mux.HandleFunc("POST /api/v1/manager/events", s.managerCreateEvent)
	mux.HandleFunc("GET /api/v1/manager/events/{id}", s.managerGetEvent)
	mux.HandleFunc("PATCH /api/v1/manager/events/{id}", s.managerUpdateEvent)
	mux.HandleFunc("DELETE /api/v1/manager/events/{id}", s.managerEventDelete)
	mux.HandleFunc("GET /api/v1/manager/events/{id}/attendance", s.managerEventAttendance)
	mux.HandleFunc("GET /api/v1/manager/events/{id}/attendance.csv", s.managerEventAttendanceCSV)
	mux.HandleFunc("PATCH /api/v1/manager/events/{id}/participants/{userId}", s.managerEventParticipantUpdate)
	mux.HandleFunc("POST /api/v1/manager/events/{id}/cancel", s.managerEventCancel)
	mux.HandleFunc("GET /api/v1/schedules/required", s.requiredSchedules)
	mux.HandleFunc("POST /api/v1/schedules/required/area", s.requiredScheduleAreaCreate)
	mux.HandleFunc("POST /api/v1/schedules/required/member", s.requiredScheduleMemberCreate)
	mux.HandleFunc("GET /api/v1/attendance/me", s.withAuth(s.attendanceMe))
	mux.HandleFunc("GET /api/v1/attendance/{id}", s.withAuth(s.attendanceGet))
	mux.HandleFunc("POST /api/v1/attendance/start", s.withAuth(s.attendanceStart))
	mux.HandleFunc("POST /api/v1/attendance/finish", s.withAuth(s.attendanceFinish))
	mux.HandleFunc("POST /api/v1/attendance/{id}/adjustments", s.withAuth(s.attendanceAdjustmentCreateForSession))
	mux.HandleFunc("POST /api/v1/attendance/adjustments", s.withAuth(s.attendanceAdjustmentCreate))
	mux.HandleFunc("GET /api/v1/attendance/adjustments/pending", s.attendancePendingAdjustments)
	mux.HandleFunc("GET /api/v1/attendance/adjustments", s.attendanceAdjustments)
	mux.HandleFunc("POST /api/v1/attendance/adjustments/{id}/approve", s.attendanceAdjustmentApprove)
	mux.HandleFunc("POST /api/v1/attendance/adjustments/{id}/reject", s.attendanceAdjustmentReject)
	mux.HandleFunc("GET /api/v1/reports/attendance", s.reportsDashboard)
	mux.HandleFunc("GET /api/v1/reports/activity", s.reportsDashboard)
	mux.HandleFunc("GET /api/v1/reports/hours", s.reportsDashboard)
	mux.HandleFunc("GET /api/v1/reports/dashboard", s.reportsDashboard)
	mux.HandleFunc("GET /api/v1/reports/export.csv", s.reportsExportCSV)
	mux.HandleFunc("GET /api/v1/financeiro/movimentacoes", s.financeListTransactions)
	mux.HandleFunc("POST /api/v1/financeiro/movimentacoes", s.financeCreateTransaction)
	mux.HandleFunc("POST /api/v1/financeiro/movimentacoes/venda", s.salesCreate)
	mux.HandleFunc("GET /api/v1/financeiro/movimentacoes/{id}", s.financeGetTransaction)
	mux.HandleFunc("PATCH /api/v1/financeiro/movimentacoes/{id}", s.financeUpdateTransaction)
	mux.HandleFunc("DELETE /api/v1/financeiro/movimentacoes/{id}", s.financeCancelTransaction)
	mux.HandleFunc("PATCH /api/v1/financeiro/movimentacoes/{id}/cancelar", s.financeCancelTransaction)
	mux.HandleFunc("GET /api/v1/financeiro/resumo", s.financeSummary)
	mux.HandleFunc("GET /api/v1/financeiro/relatorios/entradas", s.financeIncomeReport)
	mux.HandleFunc("GET /api/v1/financeiro/relatorios/saidas", s.financeExpenseReport)
	mux.HandleFunc("GET /api/v1/financeiro/relatorios/formas-pagamento", s.financePaymentMethodsReport)
	mux.HandleFunc("GET /api/v1/financeiro/relatorios/mensal", s.financeMonthlyReport)
	mux.HandleFunc("GET /api/v1/financeiro/relatorios/anual", s.financeAnnualReport)
	mux.HandleFunc("GET /api/v1/financeiro/relatorios/produtos", s.financeProductReport)
	mux.HandleFunc("GET /api/v1/financeiro/relatorios/lucro", s.financeProfitReport)
	mux.HandleFunc("GET /api/v1/financeiro/relatorios/export.csv", s.financeExportCSV)
	mux.HandleFunc("GET /api/v1/produtos", s.productsList)
	mux.HandleFunc("POST /api/v1/produtos", s.productsCreate)
	mux.HandleFunc("GET /api/v1/produtos/{id}", s.productsGet)
	mux.HandleFunc("PATCH /api/v1/produtos/{id}", s.productsUpdate)
	mux.HandleFunc("PUT /api/v1/produtos/{id}", s.productsUpdate)
	mux.HandleFunc("PATCH /api/v1/produtos/{id}/ativar", s.productsActivate)
	mux.HandleFunc("PATCH /api/v1/produtos/{id}/desativar", s.productsDeactivate)
	mux.HandleFunc("DELETE /api/v1/produtos/{id}", s.productsDeactivate)
	mux.HandleFunc("GET /api/v1/vendas", s.salesList)
	mux.HandleFunc("POST /api/v1/vendas", s.salesCreate)
	mux.HandleFunc("GET /api/v1/vendas/{id}", s.salesGet)
	mux.HandleFunc("PATCH /api/v1/vendas/{id}/cancelar", s.salesCancel)
	mux.HandleFunc("POST /api/v1/account/change-email/start", s.withAuth(s.accountChangeEmailStart))
	mux.HandleFunc("POST /api/v1/account/change-email/verify", s.withAuth(s.accountChangeEmailVerify))
	mux.HandleFunc("POST /api/v1/account/change-password", s.withAuth(s.accountChangePassword))
	mux.HandleFunc("POST /api/v1/internal/email/test", s.withAdminAuth(s.internalEmailTest))
	mux.HandleFunc("GET /api/internal/health", s.internalHealth)
	mux.HandleFunc("GET /api/internal/health/backend", s.internalBackendHealth)
	mux.HandleFunc("GET /api/internal/health/database", s.internalDatabaseHealth)
	mux.HandleFunc("GET /api/internal/health/facial", s.internalFacialHealth)
	mux.HandleFunc("GET /api/internal/me", s.withInternalAdminAuth(s.internalAdminMe))
	mux.HandleFunc("PATCH /api/internal/me/email", s.withInternalAdminAuth(s.internalAdminUpdateEmail))
	mux.HandleFunc("PATCH /api/internal/me/password", s.withInternalAdminAuth(s.internalAdminUpdatePassword))
	mux.HandleFunc("POST /api/internal/me/facial", s.withInternalAdminAuth(s.internalAdminSaveFacial))
	mux.HandleFunc("DELETE /api/internal/me/facial", s.withInternalAdminAuth(s.internalAdminDeleteFacial))
	mux.HandleFunc("GET /api/internal/me/facial-status", s.withInternalAdminAuth(s.internalAdminFacialStatus))
	mux.HandleFunc("GET /api/internal/admin/users", s.withInternalAdminAuth(s.internalAdminListUsers))
	mux.HandleFunc("PATCH /api/internal/admin/users/{id}/email", s.withInternalAdminAuth(s.internalAdminUpdateUserEmail))
	mux.HandleFunc("PATCH /api/internal/admin/users/{id}/password", s.withInternalAdminAuth(s.internalAdminUpdateUserPassword))

	return s.withRecover(
		s.withCORS(
			s.withSecurityHeaders(
				s.withLogging(mux),
			),
		),
	)
}

func (s *Server) Start(ctx context.Context) error {
	httpServer := &http.Server{
		Addr:         ":" + s.cfg.HTTP.Port,
		Handler:      s.Handler(),
		ReadTimeout:  s.cfg.HTTP.ReadTimeout,
		WriteTimeout: s.cfg.HTTP.WriteTimeout,
		IdleTimeout:  s.cfg.HTTP.IdleTimeout,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = httpServer.Shutdown(shutdownCtx)
	}()

	s.logger.Info("http server iniciado", "port", s.cfg.HTTP.Port)
	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"time":   time.Now().UTC(),
	})
}

func (s *Server) ready(w http.ResponseWriter, r *http.Request) {
	if s.db != nil {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := s.db.PingContext(ctx); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{
				"status":   "not_ready",
				"database": "error",
				"time":     time.Now().UTC(),
			})
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status":   "ready",
		"database": "ok",
		"time":     time.Now().UTC(),
	})
}

func (s *Server) systemStatus(w http.ResponseWriter, r *http.Request) {
	databaseStatus := "ok"
	if s.db != nil {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := s.db.PingContext(ctx); err != nil {
			databaseStatus = "error"
		}
	}
	facialHealth := "error"
	facialReady := false
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	if health, err := s.facialClient.Health(ctx); err == nil && health != "" {
		facialHealth = health
	}
	if ready, err := s.facialClient.Ready(ctx); err == nil {
		facialReady = ready.Status == "ready" && ready.ModelLoaded && ready.DetectorLoaded
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"backend":  "ok",
		"database": databaseStatus,
		"facial": map[string]any{
			"health": facialHealth,
			"ready":  facialReady,
		},
		"time": time.Now().UTC(),
	})
}
