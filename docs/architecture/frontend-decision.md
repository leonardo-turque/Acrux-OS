# Frontend Decision

The frontend remains React, TypeScript, Vite and Tailwind CSS. It now also uses React Hook Form, Zod, TanStack Query, Recharts and lucide-react.

The UI is organized around:

- `frontend/src/app/App.tsx`
- `frontend/src/app/providers.tsx`
- `frontend/src/app/router.tsx`
- `frontend/src/lib/auth.tsx`
- `frontend/src/lib/permissions.ts`
- `frontend/src/components/ui`
- `frontend/src/layouts`

Required pages are implemented:

- `/login`
- `/register`
- `/verify-email`
- `/forgot-password`
- `/reset-password`
- `/dashboard`
- `/admin`
- `/admin/registrations`
- `/admin/registrations/:id`
- `/admin/users`
- `/login/face`
- `/settings`
- `/manager`
- `/manager/members`
- `/attendance`
- `/calendar`
- `/reports`

Protected navigation now depends on backend session truth:

- `ProtectedRoute` allows only authenticated user sessions;
- `ManagerProtectedRoute` allows only users with manager permission from `/api/v1/auth/me`;
- `AdminProtectedRoute` allows only `/api/v1/admin/me`.

The visual direction is light-only, minimal, responsive and professional. Cópias, status, roles e áreas ficam centralizados em `frontend/src/lib/status.ts`, `frontend/src/lib/areas.ts` e `frontend/src/lib/copy.ts`.

O reconhecimento facial usa `frontend/src/components/facial/FacialVerificationModal.tsx`. O frontend nunca chama o facial-service diretamente; sempre envia base64 para o backend.
