# Backend Architecture

The backend is a Go HTTP API started by `go run ./cmd/api` through the root `go run dev.go` launcher.

Startup sequence:

1. Load `.env`.
2. Connect to PostgreSQL and create the configured database if missing.
3. Run automatic idempotent schema creation with `database.EnsureSchema`.
4. Start HTTP routes. In local `dev.go`, the launcher waits for facial-service `/ready` before starting the API. In Docker Compose, the backend starts after facial-service `/health` and reports facial readiness through `/api/v1/system/status`.

The old CPF pre-authorization admin flow was removed. Registration now creates `registration_requests`, verifies email, stores a facial embedding, and waits for admin approval. Admin approval selects one or two user areas, defines manager permission per area and creates the definitive `users` record.

HTTP responses follow a normalized envelope:

```json
{ "ok": true, "data": {} }
```

```json
{ "ok": false, "error": { "code": "string", "message": "string" } }
```

`/api/v1/auth/me` returns the authenticated user plus `areas`, `role` and `permissions`. `/api/v1/admin/me` remains the source of truth for administrative sessions.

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

## Permissões

Gestão de área é representada em `user_manager_assignments` e espelhada de forma compatível em `user_area_assignments.is_manager`. O backend valida:

- até 2 áreas por usuário;
- no máximo 1 área gerenciada;
- gestão somente em área da qual o usuário participa;
- escopo de gestor em calendário, membros, ajustes e relatórios.
