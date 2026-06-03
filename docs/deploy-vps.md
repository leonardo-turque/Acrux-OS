# Deploy em VPS com Docker Compose

Este guia sobe o Sirius OS completo em uma VPS usando apenas o `docker-compose.yml`. O usuário final não precisa clonar o repositório nem criar `.env`.

## Pré-requisitos

- VPS Linux com acesso SSH.
- Docker Engine.
- Docker Compose plugin recente, com suporte a `depends_on.condition: service_completed_successfully`.
- Porta `80/tcp` liberada no firewall.

## Instalação inicial

Crie uma pasta e copie o compose:

```bash
mkdir sirius-os
cd sirius-os
nano docker-compose.yml
```

Cole o conteúdo do `docker-compose.yml` publicado no repositório. Alternativa, se o repositório estiver público:

```bash
curl -fsSLO https://raw.githubusercontent.com/leonardo-turque/Sirius-OS/main/docker-compose.yml
```

Suba a stack:

```bash
docker compose up -d
```

O Docker baixará as imagens prontas do GHCR:

- `ghcr.io/leonardo-turque/sirius-os/sirius-os-backend:latest`
- `ghcr.io/leonardo-turque/sirius-os/sirius-os-frontend:latest`
- `ghcr.io/leonardo-turque/sirius-os/sirius-os-facial:latest`

Se os pacotes GHCR estiverem privados, faça login antes:

```bash
docker login ghcr.io
```

## Secrets automáticos

O serviço `secrets-init` gera secrets fortes no primeiro boot e salva no volume nomeado `sirius_os_secrets`. Ele não imprime os valores nos logs e não sobrescreve arquivos existentes.

Arquivos gerados:

- `postgres_user`
- `postgres_password`
- `postgres_db`
- `jwt_secret`
- `cpf_hash_pepper`
- `biometric_encryption_key`
- `admin_password`
- `admin_session_secret`
- `facial_api_secret`

Para ver a senha inicial do admin:

```bash
docker compose run --rm --entrypoint cat secrets-init /run/sirius-secrets/admin_password
```

Login admin padrão:

- Email: `admin@sirius.local`
- Senha: valor do arquivo `admin_password`

Não apague o volume de secrets separadamente do volume do banco. Se os secrets forem regenerados com um banco antigo, o backend não conseguirá autenticar no PostgreSQL e chaves criptográficas antigas deixarão de bater.

## Acesso

- Frontend: `http://IP_DA_VPS`
- API via Nginx: `http://IP_DA_VPS/api/v1/...`
- Health: `http://IP_DA_VPS/health`
- Ready: `http://IP_DA_VPS/ready`

Somente o frontend/Nginx publica porta. PostgreSQL, backend e facial API ficam na rede interna Docker.

## Operação

Ver containers:

```bash
docker compose ps
```

Ver logs:

```bash
docker compose logs -f
docker compose logs -f backend
docker compose logs -f facial
docker compose logs -f postgres
docker compose logs -f frontend
```

Parar sem apagar dados:

```bash
docker compose down
```

Atualizar imagens em produção:

```bash
docker compose pull
docker compose up -d
```

Reset destrutivo completo:

```bash
docker compose down -v
```

## Backup e restore do PostgreSQL

Crie uma pasta local para backups:

```bash
mkdir -p backups
```

Backup:

```bash
docker compose exec -T postgres sh -c 'pg_dump -U "$(cat /run/sirius-secrets/postgres_user)" -d "$(cat /run/sirius-secrets/postgres_db)"' > backups/sirius_os_$(date +%F_%H%M).sql
```

Restore em um banco limpo:

```bash
docker compose stop backend frontend
docker compose exec -T postgres sh -c 'psql -U "$(cat /run/sirius-secrets/postgres_user)" -d "$(cat /run/sirius-secrets/postgres_db)"' < backups/ARQUIVO.sql
docker compose up -d backend frontend
```

## Verificação de saúde

```bash
curl -fsS http://IP_DA_VPS/health
curl -fsS http://IP_DA_VPS/ready
docker compose exec postgres sh -c 'pg_isready -U "$(cat /run/sirius-secrets/postgres_user)" -d "$(cat /run/sirius-secrets/postgres_db)"'
docker compose exec facial curl -fsS http://127.0.0.1:8090/health
docker compose exec facial curl -i http://127.0.0.1:8090/ready
docker compose exec backend wget -qO- http://127.0.0.1:8080/api/v1/system/status
```

`/ready` da facial API pode responder `503` enquanto o DeepFace baixa/carrega modelos no primeiro boot. O cache fica em `sirius_os_deepface_models`.

## Email e HTTPS

O compose sobe sem credenciais SMTP reais. Para cadastro e recuperação de senha em produção, configure `SMTP_*` no próprio compose ou use arquivos `_FILE` quando preferir montar secrets.

Para HTTPS, use Caddy, Nginx Proxy Manager, Traefik ou Certbot/Nginx na VPS apontando para o serviço `frontend`. Quando HTTPS estiver ativo, defina:

```yaml
SESSION_SECURE_COOKIE: "true"
```

## Imagens versionadas

O GitHub Actions publica:

- `latest` em push no branch principal.
- `v*` quando uma Git tag versionada for criada, por exemplo `v0.1.0`.

Exemplos:

- `ghcr.io/leonardo-turque/sirius-os/sirius-os-backend:v0.1.0`
- `ghcr.io/leonardo-turque/sirius-os/sirius-os-frontend:v0.1.0`
- `ghcr.io/leonardo-turque/sirius-os/sirius-os-facial:v0.1.0`
