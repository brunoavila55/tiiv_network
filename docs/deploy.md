# Deploy em produção

Guia direto para subir o Tiiv Network em uma VM interna (Proxmox) com Docker Compose, HTTPS por desafio DNS (Traefik) e conexão do Claude Code.

> **Importante:** o app e o banco devem ficar acessíveis apenas pela rede interna ou VPN. Nunca exponha à internet. A única exceção possível é o `/mcp`, descrita na seção 10.

## 1. Requisitos da VM (Proxmox)

- Sistema: Ubuntu Server 24.04 LTS (ou Debian 12/13)
- Recursos mínimos: **2 vCPU**, **4 GB de RAM**, **40 GB de disco** (recomendado 80 GB quando o syslog for ativado)
- Rede: IP interno fixo, com saída HTTPS para `ghcr.io` (baixar imagem) e para a API do provedor de DNS (desafio ACME)
- Softwares: Docker Engine, plugin `docker compose`, `make`, `openssl` e `curl`

## 2. DNS e certificado (desafio DNS)

1. Crie um registro `A` interno (ou público apontando para o **IP privado** da VM, ex.: `192.0.2.10`) para `rede.exemplo.com.br`.
2. Gere um token de API no seu provedor de DNS com permissão mínima para editar registros `TXT` da zona.
3. Usando o desafio DNS do Traefik (`docker-compose.traefik.yml`), o certificado Let's Encrypt é válido sem precisar abrir a porta 80/443 para a internet e sem instalar CA própria nas máquinas do NOC.

## 3. Criar o `.env`

Clone o repositório (ou copie `docker-compose.yml`, `docker-compose.traefik.yml`, `Makefile` e `.env.example`) para um diretório como `/opt/tiiv-network`.

```bash
cp .env.example .env
chmod 600 .env
```

Gere as chaves e a senha do banco:

```bash
openssl rand -hex 24      # POSTGRES_PASSWORD (use o mesmo valor em DATABASE_URL)
openssl rand -base64 32   # ENCRYPTION_KEY
openssl rand -base64 48   # REDACTION_HMAC_KEY
openssl rand -base64 48   # SESSION_SECRET
```

Preencha no `.env`:

- `POSTGRES_PASSWORD` e `DATABASE_URL=postgres://tiiv:<MESMA_SENHA>@db:5432/tiiv?sslmode=disable`
- `APP_DOMAIN=rede.exemplo.com.br`
- `APP_BASE_URL=https://rede.exemplo.com.br`
- `ENCRYPTION_KEY`, `REDACTION_HMAC_KEY`, `SESSION_SECRET`

Se for usar o overlay `docker-compose.traefik.yml`, adicione também:

- `TRAEFIK_DNS_PROVIDER` (ex.: `cloudflare`, `route53`, `digitalocean`)
- `ACME_EMAIL`
- As variáveis do token exigidas pelo provedor (ex.: `CF_DNS_API_TOKEN`)

> **Guarde uma cópia segura do `.env` (principalmente `ENCRYPTION_KEY`) fora da VM.** Sem a `ENCRYPTION_KEY`, os arquivos originais criptografados no banco não podem ser recuperados.

## 4. Primeira subida

Sem Traefik (apenas `127.0.0.1:8080` ou proxy reverso já existente):

```bash
docker compose up -d
```

Com Traefik e certificado por desafio DNS:

```bash
docker compose -f docker-compose.yml -f docker-compose.traefik.yml up -d
```

As migrações do banco são aplicadas automaticamente quando o app inicia. Confira a saúde:

```bash
docker compose ps
curl -sS http://127.0.0.1:8080/healthz
curl -sS http://127.0.0.1:8080/api/setup
```

O retorno esperado é `ok` e `{"needed":true}`.

## 5. Primeiro usuário

Acesse `https://rede.exemplo.com.br` (ou `http://127.0.0.1:8080` via túnel SSH) e conclua o cadastro inicial. Enquanto não houver usuário, `/api/setup` aceita criar o primeiro login; depois disso, o cadastro público fica fechado.

## 6. Deploy de versão (`make deploy`)

As imagens são publicadas no GHCR quando uma tag `v*` é enviada ao repositório. Na VM, basta puxar a versão desejada e reiniciar:

```bash
make deploy VERSION=vX.Y.Z
```

Se usar o overlay do Traefik:

```bash
VERSION=vX.Y.Z docker compose -f docker-compose.yml -f docker-compose.traefik.yml pull app
VERSION=vX.Y.Z docker compose -f docker-compose.yml -f docker-compose.traefik.yml up -d
```

## 7. Backup e restauração

O backup precisa incluir **duas coisas**: o dump do PostgreSQL e o arquivo `.env` (especialmente `ENCRYPTION_KEY` e `REDACTION_HMAC_KEY`).

### Backup do banco

```bash
docker compose exec -T db pg_dump -U tiiv -d tiiv -Fc > tiiv-$(date +%Y%m%d).dump
```

Copie o `.dump` e uma cópia criptografada do `.env` para armazenamento externo (fora da VM).

### Restauração

1. Restaure o `.env` original (com a mesma `ENCRYPTION_KEY`).
2. Suba apenas o banco:

```bash
docker compose up -d db
```

3. Restaure o dump e suba o app:

```bash
docker compose exec -T db pg_restore -U tiiv -d tiiv --clean --if-exists < tiiv-AAAAMMDD.dump
docker compose up -d app
```

## 8. Atualização e rollback

- **Atualizar:** `make deploy VERSION=vX.Y.Z` (faça backup do banco antes se houver novas migrações).
- **Rollback:** execute `make deploy VERSION=vANTERIOR`. Se a versão nova aplicou uma migração incompatível, restaure o dump tirado antes da atualização.

## 9. Conectar o Claude Code

Na interface web, vá em **Configurações → Tokens MCP** e crie um token (`read` para apenas consulta ou `read_write` para ler a fila e gravar inventário/achados). Depois rode na sua máquina:

```bash
claude mcp add --transport http tiiv-network https://SEU-DOMINIO/mcp \
  --header "Authorization: Bearer SEU_TOKEN"
```

Se o certificado foi emitido por desafio DNS, nenhuma configuração extra de CA é necessária.

## 10. Usar pelo claude.ai (opcional)

O claude.ai acessa pela nuvem da Anthropic, não pelo seu computador. Libere **só o endereço exato `/mcp`**, e só para os [IPs publicados para conectores](https://platform.claude.com/docs/en/api/ip-addresses). Com Traefik, use uma rota própria, além da rota restrita à rede interna:

```yaml
labels:
  - "traefik.http.routers.tiiv-network.service=tiiv-network"
  - "traefik.http.routers.tiiv-network-mcp.rule=Host(`rede.exemplo.com.br`) && Path(`/mcp`)"
  - "traefik.http.routers.tiiv-network-mcp.priority=1000"
  - "traefik.http.routers.tiiv-network-mcp.entrypoints=websecure"
  - "traefik.http.routers.tiiv-network-mcp.tls.certresolver=dns"
  - "traefik.http.routers.tiiv-network-mcp.service=tiiv-network"
  - "traefik.http.routers.tiiv-network-mcp.middlewares=tiiv-network-claude"
  - "traefik.http.middlewares.tiiv-network-claude.ipallowlist.sourcerange=REDE_INTERNA,160.79.104.0/21,153.61.216.0/21"
```

Esses IPs são compartilhados por todos os clientes da Anthropic: **ali, a proteção é o token**. Crie um só para o claude.ai, de preferência `read`, e revogue se houver suspeita de vazamento. O DNS precisa apontar direto para a VM, sem proxy da Cloudflare, senão o filtro enxerga o IP do proxy.
