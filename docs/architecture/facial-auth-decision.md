# Facial Authentication Decision

Facial login is now 1:N identification. The user does not provide email or CPF.

Flow:

1. Frontend captures one image.
2. Backend calls `facial-service` `/v1/face/represent`.
3. Backend compares the embedding with active templates in PostgreSQL using cosine distance.
4. Authentication succeeds only when exactly one face is detected, the best distance is below `FACIAL_IDENTIFICATION_THRESHOLD`, and the distance gap to the second candidate is at least `FACIAL_IDENTIFICATION_MARGIN`.

Defaults:

- `FACIAL_IDENTIFICATION_THRESHOLD=0.55`
- `FACIAL_IDENTIFICATION_MARGIN=0.08`

Ambiguous matches are denied. Pending/rejected users are denied. If the template table grows large, create a new Linear issue for vector indexing or approximate nearest-neighbor search.

## Readiness and warmup

The facial service exposes:

- `GET /health`: process is alive.
- `GET /ready`: DeepFace detector/model are loaded and ready.

During startup, the service warms up RetinaFace and ArcFace. Until warmup completes, `/ready` returns HTTP 503 with `status=warming_up`, and face endpoints also return 503 instead of accepting login attempts.

The backend facial client uses `FACIAL_API_TIMEOUT_SECONDS`, default 60 seconds, for normal calls. Local startup uses `FACIAL_API_STARTUP_TIMEOUT_SECONDS`, default 180 seconds, in `dev.go` while waiting for `/ready`.

## Ponto e configurações com validação facial

Além do login 1:N, o backend usa verificação 1:1 contra o template ativo do usuário autenticado para iniciar/finalizar ponto e para alterações sensíveis de conta. Isso reduz risco de sessão roubada alterar senha/email ou registrar jornada sem a presença do usuário.
