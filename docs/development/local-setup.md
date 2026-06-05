# Ambiente local

Pré-requisitos:

- Go 1.22+
- Node.js/npm
- Podman ou Docker

Comando único:

```bash
go run dev.go
```

O `.env` da raiz é a fonte padrão da configuração local. Se ele não existir, `go run dev.go` e os principais alvos do `Makefile` criam o arquivo a partir de `.env.example`. O backend carrega esse arquivo a partir de `backend/`, e o frontend Vite também usa o mesmo `.env` mesmo quando `npm run dev` é executado dentro de `frontend/`.

Quando Go, npm ou Podman não estão no PATH da sessão, o launcher tenta usar binários do host via `flatpak-spawn --host`. Em Distrobox, ele também tenta `distrobox-host-exec podman`.

## Reset destrutivo

```bash
go run dev.go --reset-db --yes-i-know-this-deletes-local-data
```

Essa combinação apaga e recria o PostgreSQL local de desenvolvimento gerenciado pelo launcher. O comando normal `go run dev.go` nunca apaga dados.

Antes de apagar, o launcher imprime host, porta, database, usuário, container e volume. O reset é bloqueado quando o alvo não é local, quando `DATABASE_URL` aponta para provedor remoto, quando `APP_ENV` indica produção/staging, quando `sslmode` exige TLS remoto ou quando os nomes não correspondem a `acrux_os_postgres` e `acrux_os_postgres_data`.

O reset remove somente o container `acrux_os_postgres` e o volume `acrux_os_postgres_data`. Depois disso, o próprio launcher recria o PostgreSQL, aguarda prontidão real com `pg_isready`/`psql`, sobe backend, facial-service e frontend.

Para limpar banco, uploads, secrets e cache facial do ambiente local do projeto:

```bash
scripts/reset-acrux.sh --yes-i-know-this-deletes-acrux-data
```

## Serviços iniciados

- PostgreSQL em `localhost:5432`
- facial-service em `127.0.0.1:8090`
- backend em `localhost:8080`
- frontend em `localhost:5173`

O `dev.go` encerra ouvintes antigos nas portas `8080`, `5173` e `8090`, remove o container facial antigo sem falhar, cria volumes Podman com tolerância a existência prévia e espera o facial-service ficar pronto antes de iniciar o backend.

Durante migrações locais, se um container legado do projeto estiver ocupando `5432`, o launcher valida esse container, para sua execução sem removê-lo e preserva o respectivo volume. Em seguida cria o banco local novo no volume `acrux_os_postgres_data`.

## Email

Use `EMAIL_DEV_MODE=true` para desenvolvimento. Códigos de confirmação e recuperação aparecem nos logs do backend.

Para produção, configure SMTP e use `EMAIL_DEV_MODE=false`; nesse modo códigos não são registrados no log.

## Câmera e DeepFace

Teste câmera em navegador real. O primeiro carregamento pode demorar porque DeepFace baixa modelos. Os pesos ficam no volume `acrux_os_deepface_weights`.
