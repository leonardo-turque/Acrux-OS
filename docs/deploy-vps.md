# Deploy automatico GitLab -> GitHub -> VPS

Este guia descreve a esteira de producao do Acrux OS:

```text
Git local/VS Code -> GitLab local -> Push Mirror GitHub -> GitHub Actions -> VPS /opt/acrux-os -> Docker/Podman Compose
```

O GitLab local e o repositorio principal. O GitHub e o espelho usado para publicar imagens e disparar o deploy da branch `main`.

## Regras de seguranca

Nunca coloque tokens, senhas, chaves privadas ou o `.env` real em arquivos versionados. Use variaveis de ambiente locais, GitLab secrets e GitHub Actions Secrets.

O deploy nunca deve executar:

- `docker compose down -v`
- `docker volume rm`
- `docker system prune --volumes`
- `podman volume rm`
- `podman system prune --volumes`
- `rm -rf` em uploads, dados ou `/var/lib/acrux-os`
- `DROP DATABASE`, `DROP TABLE`, `TRUNCATE` ou reset automatico de banco
- `scripts/reset-acrux-db.sh` ou `scripts/reset-acrux.sh` em producao

## GitLab Push Mirror para GitHub

Configure o mirror no GitLab local em `Settings -> Repository -> Mirroring repositories`.

Opcao recomendada:

1. Gere uma chave SSH exclusiva para o mirror.
2. Cadastre a chave publica como deploy key com escrita no repositorio GitHub espelhado.
3. Configure o Push Mirror no GitLab usando a URL SSH do GitHub.
4. Marque o mirror para atualizar a branch `main`.
5. Faca um commit simples no GitLab e confirme que ele chegou ao GitHub.

Opcao alternativa: usar token GitHub no mirror do GitLab. Nesse caso, informe o token apenas no formulario/secret do GitLab. Nao salve token em arquivo do repositorio.

## GitHub Actions Secrets

Configure em `Settings -> Secrets and variables -> Actions`:

```text
VPS_HOST=144.91.116.147
VPS_USER=root
VPS_PORT=22
APP_DIR=/opt/acrux-os
VPS_SSH_KEY=<chave privada SSH exclusiva do deploy>
```

O workflow [`.github/workflows/deploy-vps.yml`](../.github/workflows/deploy-vps.yml) roda somente em push para `main`, conecta via SSH, cria backup do `.env` antes de qualquer reset, sincroniza `/opt/acrux-os` com `origin/main` e executa `scripts/deploy-vps.sh` sem repetir o reset.

## Chave SSH de deploy

Gere uma chave exclusiva fora do repositorio:

```bash
ssh-keygen -t ed25519 -C "github-actions-acrux-deploy" -f acrux_deploy_key
```

Na VPS, adicione a chave publica em `/root/.ssh/authorized_keys`. No GitHub, salve a chave privada como `VPS_SSH_KEY`.

Teste:

```bash
ssh -i acrux_deploy_key root@144.91.116.147
```

Depois do teste, remova a chave privada local se ela nao precisar ficar na maquina. O `.gitignore` bloqueia `*_deploy_key` e `*_deploy_key.pub`.

## Preparacao inicial da VPS

Na VPS:

```bash
mkdir -p /opt/acrux-os
git clone <URL_GITHUB_ACRUX_OS> /opt/acrux-os
cd /opt/acrux-os
cp .env.example .env
chmod 600 .env
nano .env
```

Se `/opt/acrux-os` ja existir, nao apague o diretorio. Verifique se ele e um repo Git valido:

```bash
cd /opt/acrux-os
git status
```

Antes de qualquer alteracao manual no `.env` real:

```bash
cp .env ".env.backup.$(date +%Y%m%d-%H%M%S)"
```

Nunca sobrescreva o `.env` real com `.env.example` durante deploy.

## Deploy seguro

O script [`scripts/deploy-vps.sh`](../scripts/deploy-vps.sh):

- entra em `APP_DIR`, por padrao `/opt/acrux-os`;
- faz backup do `.env` real;
- restaura o `.env` real se algum reset alterar o arquivo;
- executa `git fetch origin main`;
- reseta arquivos versionados para `origin/main`;
- preserva `.env`, volumes e paths persistentes;
- detecta Docker Compose, Podman Compose, `docker-compose` ou `podman-compose`;
- valida `compose config --quiet`;
- sobe com `compose up -d --build --remove-orphans`;
- roda healthcheck do backend dentro do container e do frontend pela porta HTTP local;
- mostra `compose ps` e logs uteis em caso de falha.

Por padrao o deploy usa `docker-compose.build.yml` quando ele existe, para construir a aplicacao a partir do codigo recebido na VPS. Para usar apenas imagens publicadas, execute com:

```bash
DEPLOY_USE_BUILD_OVERLAY=false APP_DIR=/opt/acrux-os bash scripts/deploy-vps.sh
```

## Persistencia

O `docker-compose.yml` usa volumes nomeados:

```text
acrux_os_postgres_data      -> dados do PostgreSQL
acrux_os_uploads            -> uploads da aplicacao
acrux_os_deepface_models    -> modelos/cache DeepFace
acrux_os_secrets            -> arquivos de secrets internos da stack
```

O backend recebe uploads em `/var/lib/acrux-os/uploads` dentro do container, montado no volume `acrux_os_uploads`. O `git reset --hard origin/main` troca somente arquivos versionados do repo e nao remove esses volumes.

## Migracoes

Deploys em producao devem aplicar apenas migracoes seguras e idempotentes:

```sql
CREATE TABLE IF NOT EXISTS ...
ALTER TABLE ... ADD COLUMN IF NOT EXISTS ...
CREATE INDEX IF NOT EXISTS ...
```

Nao use `DROP`, `TRUNCATE`, recriacao de banco ou scripts de reset em producao. Os scripts destrutivos do repo bloqueiam `APP_ENV=production`.

## Healthcheck

Na VPS:

```bash
cd /opt/acrux-os
docker compose ps
docker compose exec -T backend wget -qO- http://127.0.0.1:8080/ready
curl -fsS http://127.0.0.1:${FRONTEND_HTTP_PORT:-80}/health
```

No ambiente atual, o proxy publico deve apontar `painel.robocep.com.br` para a porta local configurada em `FRONTEND_HTTP_PORT`, mantendo o app bindado somente em `127.0.0.1`.
Na VPS, confirme a porta efetiva com `docker ps --filter name=acrux_os_frontend`.

Com Podman, substitua por `podman compose` ou `podman-compose`, conforme instalado.

## Logs

```bash
cd /opt/acrux-os
docker compose logs -f backend
docker compose logs -f frontend
docker compose logs -f facial
docker compose logs -f postgres
```

## Rollback

Rollback troca codigo, nao apaga dados:

```bash
cd /opt/acrux-os
git log --oneline -10
APP_DIR=/opt/acrux-os bash scripts/rollback-vps.sh <commit_anterior>
```

Alternativa manual:

```bash
cd /opt/acrux-os
cp .env ".env.backup.rollback.$(date +%Y%m%d-%H%M%S)"
git fetch --all --tags
git checkout <commit_anterior>
docker compose -f docker-compose.yml -f docker-compose.build.yml up -d --build --remove-orphans
```

Se o rollback envolver schema de banco, confirme antes se o codigo anterior e compativel com as migracoes ja aplicadas. Nao resete banco para fazer rollback de codigo.

## Rotacao de chaves e tokens

Rotacione depois da configuracao inicial:

- token usado para configurar mirror GitLab -> GitHub, se houver;
- chave SSH do Push Mirror, se ela foi gerada em maquina temporaria;
- chave `VPS_SSH_KEY`, se a chave privada foi exposta fora do GitHub Secrets;
- senhas do `.env` real se foram digitadas em terminal ou compartilhadas fora do cofre.

Remova chaves antigas de `/root/.ssh/authorized_keys`, GitHub deploy keys, GitHub Secrets e GitLab mirror settings.
