# LGPD Sensitive Data

Sirius OS handles CPF, birth date, phone, email and biometric embeddings. CPF is normalized and stored as a hash plus masked suffix for display. Phone is normalized to Brazilian E.164-like format.

Raw face images are not displayed in admin and are not persisted by the backend flow. The stored biometric artifact is the model embedding in `user_face_templates` or temporarily in `registration_requests` until approval/rejection.

Email and password reset codes are stored hashed and expire according to `EMAIL_CODE_TTL_MINUTES`.

## Dados operacionais sensíveis

Relatórios de jornada, ajustes, bloqueios e auditoria devem ser tratados como dados pessoais. O sistema não registra senha, códigos de email em produção, embedding completo em logs nem imagem facial crua.
