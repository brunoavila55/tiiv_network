-- +goose Up
-- Device metadata may itself have been inferred from a held file. Expose only
-- the device ID, role and site until the current version is released.
CREATE VIEW mcp_devices AS
SELECT d.id,d.role,s.name AS site,
 CASE WHEN b.mcp_liberado IS FALSE THEN '' ELSE d.name END AS name,
 CASE WHEN b.mcp_liberado IS FALSE THEN '' ELSE d.vendor END AS vendor,
 CASE WHEN b.mcp_liberado IS FALSE THEN '' ELSE d.model END AS model,
 CASE WHEN b.mcp_liberado IS FALSE THEN '' ELSE d.os_version END AS os_version,
 CASE WHEN b.mcp_liberado THEN b.id END AS backup_id,
 CASE WHEN b.mcp_liberado THEN b.version END AS version,
 CASE WHEN b.id IS NULL THEN 'sem_backup'
      WHEN NOT b.mcp_liberado THEN 'aguardando_liberacao'
      WHEN q.status='lendo' AND q.reserved_until<=now()
       THEN CASE WHEN q.delivered='{}' THEN 'pendente' ELSE 'parcial' END
      ELSE coalesce(q.status,'pendente') END AS reading,
 coalesce((SELECT sum(upper(r)-lower(r))*100 FROM unnest(q.delivered) r)
          / nullif(b.line_count,0),0)::int AS coverage
FROM devices d LEFT JOIN sites s ON s.id=d.site_id
LEFT JOIN LATERAL (SELECT id,version,mcp_liberado,line_count FROM backups
 WHERE device_id=d.id ORDER BY version DESC LIMIT 1) b ON true
LEFT JOIN reading_queue q ON q.backup_id=b.id AND b.mcp_liberado;

-- +goose Down
DROP VIEW mcp_devices;
