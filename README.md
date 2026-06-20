# Promp_Now

Tradutor e orquestrador de IA de alto nível: recebe ideias leigas de usuários
("vibe coding"), traduz essas conversas em especificações técnicas rígidas
de arquitetura/stack/infra, e gera a estrutura de arquivos de controle
(`STATE.md`, `ROADMAP.md`) que alimentam motores de execução autônomos de IA
(ex: gsd-core).

## Como rodar localmente

Pré-requisito: apenas **Docker** e **Docker Compose**. Não é necessário ter
Go ou Postgres instalados na máquina.

```bash
cp .env.example .env        # ajuste os segredos antes de seguir
docker compose up --build
```

Serviços expostos:

| Serviço     | URL                         | Descrição                          |
|-------------|------------------------------|-------------------------------------|
| `app`       | http://localhost:8080        | API em Go (live-reload via `air`)   |
| `swagger-ui`| http://localhost:8081        | Documentação interativa OpenAPI     |
| `postgres`  | localhost:5432               | Banco de dados                      |
| `redis`     | localhost:6379               | Cache / rate-limiting               |

O contrato da API está em [`docs/openapi.yaml`](docs/openapi.yaml) e é
servido estaticamente pelo container `swagger-ui` — não há geração de
código em build-time, mantendo o build rápido e barato em recursos.

> **Nota sobre dependências:** na primeira `docker compose up --build`, o
> Go vai resolver os módulos (`go mod tidy`) com acesso normal à internet
> da sua máquina. Se preferir builds reprodutíveis, rode `go mod tidy`
> localmente uma vez e commite o `go.sum` gerado.

## Arquitetura

Clean Architecture / Hexagonal — separação estrita entre regras de negócio
e detalhes de infraestrutura:

```
cmd/
  api/main.go              # entrypoint: carrega config, conecta DB/Redis, monta o router, graceful shutdown

internal/
  domain/                  # entidades puras (User, Project, Spec, Workstream) — sem tags de ORM, sem deps externas
  usecase/                 # regras de negócio puras + "ports" (interfaces) que os adapters implementam
  adapter/
    http/                  # router (chi), handlers, DTOs com validação
      middleware/           # Authenticate (JWT), RequireRole (RBAC), RateLimit (Redis), Sanitize (XSS)
    repository/
      postgres/             # GORM: modelos, conexão, repositórios (Project, Spec)
      redis/                # cache / contador de rate-limit
    ai/                     # adapter para LLM externo + guard de SSRF

config/                    # carga de variáveis de ambiente, fail-fast em segredo ausente
docs/openapi.yaml          # contrato Swagger/OpenAPI
```

A regra de dependência é sempre **de fora para dentro**: `domain` não
importa nada; `usecase` importa apenas `domain`; os `adapter`s implementam
as interfaces definidas em `usecase`. Isso permite trocar Postgres por
outro banco, ou o provedor de LLM, sem tocar nas regras de negócio.

### Funcionalidade central: geração de scaffold

`usecase.ScaffoldUsecase.GenerateControlFiles` deriva, a partir de uma
`Spec` aprovada e seus `Workstream`s, o conteúdo de `STATE.md` e
`ROADMAP.md` — os arquivos de controle que um motor de execução autônomo
(ex: gsd-core) consome para seguir o plano de implementação sem precisar
reprocessar o histórico completo da conversa (economia de tokens via
indexação inteligente).

## Modelo de segurança (Zero-Trust)

Nenhuma entrada do usuário é confiável por padrão. Pipeline de middlewares
em `internal/adapter/http/router.go`:

```
RequestID → Recoverer → Timeout → Sanitize → RateLimit → [rotas públicas]
                                                         → Authenticate → RequireRole → [rotas protegidas]
```

| Ameaça | Mitigação | Onde |
|---|---|---|
| SQLi | GORM com placeholders/prepared statements; `PrepareStmt: true` na conexão | `adapter/repository/postgres` |
| IDOR | IDs são UUIDv4; toda query de leitura filtra por `tenant_id` junto do `id` | `*_repository.go` (`FindByID`) |
| XSS | Escaping de query params; validação estrita de DTOs de entrada | `middleware/sanitize.go`, `dto/*.go` |
| SSRF | Allow-list de hosts + bloqueio de IPs privados/loopback/link-local antes de qualquer chamada externa | `adapter/ai/ssrf_guard.go` |
| AuthN/AuthZ | JWT (HMAC, algoritmo fixado) injeta claims no contexto; RBAC checa o papel antes do handler | `middleware/auth.go`, `middleware/rbac.go` |
| Slowloris / DoS básico | `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout` no `http.Server`; rate-limit por usuário/IP via Redis | `cmd/api/main.go`, `middleware/ratelimit.go` |
| Container rodando como root | Imagem final `distroless:nonroot` (Dockerfile multi-stage) | `Dockerfile` |
| Segredos versionados | `.env`, `*.env`, `.secrets/`, `*.pem`, `*.key` bloqueados no `.gitignore` | `.gitignore` |

## Stack

- **Go 1.22**, roteamento com `go-chi/chi/v5`
- **PostgreSQL** (GORM) para dados estruturados/transacionais
- **Redis** para cache de contexto e rate-limiting distribuído
- **JWT** (`golang-jwt/jwt/v5`) para autenticação; RBAC para autorização
- **go-playground/validator** para validação estrita de schemas de entrada

## Próximos passos sugeridos

1. Implementar o repositório real de `User` + fluxo de login/emissão de JWT (hoje o esqueleto assume um token já emitido).
2. Trocar `AutoMigrate` por migrations versionadas (ex: `golang-migrate`) antes de qualquer ambiente que não seja local.
3. Persistir os `Workstream`s de cada `Spec` (hoje o domínio já modela a entidade; falta o repositório).
4. Adicionar testes de integração para as queries com escopo de `tenant_id` (regressão crítica para IDOR).
