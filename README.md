# Backend Hunting - API de Recrutamento

Backend em Go com Gin + GORM + PostgreSQL, estruturado com arquitetura limpa e hexagonal.

## Stack

- Go
- Gin
- GORM
- PostgreSQL
- Redis (cache das respostas `GET`, TTL configurável; padrão 3h)
- JWT (access + refresh)

## Arquitetura

- `cmd/api`: bootstrap e DI.
- `internal/domain`: entidades e portas por contexto (`users`, `auth`, `jobs`, `candidature`, `transaction`).
- `internal/usecases`: casos de uso.
- Por pasta: `entity.go` (agregados/entidades) e `ports.go` (interfaces de repositório ou serviços externos), exceto `transaction` apenas com coordenação transacional.
- `internal/infrastructure/http`: controllers/middlewares Gin.
- `internal/infrastructure/cache`: cache Redis para respostas `GET` e invalidação em mutações.
- `internal/infrastructure/persistence/gorm`: repositórios e Unit of Work transacional.
- `internal/infrastructure/email/console`: simulação de envio de e-mail no console.
- `internal/shared`: config, segurança, DB e helpers compartilhados.

## Funcionalidades implementadas

- Registro e login com e-mail/senha.
- JWT com access token e refresh token (cookie HttpOnly).
- Bloqueio de `/api/v1/auth/register` e `/api/v1/auth/login` quando já autenticado.
- Recuperação de senha com token e simulação de e-mail em log.
- Cadastro, atualização, exclusão lógica (soft delete) e busca de vagas.
- Cache com invalidação ao criar/atualizar/remover vaga, candidatar-se e mudar estágio da candidatura.
- Minhas vagas (recruiter).
- Candidatura em vaga e minhas candidaturas (candidate).
- Avanço e rejeição de candidatura por etapas.
- Atomicidade transacional em fluxos críticos (candidatura, avanço/rejeição, reset de senha).

## Documentação (Swagger / OpenAPI)

- **Como as funcionalidades funcionam (fluxos, camadas, cache, transações):** [docs/DOCUMENTACAO.md](docs/DOCUMENTACAO.md)
- **UI OpenAPI:** [http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html) (ajuste host/porta se necessário).
- **Regenerar** após alterar comentários `@Summary`, `@Router`, etc.: `make swagger` (ou o comando equivalente no `Makefile`).

## Executando localmente

1. Suba PostgreSQL, Redis e a API:
   - `docker compose up -d` (sobe `postgres`, `redis` e `api`).
2. Configure variáveis (modo local sem Docker):
   - `cp .env.example .env` e ajuste `DB_URL`, `REDIS_URL` (opcional; vazio desliga o cache) e `CACHE_TTL` (ex.: `3h`).
3. Ou apenas a API na máquina:
   - `go run ./cmd/api` (exige Postgres acessível; Redis só se `REDIS_URL` estiver definido).

## Endpoints principais

- `GET /health` (fora do versionamento)
- `POST /api/v1/auth/register`
- `POST /api/v1/auth/login`
- `POST /api/v1/auth/refresh`
- `POST /api/v1/auth/logout`
- `POST /api/v1/auth/password/forgot`
- `POST /api/v1/auth/password/reset`
- `GET /api/v1/jobs`
- `GET /api/v1/jobs/:id`
- `POST /api/v1/jobs`
- `PUT /api/v1/jobs/:id`
- `DELETE /api/v1/jobs/:id` (exclusão lógica)
- `GET /api/v1/me/jobs`
- `POST /api/v1/jobs/:id/applications`
- `GET /api/v1/me/applications`
- `POST /api/v1/applications/:id/stages/advance`
- `POST /api/v1/applications/:id/stages/reject`