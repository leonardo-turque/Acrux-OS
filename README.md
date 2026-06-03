# Sirius OS

Sistema operacional interno da equipe de robótica Sirius, FTC #31737.

O Sirius OS cobre cadastro com aprovação administrativa, login por senha, login facial, permissões por perfil, áreas oficiais, calendário, ponto com reconhecimento facial, ajustes, relatórios e exportação CSV.

## Deploy em VPS com Docker

A stack completa de produção fica em `docker-compose.yml` e não exige `.env`.

```bash
mkdir sirius-os
cd sirius-os
curl -fsSLO https://raw.githubusercontent.com/leonardo-turque/Sirius-OS/main/docker-compose.yml
docker compose up -d
```

O compose baixa imagens prontas do GHCR, gera secrets aleatórios em volume Docker e sobe PostgreSQL automaticamente. O frontend fica público em `http://IP_DA_VPS`; PostgreSQL, backend e facial API permanecem internos.

Guias:

- [Deploy em VPS](docs/deploy-vps.md)
- [Arquitetura Docker](docs/docker.md)

## Rodar localmente

```bash
go run dev.go
```

Reset destrutivo do banco local de desenvolvimento:

```bash
go run dev.go --reset-db --yes-i-know-this-deletes-local-data
```

`--reset-db` só funciona com a confirmação explícita acima. O launcher bloqueia o reset se detectar host remoto, `DATABASE_URL` de provedor, `APP_ENV` de produção/staging, SSL obrigatório ou nomes que não sejam do PostgreSQL local do Sirius OS. O reset remove apenas o container `sirius_os_postgres` e o volume `sirius_os_postgres_data`.

O launcher prepara `.env`, encerra processos antigos nas portas `8080`, `5173` e `8090`, inicia PostgreSQL, sobe o `facial-service` com DeepFace em container Podman, espera `/health` e `/ready`, inicia backend e frontend, e encerra tudo no `Ctrl+C`.

## Acessos

- Frontend: `http://localhost:5173`
- Backend: `http://localhost:8080`
- Login: `http://localhost:5173/login`
- Login facial: `http://localhost:5173/login/face`

Credenciais administrativas de desenvolvimento ficam no `.env`:

```env
ADMIN_EMAIL=admin@sirius.local
ADMIN_PASSWORD=admin123
```

## Áreas oficiais

- Programação
- Projetos
- Engenharia
- Gestão
- Social Media
- Prototipagem 3D

Slugs internos nunca devem aparecer para o usuário final.

## Regras de permissão

- Administrador vê e gerencia tudo.
- Gestor gerencia somente a área em que recebeu gestão.
- Membro vê apenas os próprios dados, calendário, ponto e configurações.
- Um usuário participa de até 2 áreas.
- Um usuário é gestor de no máximo 1 área.
- A área gerenciada precisa ser uma área da qual o usuário participa.

Essas regras são validadas no backend e refletidas na navegação do frontend.

## Email

Desenvolvimento:

```env
EMAIL_DEV_MODE=true
```

Nesse modo os códigos são registrados no log do backend e SMTP não é exigido.

Produção:

```env
EMAIL_DEV_MODE=false
SMTP_HOST=
SMTP_PORT=587
SMTP_USERNAME=
SMTP_PASSWORD=
SMTP_FROM_EMAIL=
SMTP_FROM_NAME=Sirius OS
SMTP_USE_TLS=true
EMAIL_CODE_TTL_MINUTES=15
```

## Validação

Comandos principais:

```bash
cd backend
go mod tidy
go test ./...

cd ../frontend
npm install
npm run build
```

O reconhecimento facial deve ser testado em navegador real, não em webview/preview de editor.
