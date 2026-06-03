# Relatórios e exportação

Endpoints:

- `GET /api/v1/reports/dashboard`
- `GET /api/v1/reports/attendance`
- `GET /api/v1/reports/activity`
- `GET /api/v1/reports/hours`
- `GET /api/v1/reports/export.csv`

Filtros aceitos:

- `area_id`
- `from`
- `to`

## Escopo

- Administrador recebe visão global.
- Gestor recebe apenas dados da área que gerencia.
- Membro recebe apenas dados próprios.

O backend aplica esse escopo em todas as consultas e na exportação CSV. O frontend usa Recharts para gráficos e mostra estados vazios quando não há dados.

## Auditoria

Exportações são registradas em `exported_reports` com tipo, formato e filtros utilizados.
