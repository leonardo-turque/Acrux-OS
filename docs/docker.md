# Docker e Podman

## Arquitetura

O `docker-compose.yml` principal é o arquivo de VPS. Ele não usa `build:` e deve ser acompanhado por um `.env` na mesma pasta. Docker Compose e Podman Compose leem esse arquivo automaticamente para interpolar a configuração.

Serviços:

- `secrets-init`: gera credenciais aleatórias em volume persistente.
- `postgres`: PostgreSQL 16 interno, com `POSTGRES_*_FILE`.
- `facial`: FastAPI/DeepFace em Python 3.11, imagem GHCR, sem porta pública.
- `backend`: API Go, imagem GHCR, sem porta pública direta.
- `frontend`: React/Vite servido por Nginx, único serviço publicado em `80:80`.

Rede interna:

- `acrux_os_private`

Volumes:

- `acrux_os_secrets`: secrets gerados uma vez.
- `acrux_os_postgres_data`: dados do banco.
- `acrux_os_uploads`: anexos do ponto.
- `acrux_os_deepface_models`: cache/pesos do DeepFace.

## Compose de VPS

Uso esperado:

```bash
mkdir acrux-os
cd acrux-os
curl -fsSLO https://raw.githubusercontent.com/leonardo-turque/Acrux-OS/main/docker-compose.yml
curl -fsSLO https://raw.githubusercontent.com/leonardo-turque/Acrux-OS/main/.env.example
cp .env.example .env
nano .env
docker compose up -d
```

Atualização:

```bash
docker compose pull
docker compose up -d
```

O mesmo compose funciona com Podman:

```bash
podman compose up -d
```

Se a instalação expuser apenas o binário legado:

```bash
podman-compose up -d
```

### Podman rootless e porta 80

Em instalações rootless, o kernel pode impedir a publicação de `80:80` com `rootlessport cannot expose privileged port 80`. Libere a porta no host:

```bash
echo 'net.ipv4.ip_unprivileged_port_start=80' | sudo tee /etc/sysctl.d/99-rootless-ports.conf
sudo sysctl --system
podman compose up -d
```

Sem permissão para alterar `sysctl`, use um override Compose com uma porta pública `>= 1024`, por exemplo `8088:80`.

## Compose de build local

Para desenvolver ou validar imagens a partir do código fonte:

```bash
docker compose -f docker-compose.yml -f docker-compose.build.yml up -d --build
```

Com Podman:

```bash
podman compose -f docker-compose.yml -f docker-compose.build.yml up -d --build
```

O overlay `docker-compose.build.yml` troca as imagens remotas por imagens locais:

- `acrux-os-backend:local`
- `acrux-os-frontend:local`
- `acrux-os-facial:local`

## Secrets

O `.env` é a fonte padrão para a configuração do Compose. O serviço `secrets-init` copia valores sensíveis preenchidos no `.env` para arquivos persistentes no volume `acrux_os_secrets`; quando uma chave sensível fica vazia, ele gera um valor aleatório. Depois do primeiro boot, os arquivos existentes não são sobrescritos.

O backend aceita variáveis diretas e também o padrão `_FILE`. No Compose principal, os secrets são entregues por `_FILE` para evitar que valores sensíveis sejam injetados diretamente nos containers da aplicação.

Principais arquivos usados no compose:

- `DATABASE_NAME_FILE=/run/acrux-secrets/postgres_db`
- `DATABASE_USER_FILE=/run/acrux-secrets/postgres_user`
- `DATABASE_PASSWORD_FILE=/run/acrux-secrets/postgres_password`
- `JWT_SECRET_FILE=/run/acrux-secrets/jwt_secret`
- `CPF_HASH_PEPPER_FILE=/run/acrux-secrets/cpf_hash_pepper`
- `BIOMETRIC_ENCRYPTION_KEY_FILE=/run/acrux-secrets/biometric_encryption_key`
- `ADMIN_PASSWORD_FILE=/run/acrux-secrets/admin_password`
- `ADMIN_SESSION_SECRET_FILE=/run/acrux-secrets/admin_session_secret`
- `FACIAL_API_SECRET_FILE=/run/acrux-secrets/facial_api_secret`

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

Para diagnóstico pela API do backend:

- `GET /api/internal/health`
- `GET /api/internal/health/backend`
- `GET /api/internal/health/database`
- `GET /api/internal/health/facial`

## Publicação de imagens

Workflow:

- `.github/workflows/docker-publish.yml`

Publica no GHCR com `GITHUB_TOKEN`:

- `ghcr.io/leonardo-turque/acrux-os/acrux-os-backend:latest`
- `ghcr.io/leonardo-turque/acrux-os/acrux-os-frontend:latest`
- `ghcr.io/leonardo-turque/acrux-os/acrux-os-facial:latest`

Tags Git `v*` geram imagens versionadas:

- `ghcr.io/leonardo-turque/acrux-os/acrux-os-backend:v0.1.0`
- `ghcr.io/leonardo-turque/acrux-os/acrux-os-frontend:v0.1.0`
- `ghcr.io/leonardo-turque/acrux-os/acrux-os-facial:v0.1.0`

Os pacotes GHCR precisam estar públicos para o Compose funcionar sem login. Se estiverem privados, rode `docker login ghcr.io` ou `podman login ghcr.io` na VPS.
