# Deploy em VPS com Docker ou Podman Compose

Este guia sobe o Acrux OS completo em uma VPS usando `docker-compose.yml` e `.env`. O `.env` é o arquivo padrão de configuração para Docker, Podman e execução local.

## Pré-requisitos

- VPS Linux com acesso SSH.
- Docker Engine com Docker Compose plugin recente ou Podman com um provedor Compose compatível.
- Suporte a `depends_on.condition: service_completed_successfully`.
- Porta `80/tcp` liberada no firewall.

## Instalação inicial

Crie uma pasta e copie o compose e o modelo de ambiente:

```bash
mkdir acrux-os
cd acrux-os
nano docker-compose.yml
nano .env
```

Cole o conteúdo do `docker-compose.yml` e do `.env.example` publicado no repositório. Alternativa, se o repositório estiver público:

```bash
curl -fsSLO https://raw.githubusercontent.com/leonardo-turque/Acrux-OS/main/docker-compose.yml
curl -fsSLO https://raw.githubusercontent.com/leonardo-turque/Acrux-OS/main/.env.example
cp .env.example .env
nano .env
```

Antes de subir a stack, ajuste no `.env` pelo menos `APP_ENV=production`, `ADMIN_EMAIL`, `ADMIN_PASSWORD`, `ADMIN_SESSION_SECRET`, `FACIAL_API_SECRET`, `SESSION_SECURE_COOKIE`, `EMAIL_DEV_MODE` e as credenciais `SMTP_*` quando o envio de email real estiver habilitado.

Suba a stack:

```bash
docker compose up -d
```

O Docker baixará as imagens prontas do GHCR:

- `ghcr.io/leonardo-turque/acrux-os/acrux-os-backend:latest`
- `ghcr.io/leonardo-turque/acrux-os/acrux-os-frontend:latest`
- `ghcr.io/leonardo-turque/acrux-os/acrux-os-facial:latest`

Se os pacotes GHCR estiverem privados, faça login antes:

```bash
docker login ghcr.io
# ou
podman login ghcr.io
```

Para subir com Podman, execute `podman compose up -d`. Se a instalação expuser somente o binário legado, use `podman-compose up -d`. Nos comandos operacionais abaixo, substitua `docker compose` pelo comando Podman disponível.

## Secrets automáticos

O serviço `secrets-init` usa os valores definidos no `.env` quando eles estiverem preenchidos, gera secrets fortes quando ficarem vazios e salva tudo no volume nomeado `acrux_os_secrets`. Ele não imprime os valores nos logs e não sobrescreve arquivos existentes.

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
docker compose run --rm --entrypoint cat secrets-init /run/acrux-secrets/admin_password
```

Login admin padrão:

- Email: `admin@robocep.com.br`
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
docker compose exec -T postgres sh -c 'pg_dump -U "$(cat /run/acrux-secrets/postgres_user)" -d "$(cat /run/acrux-secrets/postgres_db)"' > backups/acrux_os_$(date +%F_%H%M).sql
```

Restore em um banco limpo:

```bash
docker compose stop backend frontend
docker compose exec -T postgres sh -c 'psql -U "$(cat /run/acrux-secrets/postgres_user)" -d "$(cat /run/acrux-secrets/postgres_db)"' < backups/ARQUIVO.sql
docker compose up -d backend frontend
```

## Verificação de saúde

```bash
curl -fsS http://IP_DA_VPS/health
curl -fsS http://IP_DA_VPS/ready
docker compose exec postgres sh -c 'pg_isready -U "$(cat /run/acrux-secrets/postgres_user)" -d "$(cat /run/acrux-secrets/postgres_db)"'
docker compose exec facial curl -fsS http://127.0.0.1:8090/health
docker compose exec facial curl -i http://127.0.0.1:8090/ready
docker compose exec backend wget -qO- http://127.0.0.1:8080/api/v1/system/status
```

`/ready` da facial API pode responder `503` enquanto o DeepFace baixa/carrega modelos no primeiro boot. O cache fica em `acrux_os_deepface_models`.

## Email e HTTPS

Para cadastro e recuperação de senha em produção, configure `SMTP_*` no `.env` e use `EMAIL_DEV_MODE=false`. Sem SMTP real, mantenha `EMAIL_DEV_MODE=true` somente em desenvolvimento.

Para HTTPS, use Caddy, Nginx Proxy Manager, Traefik ou Certbot/Nginx na VPS apontando para o serviço `frontend`. Quando HTTPS estiver ativo, defina:

```env
SESSION_SECURE_COOKIE=true
```

## Imagens versionadas

O GitHub Actions publica:

- `latest` em push no branch principal.
- `v*` quando uma Git tag versionada for criada, por exemplo `v0.1.0`.

Exemplos:

- `ghcr.io/leonardo-turque/acrux-os/acrux-os-backend:v0.1.0`
- `ghcr.io/leonardo-turque/acrux-os/acrux-os-frontend:v0.1.0`
- `ghcr.io/leonardo-turque/acrux-os/acrux-os-facial:v0.1.0`
