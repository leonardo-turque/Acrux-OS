# Docker

## Arquitetura

O `docker-compose.yml` principal é o arquivo de VPS. Ele não usa `build:` e pode ser copiado sozinho para um servidor.

Serviços:

- `secrets-init`: gera credenciais aleatórias em volume persistente.
- `postgres`: PostgreSQL 16 interno, com `POSTGRES_*_FILE`.
- `facial`: FastAPI/DeepFace em Python 3.11, imagem GHCR, sem porta pública.
- `backend`: API Go, imagem GHCR, sem porta pública direta.
- `frontend`: React/Vite servido por Nginx, único serviço publicado em `80:80`.

Rede interna:

- `sirius_os_private`

Volumes:

- `sirius_os_secrets`: secrets gerados uma vez.
- `sirius_os_postgres_data`: dados do banco.
- `sirius_os_uploads`: anexos do ponto.
- `sirius_os_deepface_models`: cache/pesos do DeepFace.

## Compose de VPS

Uso esperado:

```bash
mkdir sirius-os
cd sirius-os
curl -fsSLO https://raw.githubusercontent.com/leonardo-turque/Sirius-OS/main/docker-compose.yml
docker compose up -d
```

Atualização:

```bash
docker compose pull
docker compose up -d
```

## Compose de build local

Para desenvolver ou validar imagens a partir do código fonte:

```bash
docker compose -f docker-compose.yml -f docker-compose.build.yml up -d --build
```

O overlay `docker-compose.build.yml` troca as imagens remotas por imagens locais:

- `sirius-os-backend:local`
- `sirius-os-frontend:local`
- `sirius-os-facial:local`

## Secrets

O backend aceita variáveis diretas e também o padrão `_FILE`. Variável direta tem prioridade sobre arquivo.

Principais arquivos usados no compose:

- `DATABASE_NAME_FILE=/run/sirius-secrets/postgres_db`
- `DATABASE_USER_FILE=/run/sirius-secrets/postgres_user`
- `DATABASE_PASSWORD_FILE=/run/sirius-secrets/postgres_password`
- `JWT_SECRET_FILE=/run/sirius-secrets/jwt_secret`
- `CPF_HASH_PEPPER_FILE=/run/sirius-secrets/cpf_hash_pepper`
- `BIOMETRIC_ENCRYPTION_KEY_FILE=/run/sirius-secrets/biometric_encryption_key`
- `ADMIN_PASSWORD_FILE=/run/sirius-secrets/admin_password`
- `ADMIN_SESSION_SECRET_FILE=/run/sirius-secrets/admin_session_secret`
- `FACIAL_API_SECRET_FILE=/run/sirius-secrets/facial_api_secret`

O PostgreSQL usa:

- `POSTGRES_USER_FILE`
- `POSTGRES_PASSWORD_FILE`
- `POSTGRES_DB_FILE`

## Rotas

- `/`: arquivos estáticos do React.
- `/dashboard`, `/calendar`, `/manager/events`, `/manager/adjustments`: fallback para `index.html`.
- `/api/`: proxy Nginx para `backend:8080`.
- `/health` e `/ready`: proxy para o backend.

O frontend usa chamadas relativas (`/api/v1/...`), então o build de produção não depende de `localhost`.

## Healthchecks

- `postgres`: `pg_isready` lendo usuário/database do volume de secrets.
- `facial`: `GET /health`.
- `backend`: `GET /ready`, validando conexão com banco.
- `frontend`: `GET /health`, via proxy Nginx.

Readiness real do DeepFace fica em `GET /ready` no container `facial`; durante warmup pode retornar `503`.

## Publicação de imagens

Workflow:

- `.github/workflows/docker-publish.yml`

Publica no GHCR com `GITHUB_TOKEN`:

- `ghcr.io/leonardo-turque/sirius-os/sirius-os-backend:latest`
- `ghcr.io/leonardo-turque/sirius-os/sirius-os-frontend:latest`
- `ghcr.io/leonardo-turque/sirius-os/sirius-os-facial:latest`

Tags Git `v*` geram imagens versionadas:

- `ghcr.io/leonardo-turque/sirius-os/sirius-os-backend:v0.1.0`
- `ghcr.io/leonardo-turque/sirius-os/sirius-os-frontend:v0.1.0`
- `ghcr.io/leonardo-turque/sirius-os/sirius-os-facial:v0.1.0`

Os pacotes GHCR precisam estar públicos para `docker compose up -d` funcionar sem login. Se estiverem privados, rode `docker login ghcr.io` na VPS.
