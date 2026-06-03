# Calendário, presença e ponto facial

O Sirius OS cria e atualiza o schema automaticamente na inicialização do backend. Não há pasta `backend/migrations` nem comando manual de migração.

## Áreas e gestores

Áreas oficiais: `programacao`, `projetos`, `engenharia`, `gestao`, `social_media`, `prototipagem_3d`.

Ao aprovar um cadastro, o admin escolhe 1 ou 2 áreas. Opcionalmente escolhe uma única área gerenciada entre essas áreas. A permissão final vem de `user_manager_assignments`, com compatibilidade de leitura para `user_area_assignments.is_manager`.

## Calendário

Eventos ficam em `calendar_events` e participantes diretos em `calendar_event_assignees`.

Admin cria eventos para qualquer área. Gestores criam eventos apenas nas áreas onde são gestores. Membros visualizam eventos das próprias áreas e eventos atribuídos diretamente.

## Dias obrigatórios

Dias obrigatórios de área ficam em `area_required_schedules`. Dias obrigatórios individuais ficam em `member_required_schedules`. `weekday` usa 0 a 6.

## Ponto facial

`/api/v1/attendance/start` e `/api/v1/attendance/finish` exigem imagem facial do usuário autenticado. O backend compara a imagem com o template ativo do próprio usuário antes de abrir ou encerrar a jornada.

Ao finalizar, `report_text` é obrigatório e é salvo em `activity_reports`.

## Ajuste manual

Ajustes são salvos em `work_session_adjustments` com status `pending`, `approved` ou `rejected`. Gestor aprova ajustes de membros das áreas que gerencia e pode aprovar o próprio ajuste. Admin aprova qualquer ajuste.

## Bloqueio

Bloqueios ficam em `access_blocks`. Usuário bloqueado não autentica, não usa login facial e não bate ponto. Exclusão de membro é soft delete via `users.deleted_at` e `users.disabled_at`.
