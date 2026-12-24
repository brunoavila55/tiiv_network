# API interna (interface web ⇄ backend)

Contrato entre `internal/http` e `web/`. JSON, campos em inglês, valores de domínio em português (os mesmos do banco).

## Regras gerais

- Base `/api`. Cookie `tiiv_session`. Toda mutação envia `X-CSRF-Token` (vem de `GET /session`).
- Erro: status HTTP + `{"error":{"code":"...","message":"texto em português que diz como resolver"}}`. 401 = sem sessão.
- Lista: `{"items":[...]}` e, quando paginada, `"next_cursor": "..." | null` (enviar em `?cursor=`). Nunca `null` em lista vazia.
- Datas em RFC 3339. `PATCH` altera só os campos enviados. Sem corpo na resposta = 204.
- Posições em linha (`start`, `end`) são em **code points Unicode**, base 0, fim exclusivo. Linhas são base 1.
- Nunca devolver `original_encrypted`, o valor literal de uma regra, nem hash de token. O texto enviado à interface é sempre o mascarado.

Tipos reutilizados:

```
DeviceRef  = {id, name, role, vendor}
Reading    = "sem_backup" | "aguardando_liberacao" | "pendente" | "lendo" | "parcial" | "lido"
Device     = {id, name, vendor, model, os_version, serial, hostname, role, site_id|null, site_name|null,
              reading: Reading, coverage: 0..100, open_findings: int, worst_severity|null,
              last_backup_at|null, current_backup_id|null, path_kind: "principal"|"reserva"|null, link_count: int}
Span       = {line, start, end, type?, reason?}
Link       = {id, device_a: DeviceRef, interface_a, device_b: DeviceRef, interface_b, kind, role,
              capacity_mbps|null, note, origin, status, reason, updated_at}
Path       = {id, name, kind, position, note, hops: [{position, device: DeviceRef, link_id|null, missing_link: bool}]}
Finding    = {id, title, severity, category, confidence, status, access_risk, devices: [DeviceRef],
              site_names: [string], created_at, updated_at}
```

"Backup atual" de um equipamento = o de maior `version`. Cobertura, inventário e leitura são sempre os do backup atual.

## Login, usuários e tokens (pronto em `auth.go`)

| Rota | Corpo → resposta |
|---|---|
| `GET /setup` | `{needed}` (sem sessão) |
| `POST /setup` | `{username,name,password}` → `Session` (sem sessão) |
| `POST /login` | `{username,password}` → `Session` = `{user:{id,username,name}, csrf_token}` |
| `GET /session` · `POST /logout` | |
| `GET /users` · `POST /users` | `{items:[{id,username,name,created_at,disabled_at}]}` |
| `POST /users/{id}/password` · `POST /users/{id}/disabled` | `{password}` · `{disabled}` |
| `GET /mcp-tokens` | `{items:[{id,name,scope,created_at,last_used_at,revoked_at,created_by_name}], mcp_url}` |
| `POST /mcp-tokens` | `{name,scope}` → `{id,name,scope,token}` (única vez) |
| `POST /mcp-tokens/{id}/revoke` | |
| `GET /audit?before=` | `{items, has_more}` |

## Backups (`backups.go`)

| Rota | Descrição |
|---|---|
| `POST /backups` | multipart, **um** arquivo por requisição (campo `file`; opcional `device_id`). A interface envia até 300 em paralelo limitado, então a falha de um não afeta os outros. → `UploadResult` |
| `GET /backups/pending` | Tudo o que espera o usuário. `{items:[BackupSummary]}` |
| `GET /backups/{id}` | `BackupSummary` |
| `POST /backups/{id}/device` | Resolve a dúvida: `{device_id}` ou `{create:{name,role?,site_id?,vendor?}}` → `UploadResult` |
| `PATCH /backups/{id}` | `{vendor}` corrige a marca |
| `GET /backups/{id}/text?from=1&limit=2000` | `{backup_id, line_count, from, lines:[string], masks:[Span], suspicions:[Span]}` só da faixa. `limit` até 5000 |
| `POST /backups/{id}/release` | Libera para o Claude, aprova a marca e libera os próximos/pendentes dela que não tenham suspeita. → `{released_ids:[int]}` |
| `POST /backups/{id}/mask` | "Mascarar isto também": `{line,start,end}` (posição no texto mascarado) → `{rule_id, reprocessed: int, backup: BackupSummary}` |
| `POST /backups/{id}/dismiss` | `{line,start,end}`: o trecho suspeito não é segredo → `BackupSummary` |
| `GET /redaction-rules` · `DELETE /redaction-rules/{id}` | `{items:[{id,name,key_prefix,has_literal,created_by_name,created_at}]}` |
| `GET /backups/{id}/diff?against={id}` | `{from:BackupSummary,to:BackupSummary,hunks:[{lines:[{op:" "\|"+"\|"-", old_line\|null, new_line\|null, text}]}]}`. Sem `against`, compara com a versão anterior |

```
BackupSummary = {id, device: DeviceRef|null, version, filename, vendor, hostname, uploaded_by_name, uploaded_at,
                 line_count, mcp_liberado, released_at|null, mask_count, suspicion_count,
                 hold: null | "escolher_equipamento" | "marca_nova" | "trecho_suspeito",
                 candidates: [DeviceRef]}
UploadResult  = {outcome: "novo"|"nova_versao"|"sem_mudanca"|"precisa_escolher", backup: BackupSummary}
```

Erros próprios do upload (422): `arquivo_binario`, `backup_mikrotik` (ensina `/export file=nome`), `arquivo_vazio`, `muito_grande`.

## Fila (`backups.go`)

| Rota | Descrição |
|---|---|
| `GET /queue` | `{counts:{pendente,lendo,parcial,lido}, items:[{id, backup_id, device: DeviceRef, status, coverage, position, path_name\|null, reserved_until\|null, boosted}]}` na ordem de leitura (`lido` no fim) |
| `POST /queue/{id}/boost` | Passa para a frente |

## Equipamentos e locais (`devices.go`)

| Rota | Descrição |
|---|---|
| `GET /devices?q=&site_id=&role=&vendor=&reading=` | `{items:[Device]}` sem paginação (até alguns milhares) |
| `POST /devices` | `{name, role?, vendor?, model?, site_id?}` (sem backup) → `Device` |
| `POST /devices/site` | `{device_ids:[int], site_id:int\|null}` → `{updated:int}`. Define o local de vários de uma vez |
| `GET /devices/{id}` | `Device` + `{addresses:[string], paths:[{id,name,kind}]}` |
| `PATCH /devices/{id}` | `{name?,role?,vendor?,model?,os_version?,serial?,site_id?\|null}` → `Device` |
| `DELETE /devices/{id}` | Apaga com backups. Só pela interface |
| `GET /devices/{id}/backups` | `{items:[BackupSummary]}` mais novo primeiro |
| `GET /devices/{id}/inventory?kind=` | `{backup_id\|null, items:[{id,kind,name,attributes,presumed,line_start,line_end}]}` |
| `GET /devices/{id}/interfaces` | `{items:[string]}` nomes do inventário, para as listas |
| `GET /sites` · `POST /sites` · `PATCH /sites/{id}` · `DELETE /sites/{id}` | `{items:[{id,name,device_count}]}` · `{name}` |

## Mapa (`topology.go`)

| Rota | Descrição |
|---|---|
| `GET /links?status=&device_id=` | `{items:[Link]}` (padrão: todas menos as rejeitadas) |
| `POST /links` | `{device_a_id, device_b_id, interface_a?, interface_b?, kind?, role?, capacity_mbps?, note?}` → `Link`. 409 `ligacao_repetida`; 422 `mesmo_equipamento` |
| `PATCH /links/{id}` · `DELETE /links/{id}` | mesmos campos opcionais |
| `POST /links/{id}/confirm` · `POST /links/{id}/reject` | sugestões. Responde `200` com a `Link` |
| `POST /links/suggest` | Procura sugestões no inventário → `{created: int}` |
| `GET /paths` · `POST /paths` · `PATCH /paths/{id}` · `DELETE /paths/{id}` | Corpo: `{name, kind, note?, device_ids:[int], create_missing_links?: bool}`. A ligação de cada passo é achada pelo par |
| `POST /paths/order` | `{ids:[int]}` ordem de importância |
| `GET /map` | `{devices:[Device], links:[Link] (confirmadas e sugeridas), paths:[Path], sites:[{id,name}], positions:[{device_id,x,y}], unlinked_ids:[int]}`. Com 300 equipamentos responde em < 300 ms |
| `PUT /map/positions/{id}` · `DELETE /map/positions/{id}` | `{x:int, y:int}`, de -20000 a 20000: onde o usuário pôs o equipamento, igual para toda a equipe. Apagar volta à posição automática |
| `DELETE /map/positions` | Volta todos à posição automática |

O servidor guarda `device_a_id < device_b_id`; ao trocar a ordem, troca também as interfaces.
Criar, mudar ou apagar caminho ou função recalcula a prioridade da fila.

## Achados (`findings.go`)

| Rota | Descrição |
|---|---|
| `GET /findings?severity=a,b&status=a,b&site_id=&device_id=&category=&q=&cursor=` | `{items:[Finding], next_cursor, total, counts:{critica,alta,media,baixa,info}}`. Ordem: severidade, depois mais novo. `counts` ignora só o filtro de severidade |
| `GET /findings/{id}` | `Finding` + `{description, impact, fix_commands, undo_commands, fix_notes, access_risk_note, status_reason, status_by_name\|null, status_at\|null, previous_status\|null, check_id, evidences:[Evidence]}` |
| `POST /findings/{id}/status` | `{status, reason?}`. `falso_positivo` e `risco_aceito` exigem `reason` |
| `POST /findings/{id}/undo` | Volta ao status anterior. Assim como `/status`, responde `200` com o achado |

```
Evidence = {id, kind:"config", device: DeviceRef, backup_id, backup_version, is_current: bool, line_start, line_end, note,
            excerpt: {from, lines:[string]}}   // 3 linhas de contexto antes e depois, no máximo 60 linhas
         | {id, kind:"log", device: DeviceRef|null, note, records:[{at, severity, message}]}
```

## Visão geral e busca (`overview.go`)

`GET /overview` →
```
{attention: [Finding] (até 6; abertos ou confirmados, crítica e alta primeiro),
 counts: {critica,alta,media,baixa,info} (abertos e confirmados),
 paths: [{id,name,kind,hops:[{device:DeviceRef, reading, worst_severity|null}], worst_severity|null, open_findings, unread: int}],
 reading: {total, lido, parcial, lendo, pendente, aguardando_liberacao, sem_backup},
 sites: [{id|null, name, device_count, affected_count, worst_severity|null}],
 stale_backups: [{device:DeviceRef, last_backup_at}] (mais de 30 dias, até 10), stale_total: int,
 onboarding: {has_backups, has_primary_path, mcp_connected, has_findings}}
```

`GET /search?q=` → `{devices:[DeviceRef + {match}], items:[{device:DeviceRef, kind, name, line_start}], findings:[{id,title,severity,status}], paths:[{id,name,kind}]}`, até 8 de cada. IP também casa com sub-rede que o contém.

## Logs (`logs.go`, entrega P0.1)

| Rota | Descrição |
|---|---|
| `GET /logs/status` | `{enabled, listen, retention_days, max_gb, used_bytes, dropped:[{source_ip,count,last_at}], unknown_sources:[{source_ip,count,first_at,last_at,last_message}], main_path_devices:[{device:DeviceRef, receiving, last_at\|null, clock_skew_seconds\|null}]}` |
| `GET /logs?device_id=&severity=a,b&event=&q=&from=&to=&cursor=` | `{items:[LogEntry], next_cursor}` mais novo primeiro, 200 por página |
| `GET /logs/groups?...mesmos filtros` | `{items:[{pattern, sample, count, first_at, last_at, severity, event, device:DeviceRef\|null}]}` |
| `GET /logs/stream?...mesmos filtros` | SSE. Evento `log` com um `[LogEntry]`; `ping` a cada 15 s |
| `POST /logs/sources` | `{source_ip, device_id}` associa a origem e os logs já recebidos |
| `GET /logs/commands?device_id=&management_ip=&topics=firewall,ppp,dhcp` | `{apply, undo}` comandos do MikroTik |

```
LogEntry = {id: string, received_at, device_time|null, device: DeviceRef|null, source_ip, severity, topics:[string], event, message}
```
