# Tiiv Network

Aplicação web self-hosted para a equipe de NOC de um provedor de internet (100 a 300 equipamentos). Você envia as configurações em `.txt` e desenha o mapa da rede (ligações e caminhos). O app limpa os arquivos, mascara segredos, organiza a fila de leitura e expõe tudo via MCP para o **Claude Code**, que interpreta qualquer fabricante e registra inventário e achados sempre apontando as linhas.

- O app **nunca acessa nem altera equipamentos** (sem SSH, API, SNMP ou Telnet).
- **Nenhum segredo sai pelo MCP**: senhas, PSKs, communities e hashes são mascarados antes.
- Acesso somente pela **rede interna ou VPN**. Opcionalmente, só o `/mcp` pode aceitar os [conectores do claude.ai](docs/deploy.md#10-usar-pelo-claudeai-opcional).

## Desenvolvimento

Pré-requisitos: Go (`go.mod`), Node.js 26, Docker e `make` (opcional: `sqlc` e `golangci-lint`).

```bash
make dev
```

Esse comando sobe o PostgreSQL 17 em container (`tiiv-dev-db`), gera `.env.dev` com chaves aleatórias (ignorado pelo git), instala as dependências do frontend e inicia backend + Vite.

Outros comandos úteis:

```bash
make test       # testes unitários (Go + web)
make test-int   # testes de integração com Postgres 17 real
make lint       # go vet, golangci-lint e eslint
make generate   # gera internal/store via sqlc
make build      # build do frontend e binário Go em bin/tiiv-network
```

## Instalação em produção

A implantação é feita com Docker Compose em uma VM interna, com imagem única publicada no GHCR (`ghcr.io/brunoavila55/tiiv_network`).

1. Copie `.env.example` para `.env` e preencha `POSTGRES_PASSWORD`, `DATABASE_URL`, `APP_BASE_URL`, `APP_DOMAIN` e as chaves aleatórias (`ENCRYPTION_KEY`, `REDACTION_HMAC_KEY`, `SESSION_SECRET`).
2. Suba o app e o banco:

```bash
docker compose up -d
```

Por padrão, o app escuta apenas em `127.0.0.1:8080` e o banco não é exposto. Para HTTPS automático com Traefik e desafio DNS, use também o overlay `docker-compose.traefik.yml`.

O passo a passo completo está em [docs/deploy.md](docs/deploy.md).
