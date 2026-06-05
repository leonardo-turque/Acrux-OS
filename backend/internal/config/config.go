package config

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

var configFileErrors []string
var requiredConfigMissing map[string]struct{}

type Config struct {
	AppEnv string

	HTTP   HTTPConfig
	DB     DBConfig
	Auth   AuthConfig
	Admin  AdminConfig
	Rate   RateLimitConfig
	Face   FaceConfig
	Email  EmailConfig
	Upload UploadConfig
}

type HTTPConfig struct {
	Port           string
	ReadTimeout    time.Duration
	WriteTimeout   time.Duration
	IdleTimeout    time.Duration
	AllowedOrigins []string
}

type DBConfig struct {
	URL             string
	Host            string
	Port            int
	Name            string
	User            string
	Password        string
	SSLMode         string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

type AuthConfig struct {
	JWTIssuer              string
	JWTAccessTTL           time.Duration
	JWTRefreshTTL          time.Duration
	JWTSigningKey          string
	CPFHashPepper          string
	BiometricEncryptionKey string
	SessionCookieName      string
	SessionSecureCookie    bool
	LockoutAttempts        int
	LockoutWindow          time.Duration
}

type AdminConfig struct {
	Email         string
	Password      string
	SessionSecret string
}

type RateLimitConfig struct {
	Requests int
	Window   time.Duration
}

type FaceConfig struct {
	APIURL                  string
	APISecret               string
	APITimeout              time.Duration
	StartupTimeout          time.Duration
	Model                   string
	DetectorBackend         string
	DistanceMetric          string
	VerifyThreshold         float64
	IdentificationThreshold float64
	IdentificationMargin    float64
	RegisterTokenTTL        time.Duration
}

type EmailConfig struct {
	SMTPHost          string
	SMTPPort          int
	SMTPTimeout       time.Duration
	SMTPUsername      string
	SMTPPassword      string
	SMTPFromEmail     string
	SMTPFromName      string
	SMTPTLSServerName string
	SMTPUseTLS        bool
	SMTPUseStartTLS   bool
	DevMode           bool
	CodeTTL           time.Duration
}

type UploadConfig struct {
	Dir                string
	MaxAttachments     int
	MaxAttachmentBytes int64
}

func Load() (Config, error) {
	configFileErrors = nil
	requiredConfigMissing = map[string]struct{}{}
	loadLocalEnv()

	cfg := Config{
		AppEnv: getRequiredString("APP_ENV"),
		HTTP: HTTPConfig{
			Port:           getFirstString([]string{"API_PORT", "BACKEND_PORT"}, "8080"),
			ReadTimeout:    getDuration("BACKEND_READ_TIMEOUT", 10*time.Second),
			WriteTimeout:   getDuration("BACKEND_WRITE_TIMEOUT", 10*time.Second),
			IdleTimeout:    getDuration("BACKEND_IDLE_TIMEOUT", 60*time.Second),
			AllowedOrigins: getRequiredCSV("ALLOWED_ORIGINS"),
		},
		DB: DBConfig{
			URL:             getString("DATABASE_URL", ""),
			Host:            getFirstRequiredString([]string{"DATABASE_HOST", "POSTGRES_HOST"}),
			Port:            getFirstRequiredInt([]string{"DATABASE_PORT", "POSTGRES_PORT"}),
			Name:            getFirstRequiredString([]string{"DATABASE_NAME", "POSTGRES_DB"}),
			User:            getFirstRequiredString([]string{"DATABASE_USER", "POSTGRES_USER"}),
			Password:        getFirstRequiredString([]string{"DATABASE_PASSWORD", "POSTGRES_PASSWORD"}),
			SSLMode:         getRequiredString("POSTGRES_SSLMODE"),
			MaxOpenConns:    getInt("POSTGRES_MAX_OPEN_CONNS", 20),
			MaxIdleConns:    getInt("POSTGRES_MAX_IDLE_CONNS", 10),
			ConnMaxLifetime: getDuration("POSTGRES_CONN_MAX_LIFETIME", 30*time.Minute),
		},
		Auth: AuthConfig{
			JWTIssuer:              getString("JWT_ISSUER", "acrux-os"),
			JWTAccessTTL:           getDuration("JWT_ACCESS_TTL", 15*time.Minute),
			JWTRefreshTTL:          getDuration("JWT_REFRESH_TTL", 168*time.Hour),
			JWTSigningKey:          getFirstRequiredString([]string{"JWT_SECRET", "JWT_SIGNING_KEY"}),
			CPFHashPepper:          getRequiredString("CPF_HASH_PEPPER"),
			BiometricEncryptionKey: getRequiredString("BIOMETRIC_ENCRYPTION_KEY"),
			SessionCookieName:      getString("SESSION_COOKIE_NAME", "acrux_session"),
			SessionSecureCookie:    getBool("SESSION_SECURE_COOKIE", false),
			LockoutAttempts:        getInt("AUTH_LOCKOUT_ATTEMPTS", 5),
			LockoutWindow:          getDuration("AUTH_LOCKOUT_WINDOW", 15*time.Minute),
		},
		Admin: AdminConfig{
			Email:         getRequiredString("ADMIN_EMAIL"),
			Password:      getRequiredString("ADMIN_PASSWORD"),
			SessionSecret: getRequiredString("ADMIN_SESSION_SECRET"),
		},
		Rate: RateLimitConfig{
			Requests: getInt("RATE_LIMIT_REQUESTS", 10),
			Window:   getDuration("RATE_LIMIT_WINDOW", time.Minute),
		},
		Face: FaceConfig{
			APIURL:                  getRequiredString("FACIAL_API_URL"),
			APISecret:               getRequiredString("FACIAL_API_SECRET"),
			APITimeout:              time.Duration(getInt("FACIAL_API_TIMEOUT_SECONDS", int(getDuration("FACIAL_API_TIMEOUT", 60*time.Second).Seconds()))) * time.Second,
			StartupTimeout:          time.Duration(getInt("FACIAL_API_STARTUP_TIMEOUT_SECONDS", 180)) * time.Second,
			Model:                   getString("FACIAL_MODEL", "ArcFace"),
			DetectorBackend:         getString("FACIAL_DETECTOR_BACKEND", "retinaface"),
			DistanceMetric:          getString("FACIAL_DISTANCE_METRIC", "cosine"),
			VerifyThreshold:         getFloat("FACIAL_VERIFY_THRESHOLD", 0.68),
			IdentificationThreshold: getFloat("FACIAL_IDENTIFICATION_THRESHOLD", 0.55),
			IdentificationMargin:    getFloat("FACIAL_IDENTIFICATION_MARGIN", 0.08),
			RegisterTokenTTL:        getDuration("FACE_REGISTER_TOKEN_TTL", 15*time.Minute),
		},
		Email: loadEmailConfig(),
		Upload: UploadConfig{
			Dir:                getString("UPLOAD_DIR", "uploads"),
			MaxAttachments:     getInt("UPLOAD_MAX_ATTACHMENTS", 10),
			MaxAttachmentBytes: int64(getInt("UPLOAD_MAX_ATTACHMENT_BYTES", 2*1024*1024)),
		},
	}

	if len(configFileErrors) > 0 {
		return Config{}, fmt.Errorf("erro ao ler arquivos de configuração: %s", strings.Join(configFileErrors, "; "))
	}

	if missing := missingRequiredConfig(); len(missing) > 0 {
		return Config{}, fmt.Errorf("variáveis de ambiente obrigatórias ausentes: %s", strings.Join(missing, ", "))
	}

	if cfg.Auth.JWTSigningKey == "" || cfg.Auth.CPFHashPepper == "" {
		return Config{}, fmt.Errorf("JWT_SIGNING_KEY e CPF_HASH_PEPPER são obrigatórios")
	}

	if len(cfg.Auth.BiometricEncryptionKey) < 16 {
		return Config{}, fmt.Errorf("BIOMETRIC_ENCRYPTION_KEY deve ter no mínimo 16 caracteres")
	}
	if cfg.Admin.Email == "" || cfg.Admin.Password == "" || cfg.Admin.SessionSecret == "" {
		return Config{}, fmt.Errorf("ADMIN_EMAIL, ADMIN_PASSWORD e ADMIN_SESSION_SECRET são obrigatórios")
	}
	if cfg.Face.APIURL == "" || cfg.Face.APISecret == "" {
		return Config{}, fmt.Errorf("FACIAL_API_URL e FACIAL_API_SECRET são obrigatórios")
	}
	if strings.EqualFold(cfg.AppEnv, "production") {
		if cfg.Admin.Password == "admin123" {
			return Config{}, fmt.Errorf("ADMIN_PASSWORD deve ser alterado em produção")
		}
		if cfg.Admin.SessionSecret == "change_me_admin_session_secret" {
			return Config{}, fmt.Errorf("ADMIN_SESSION_SECRET deve ser alterado em produção")
		}
		if cfg.Face.APISecret == "dev_facial_internal_secret" {
			return Config{}, fmt.Errorf("FACIAL_API_SECRET deve ser alterado em produção")
		}
		if cfg.Email.DevMode {
			return Config{}, fmt.Errorf("EMAIL_DEV_MODE não pode ficar ativo em produção")
		}
		if cfg.Email.SMTPHost == "" || cfg.Email.SMTPPort <= 0 || cfg.Email.SMTPUsername == "" || cfg.Email.SMTPPassword == "" || cfg.Email.SMTPFromEmail == "" || cfg.Email.SMTPFromName == "" {
			return Config{}, fmt.Errorf("SMTP_HOST, SMTP_PORT, SMTP_USERNAME, SMTP_PASSWORD, SMTP_FROM e SMTP_FROM_NAME são obrigatórios em produção")
		}
	}
	if cfg.Email.SMTPUseTLS && cfg.Email.SMTPUseStartTLS {
		return Config{}, fmt.Errorf("SMTP_USE_TLS e SMTP_USE_STARTTLS não podem ficar ambos ativos")
	}
	if cfg.Email.SMTPPort == 465 && (!cfg.Email.SMTPUseTLS || cfg.Email.SMTPUseStartTLS) {
		return Config{}, fmt.Errorf("SMTP_PORT=465 exige SMTP_USE_TLS=true e SMTP_USE_STARTTLS=false")
	}
	if cfg.Email.SMTPPort == 587 && (!cfg.Email.SMTPUseStartTLS || cfg.Email.SMTPUseTLS) {
		return Config{}, fmt.Errorf("SMTP_PORT=587 exige STARTTLS: SMTP_USE_STARTTLS=true e SMTP_USE_TLS=false")
	}

	return cfg, nil
}

func loadEmailConfig() EmailConfig {
	port := getRequiredInt("SMTP_PORT")
	useTLS := getBool("SMTP_USE_TLS", port == 465)
	useStartTLS := getBool("SMTP_USE_STARTTLS", port == 587)
	return EmailConfig{
		SMTPHost:          getRequiredString("SMTP_HOST"),
		SMTPPort:          port,
		SMTPTimeout:       getDuration("SMTP_TIMEOUT", 10*time.Second),
		SMTPUsername:      getRequiredString("SMTP_USERNAME"),
		SMTPPassword:      getRequiredString("SMTP_PASSWORD"),
		SMTPFromEmail:     getFirstRequiredString([]string{"SMTP_FROM", "SMTP_FROM_EMAIL"}),
		SMTPFromName:      getRequiredString("SMTP_FROM_NAME"),
		SMTPTLSServerName: getString("SMTP_TLS_SERVER_NAME", ""),
		SMTPUseTLS:        useTLS,
		SMTPUseStartTLS:   useStartTLS,
		DevMode:           getBool("EMAIL_DEV_MODE", false),
		CodeTTL:           time.Duration(getInt("EMAIL_CODE_TTL_MINUTES", 15)) * time.Minute,
	}
}

func loadLocalEnv() {
	for _, path := range []string{".env", "../.env", "../../.env"} {
		if err := loadEnvFile(path); err == nil {
			return
		}
	}
}

func loadEnvFile(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || !strings.Contains(line, "=") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		value = strings.Trim(value, `"'`)
		if key == "" {
			continue
		}
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, value)
		}
	}
	return scanner.Err()
}

func (d DBConfig) DSN() string {
	if strings.TrimSpace(d.URL) != "" {
		return strings.TrimSpace(d.URL)
	}

	return d.DSNForDatabase(d.Name)
}

func (d DBConfig) DSNForDatabase(name string) string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		d.Host,
		d.Port,
		d.User,
		d.Password,
		name,
		d.SSLMode,
	)
}

func getFirstString(keys []string, fallback string) string {
	for _, key := range keys {
		if value, ok := lookupConfigValue(key); ok && value != "" {
			return value
		}
	}
	return fallback
}

func getFirstRequiredString(keys []string) string {
	for _, key := range keys {
		if value, ok := lookupConfigValue(key); ok && value != "" {
			return value
		}
	}
	markRequiredMissing(strings.Join(keys, " ou "))
	return ""
}

func getString(key, fallback string) string {
	if value, ok := lookupConfigValue(key); ok {
		return value
	}
	return fallback
}

func getRequiredString(key string) string {
	if value, ok := lookupConfigValue(key); ok && value != "" {
		return value
	}
	markRequiredMissing(key)
	return ""
}

func getFirstInt(keys []string, fallback int) int {
	for _, key := range keys {
		if value, ok := lookupConfigValue(key); ok {
			n, err := strconv.Atoi(strings.TrimSpace(value))
			if err == nil {
				return n
			}
		}
	}
	return fallback
}

func getFirstRequiredInt(keys []string) int {
	for _, key := range keys {
		if value, ok := lookupConfigValue(key); ok && strings.TrimSpace(value) != "" {
			n, err := strconv.Atoi(strings.TrimSpace(value))
			if err == nil {
				return n
			}
			markRequiredMissing(key + " inválida")
			return 0
		}
	}
	markRequiredMissing(strings.Join(keys, " ou "))
	return 0
}

func getInt(key string, fallback int) int {
	if value, ok := lookupConfigValue(key); ok {
		n, err := strconv.Atoi(strings.TrimSpace(value))
		if err == nil {
			return n
		}
	}
	return fallback
}

func getRequiredInt(key string) int {
	if value, ok := lookupConfigValue(key); ok && strings.TrimSpace(value) != "" {
		n, err := strconv.Atoi(strings.TrimSpace(value))
		if err == nil {
			return n
		}
		markRequiredMissing(key + " inválida")
		return 0
	}
	markRequiredMissing(key)
	return 0
}

func getBool(key string, fallback bool) bool {
	if value, ok := lookupConfigValue(key); ok {
		b, err := strconv.ParseBool(strings.TrimSpace(value))
		if err == nil {
			return b
		}
	}
	return fallback
}

func getFloat(key string, fallback float64) float64 {
	if value, ok := lookupConfigValue(key); ok {
		f, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
		if err == nil {
			return f
		}
	}
	return fallback
}

func getDuration(key string, fallback time.Duration) time.Duration {
	if value, ok := lookupConfigValue(key); ok {
		d, err := time.ParseDuration(strings.TrimSpace(value))
		if err == nil {
			return d
		}
	}
	return fallback
}

func getCSV(key string, fallback []string) []string {
	raw := getString(key, "")
	if raw == "" {
		return fallback
	}
	parts := strings.Split(raw, ",")
	items := make([]string, 0, len(parts))
	for _, part := range parts {
		v := strings.TrimSpace(part)
		if v != "" {
			items = append(items, v)
		}
	}
	if len(items) == 0 {
		return fallback
	}
	return items
}

func getRequiredCSV(key string) []string {
	items := getCSV(key, nil)
	if len(items) == 0 {
		markRequiredMissing(key)
	}
	return items
}

func markRequiredMissing(key string) {
	if requiredConfigMissing == nil {
		requiredConfigMissing = map[string]struct{}{}
	}
	requiredConfigMissing[key] = struct{}{}
}

func missingRequiredConfig() []string {
	if len(requiredConfigMissing) == 0 {
		return nil
	}
	items := make([]string, 0, len(requiredConfigMissing))
	for key := range requiredConfigMissing {
		items = append(items, key)
	}
	sort.Strings(items)
	return items
}

func lookupConfigValue(key string) (string, bool) {
	if v, ok := os.LookupEnv(key); ok {
		return strings.TrimSpace(v), true
	}
	path, ok := os.LookupEnv(key + "_FILE")
	if !ok || strings.TrimSpace(path) == "" {
		return "", false
	}
	raw, err := os.ReadFile(strings.TrimSpace(path))
	if err != nil {
		configFileErrors = append(configFileErrors, key+"_FILE="+strings.TrimSpace(path)+": "+err.Error())
		return "", true
	}
	return strings.TrimSpace(string(raw)), true
}
