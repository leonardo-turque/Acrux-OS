# Comandos

Backend:

```bash
cd backend
go mod tidy
go test ./...
go run ./cmd/api
```

Frontend:

```bash
cd frontend
npm install
npm run build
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

Build local das imagens Docker:

```bash
docker compose -f docker-compose.yml -f docker-compose.build.yml up -d --build
docker compose logs -f
docker compose down
```

Reset local destrutivo:

```bash
go run dev.go --reset-db
```

Exportação CSV:

```bash
GET /api/v1/reports/export.csv
```

O endpoint exige sessão e aplica o mesmo escopo de permissão dos relatórios.
