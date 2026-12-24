# Divisão do trabalho (P0)

Cada parte mexe só nos seus arquivos. Rotas já estão registradas em `internal/http/server.go`; cada área preenche sua função `xxxRoutes`.
Se precisar mudar algo de outra parte ou o contrato (`docs/api.md`), não mude: diga na resposta final.

| Parte | Arquivos |
|---|---|
| A · Backups e mascaramento | `internal/redact`, `internal/backup`, `internal/http/backups.go` (menos a fila), `queries/backups.sql` |
| B · Fila, inventário e MCP | `internal/queue`, `internal/inventory`, `internal/findings/register.go`, `internal/mcpserver`, `internal/http/queue.go`, `queries/queue.sql`, `queries/inventory.sql`, `queries/findings_write.sql`, `queries/mcp.sql` |
| C · Mapa, equipamentos, achados e visão geral | `internal/topology`, `internal/http/{devices,topology,findings,overview}.go`, `queries/{devices,topology,findings,overview}.sql` |
| D · Fixtures e deploy | `testdata/`, `Dockerfile`, `docker-compose.yml`, `.github/workflows/`, `README.md`, `docs/deploy.md` |
| E · Interface | `web/` |

Regras: `CLAUDE.md` vale inteiro. `internal/store/*.sql.go` é gerado (`make generate`), nunca editar à mão. Não editar
`migrations/00001_init.sql`; se faltar coluna, criar `0000N_...sql` (A usa 00002, B 00003, C 00004) com `-- +goose Up` e `Down`.
Testes de integração usam `testdb.New(t)`. Ferramentas ficam em `~/.local/bin`.
Rodar `make lint test` e `make test-int TEST_DB_PORT=<porta própria>`.
