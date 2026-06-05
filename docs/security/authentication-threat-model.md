# Authentication Threat Model

## Controls

- Passwords use Argon2id hashes.
- Email verification and password recovery use six-digit codes stored only as hashes.
- Pending/rejected registrations cannot log in.
- Admin approval is required before a user account is created.
- Facial login uses threshold and margin checks to reduce false positive and ambiguous 1:N matches.
- Rate limiting is applied to registration, login and facial login handlers.

## Risks

Automatic facial identification can fail under poor lighting, similar faces, presentation attacks or low-quality camera input. The system rejects multiple faces and ambiguous nearest-neighbor results, but production should add liveness checks, audit review and future vector index monitoring.

Email verification and password recovery codes must be delivered through configured SMTP. Production refuses `EMAIL_DEV_MODE=true`, and operators should not rely on log-visible codes for user flows.

## Operational access controls

Sessões de usuário são recusadas quando há bloqueio ativo, `disabled_at` ou `deleted_at`. Login facial 1:N também exclui usuários bloqueados, pendentes ou removidos da base de candidatos.

Alteração de email, alteração de senha e ponto facial exigem validação facial contra o template do próprio usuário autenticado.

Os endpoints operacionais não ficam públicos por conveniência de frontend. Nesta estabilização:

- `/api/v1/areas` passou a exigir autenticação;
- áreas retornadas para usuários comuns são limitadas às suas atribuições;
- rotas de gestor no frontend só aparecem quando a permissão vem do backend.
