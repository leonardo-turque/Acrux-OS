# Backend Architecture

The backend is a Go HTTP API started by `go run ./cmd/api` through the root `go run dev.go` launcher.

Startup sequence:

1. Load `.env`.
2. Connect to PostgreSQL and create the configured database if missing.
3. Run automatic idempotent schema creation with `database.EnsureSchema`.
4. Bootstrap `admin_profiles` from environment credentials only when no persistent profile exists.
5. Start HTTP routes. In local `dev.go`, the launcher waits for facial-service `/ready` before starting the API. In Docker Compose, the backend starts after facial-service `/health` and reports facial readiness through `/api/v1/system/status`.

The old CPF pre-authorization admin flow was removed. Registration now creates `registration_requests`, verifies email, stores a facial embedding, and waits for admin approval. Admin approval selects one or two user areas, defines manager permission per area and creates the definitive `users` record.

HTTP responses follow a normalized envelope:

```json
{ "ok": true, "data": {} }
```

```json
{ "ok": false, "error": { "code": "string", "message": "string" } }
```

`/api/v1/auth/me` returns the authenticated user plus `areas`, `role` and `permissions`. `/api/v1/admin/me` remains the source of truth for administrative sessions.

Focused administrative contracts live under `/api/internal` without changing the existing `/api/v1` clients:

```json
{ "success": true, "data": {}, "message": "Operação realizada com sucesso." }
```

```json
{ "success": false, "error": { "code": "VALIDATION_ERROR", "message": "Dados inválidos." } }
```

`admin_profiles` stores the current admin email, Argon2 password hash and encrypted facial embedding. The environment admin credentials are bootstrap values, not a reset mechanism. Internal admin routes cover self-service email/password/facial updates and member email/password updates.

Important routes:

- `POST /api/v1/auth/register/start`
- `POST /api/v1/auth/register/face`
- `POST /api/v1/auth/register/email/verify`
- `POST /api/v1/auth/login`
- `POST /api/v1/auth/login/face`
- `POST /api/v1/auth/password/forgot`
- `POST /api/v1/auth/password/verify-code`
- `POST /api/v1/auth/password/reset`
- `GET /api/v1/auth/me`
- `GET /api/v1/admin/dashboard`
- `GET /api/v1/admin/me`
- `GET /api/v1/admin/registrations`
- `POST /api/v1/admin/registrations/{id}/approve`
- `POST /api/v1/admin/registrations/{id}/reject`
- `GET /api/v1/areas`
- `GET /api/v1/calendar/events`
- `POST /api/v1/calendar/events`
- `POST /api/v1/attendance/start`
- `POST /api/v1/attendance/finish`
- `GET /api/v1/reports/dashboard`
- `GET /api/v1/reports/export.csv`
- `GET /api/internal/me/facial-status`
- `PATCH /api/internal/me/email`
- `PATCH /api/internal/me/password`
- `POST /api/internal/me/facial`
- `DELETE /api/internal/me/facial`
- `GET /api/internal/admin/users`
- `PATCH /api/internal/admin/users/{id}/email`
- `PATCH /api/internal/admin/users/{id}/password`
- `GET /api/internal/health`
- `GET /api/internal/health/backend`
- `GET /api/internal/health/database`
- `GET /api/internal/health/facial`

## Logs

The backend emits JSON logs with service, timestamp, level, request ID, method, path, response status and duration. Sensitive request bodies are never logged. The facial service uses the same request ID header for operational traces and suppresses repetitive `/health` and `/ready` access logs.

## Permissões

Gestão de área é representada em `user_manager_assignments` e espelhada de forma compatível em `user_area_assignments.is_manager`. O backend valida:

- até 2 áreas por usuário;
- no máximo 1 área gerenciada;
- gestão somente em área da qual o usuário participa;
- escopo de gestor em calendário, membros, ajustes e relatórios.
