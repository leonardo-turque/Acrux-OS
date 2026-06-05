# Comandos

Todos os comandos usam o `.env` da raiz como configuração padrão. Se o arquivo ainda não existir:

```bash
cp .env.example .env
```

Backend:

```bash
cd backend
go mod tidy
go test ./...
go build ./...
go vet ./...
go run ./cmd/api
```

Frontend:

```bash
cd frontend
npm install
npm run build
npm test
npm run dev
```

Ambiente completo:

```bash
go run dev.go
```

Stack Docker completa:

```bash
docker compose up -d
docker compose logs -f
docker compose down
```

Stack Podman completa:

```bash
podman compose up -d
podman compose logs -f
podman compose down
```

Use `podman-compose` no lugar de `podman compose` quando a instalação disponibilizar somente o binário legado.

Em Podman rootless, a stack de VPS com `80:80` exige `net.ipv4.ip_unprivileged_port_start=80` ou um override para uma porta pública `>= 1024`.

Build local das imagens Docker:

```bash
docker compose -f docker-compose.yml -f docker-compose.build.yml up -d --build
docker compose logs -f
docker compose down
```

Reset local destrutivo:

```bash
go run dev.go --reset-db --yes-i-know-this-deletes-local-data
scripts/reset-acrux.sh --yes-i-know-this-deletes-acrux-data
```

Exportação CSV:

```bash
GET /api/v1/reports/export.csv
```

O endpoint exige sessão e aplica o mesmo escopo de permissão dos relatórios.

Healthchecks internos:

```bash
curl http://localhost:8080/api/internal/health
curl http://localhost:8080/api/internal/health/backend
curl http://localhost:8080/api/internal/health/database
curl http://localhost:8080/api/internal/health/facial
```

Não existe script `npm run lint` dedicado. O build frontend roda `tsc -b` antes do bundle.

Dados de identidade para desenvolvimento podem partir de `backend/seeds/member_identity_records.example.csv`. Seeds devem conter somente dados fictícios e nunca senhas reais.
