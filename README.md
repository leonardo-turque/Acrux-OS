# Acrux OS

Sistema operacional interno da equipe de robótica Acrux, FTC #23311.

O Acrux OS cobre cadastro com aprovação administrativa, login por senha, login facial, permissões por perfil, áreas oficiais, calendário, ponto com reconhecimento facial, ajustes, relatórios e exportação CSV.

## Identidade visual

A marca oficial fica em `frontend/public/acrux.png` e é usada como favicon e pelo componente compartilhado de marca. Esse componente aparece na autenticação e nas barras laterais desktop/mobile de membros, gestores e administradores.

## Deploy em VPS com Docker ou Podman

A stack completa fica em `docker-compose.yml` e usa `.env` como arquivo padrão de configuração. O Compose lê esse arquivo automaticamente para preencher portas, timeouts, SMTP, secrets iniciais e demais parâmetros.

```bash
mkdir acrux-os
cd acrux-os
curl -fsSLO https://raw.githubusercontent.com/leonardo-turque/Acrux-OS/main/docker-compose.yml
curl -fsSLO https://raw.githubusercontent.com/leonardo-turque/Acrux-OS/main/.env.example
cp .env.example .env
nano .env
docker compose up -d
```

O compose baixa imagens prontas do GHCR, cria secrets persistentes a partir dos valores obrigatórios do `.env` e sobe PostgreSQL automaticamente. Se uma variável crítica estiver ausente, a stack falha antes de iniciar em vez de gerar credenciais silenciosamente. O frontend fica público em `http://IP_DA_VPS`; PostgreSQL, backend e facial API permanecem internos.

Guias:

- [Deploy em VPS](docs/deploy-vps.md)
- [Arquitetura Docker](docs/docker.md)

Com Podman, use o mesmo arquivo:

```bash
podman compose up -d
```

Se a instalação expuser somente o binário legado, use `podman-compose up -d`.

Em Podman rootless, publicar `80:80` exige liberar portas privilegiadas para o usuário ou trocar a porta pública por uma porta `>= 1024`. Exemplo persistente no host:

```bash
echo 'net.ipv4.ip_unprivileged_port_start=80' | sudo tee /etc/sysctl.d/99-rootless-ports.conf
sudo sysctl --system
podman compose up -d
```

## Rodar localmente

```bash
go run dev.go
```

Reset destrutivo do banco local de desenvolvimento:

```bash
go run dev.go --reset-db --yes-i-know-this-deletes-local-data
```

`--reset-db` só funciona com a confirmação explícita acima. O launcher bloqueia o reset se detectar host remoto, `DATABASE_URL` de provedor, `APP_ENV` de produção/staging, SSL obrigatório ou nomes que não sejam do PostgreSQL local do Acrux OS. O reset remove apenas o container `acrux_os_postgres` e o volume `acrux_os_postgres_data`.

Reset completo dos dados locais do projeto, incluindo cache facial, uploads e secrets gerados:

```bash
scripts/reset-acrux.sh --yes-i-know-this-deletes-acrux-data
```

Reset completo do banco da stack Compose, secrets persistidos e uploads ligados a dados antigos:

```bash
./scripts/reset-acrux-db.sh
./scripts/reset-acrux-db.sh --force
```

Esse script remove somente volumes reconhecidos do Acrux OS, não executa `volume prune` e mostra os volumes antes de apagar. Na próxima subida, `docker compose up -d --build` ou `podman compose up -d --build` recria secrets a partir do `.env`, recria o banco e deixa o backend aplicar o schema automático.

O launcher prepara `.env`, encerra processos antigos nas portas `8080`, `5173` e `8090`, inicia PostgreSQL, sobe o `facial-service` com DeepFace em container Podman ou Docker, espera `/health` e `/ready`, inicia backend e frontend, e encerra tudo no `Ctrl+C`.

Todos os meios locais de execução usam o `.env` da raiz como fonte padrão: o backend carrega esse arquivo mesmo quando roda a partir de `backend/`, o Vite usa o mesmo arquivo mesmo quando roda a partir de `frontend/`, e os alvos do `Makefile` criam `.env` a partir de `.env.example` quando ele ainda não existir.

Se encontrar um container local legado do projeto ocupando `5432`, o launcher para esse container sem removê-lo, preserva o volume legado e cria o PostgreSQL novo em `acrux_os_postgres_data`.

## Acessos

- Frontend: `http://localhost:5173`
- Backend: `http://localhost:8080`
- Login: `http://localhost:5173/login`
- Login facial: `http://localhost:5173/login/face`

Credenciais administrativas iniciais ficam no `.env`:

```env
ADMIN_EMAIL=no-reply@robocep.com.br
ADMIN_PASSWORD=change_me_strong_admin_password
```

No primeiro início, essas credenciais criam o perfil administrativo persistente. Use uma senha forte real no `.env`; em produção o backend recusa senha administrativa padrão. Alterações posteriores feitas em **Meu perfil** passam a ser a fonte de verdade. Ao acessar o painel sem uma facial administrativa cadastrada, o sistema exibe **Configuração facial pendente**. O admin pode cadastrar imediatamente ou adiar somente naquele acesso; o aviso volta enquanto a facial continuar ausente.

## APIs internas e healthchecks

As rotas administrativas novas usam `/api/internal` e resposta padronizada com `success`, `data`, `message` ou `error`.

- `GET /api/internal/me`
- `PATCH /api/internal/me/email`
- `PATCH /api/internal/me/password`
- `POST /api/internal/me/facial`
- `DELETE /api/internal/me/facial`
- `GET /api/internal/me/facial-status`
- `GET /api/internal/admin/users`
- `PATCH /api/internal/admin/users/{id}/email`
- `PATCH /api/internal/admin/users/{id}/password`
- `GET /api/internal/health`
- `GET /api/internal/health/backend`
- `GET /api/internal/health/database`
- `GET /api/internal/health/facial`

O backend registra requisições com timestamp, nível, serviço, request ID, método, rota, status e duração. Senhas, tokens, códigos, imagem facial e embedding completo não são registrados. O serviço facial também informa claramente início, sucesso ou falha do warmup.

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

Cadastros, recuperação de senha e emails internos usam SMTP real configurado no `.env`. Códigos de verificação são enviados por e-mail, não são retornados pela API e não são exibidos na interface.

Configuração obrigatória:

```env
EMAIL_DEV_MODE=false
SMTP_HOST=mail.robocep.com.br
SMTP_PORT=587
SMTP_USERNAME=no-reply@robocep.com.br
SMTP_PASSWORD=change_me
SMTP_FROM=no-reply@robocep.com.br
SMTP_FROM_NAME=Acrux OS
SMTP_TLS_SERVER_NAME=robocep.com.br
SMTP_USE_STARTTLS=true
SMTP_USE_TLS=false
EMAIL_CODE_TTL_MINUTES=15
```

Em produção, `EMAIL_DEV_MODE=true` bloqueia a inicialização. Se o SMTP estiver ausente ou falhar no envio, a API retorna erro claro e não cria uma experiência de código manual.

Cadastros, login e emails internos usam o domínio institucional fixo `@robocep.com.br`. O e-mail do responsável é a única exceção e aceita domínios externos válidos.

## Validação

Comandos principais:

```bash
cd backend
go mod tidy
go test ./...
go build ./...
go vet ./...

cd ../frontend
npm install
npm run build
npm test

cd ../facial-service
python -m pytest -q

cd ..
docker compose config
podman compose config
```

Não há script `npm run lint` separado; `npm run build` executa `tsc -b` e valida os tipos.

Testes automatizados usam mocks e dados efêmeros. Para identidade de desenvolvimento, existe o modelo `backend/seeds/member_identity_records.example.csv`; não inclua senhas reais em seeds.

O reconhecimento facial deve ser testado em navegador real, não em webview/preview de editor.
