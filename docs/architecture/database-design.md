# Banco de dados

O backend cria e atualiza o schema automaticamente em `database.EnsureSchema`. O projeto não depende de migrations SQL antigas para desenvolvimento local.

## Entidades principais

- `users`
- `user_credentials`
- `user_sessions`
- `admin_sessions`
- `registration_requests`
- `user_face_templates`
- `email_verification_codes`
- `password_reset_codes`
- `team_areas`
- `user_area_assignments`
- `user_manager_assignments`
- `calendar_events`
- `calendar_event_assignees`
- `area_required_schedules`
- `member_required_schedules`
- `work_sessions`
- `activity_reports`
- `work_session_adjustments`
- `access_blocks`
- `audit_logs`
- `exported_reports`

## Áreas

Áreas oficiais:

- `programacao` -> Programação
- `projetos` -> Projetos
- `engenharia` -> Engenharia
- `gestao` -> Gestão
- `social_media` -> Social Media
- `prototipagem_3d` -> Prototipagem 3D

O schema migra slugs legados locais (`gestores`, `social_midia`) para os slugs oficiais.

## Constraints operacionais

- Email e CPF hash são únicos para usuários ativos.
- Usuário participa de até 2 áreas.
- Usuário é gestor de no máximo 1 área.
- A gestão precisa apontar para uma área da qual o usuário participa.
- Só pode existir uma jornada aberta por usuário.

As regras de áreas/gestão são reforçadas por índices parciais e triggers PostgreSQL.

## Reset local

`go run dev.go --reset-db --yes-i-know-this-deletes-local-data` remove o container local `sirius_os_postgres` e o volume local `sirius_os_postgres_data`, recria PostgreSQL limpo e deixa o backend aplicar o schema de forma limpa. A flag é destrutiva e só aceita alvos locais do Sirius OS; URLs remotas, ambientes de produção/staging e SSL obrigatório são bloqueados.
