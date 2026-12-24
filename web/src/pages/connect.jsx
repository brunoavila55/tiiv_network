import { useQuery } from '@tanstack/react-query'
import { CircleCheck, LoaderCircle } from 'lucide-react'
import { useState } from 'react'
import { Link } from 'react-router'
import { Button, CommandBlock, Field, Input, Notice, PageHeader, Segmented, useAction } from '../components/ui'
import { api } from '../lib/api'
import { fmtAgo } from '../lib/format'
import { useTitle } from '../lib/hooks'
import { useSession } from '../lib/session'

function Step({ n, title, children }) {
  return (
    <li className="grid grid-cols-[2rem_minmax(0,1fr)] gap-x-3">
      <span className="grid size-8 place-items-center rounded-full border border-line-strong bg-surface text-sm font-semibold" aria-hidden>{n}</span>
      <div className="pb-7">
        <h2 className="pt-0.5 text-lg font-semibold">{title}</h2>
        <div className="mt-2 space-y-3">{children}</div>
      </div>
    </li>
  )
}

export default function ConnectPage() {
  useTitle('Conectar ao Claude Code')
  const { user } = useSession()
  const { run, busy } = useAction()
  const [name, setName] = useState(`Claude Code de ${user.name.split(' ')[0]}`)
  const [scope, setScope] = useState('read_write')
  const [created, setCreated] = useState(null)
  const tokens = useQuery({ queryKey: ['mcp-tokens'], queryFn: () => api('/mcp-tokens'), refetchInterval: created ? 2000 : false })
  const mine = tokens.data?.items.find((t) => t.id === created?.id)
  const connected = mine?.last_used_at
  const others = tokens.data?.items.filter((t) => t.last_used_at && !t.revoked_at) ?? []
  const url = tokens.data?.mcp_url ?? `${window.location.origin}/mcp`

  const create = async (e) => {
    e.preventDefault()
    const r = await run(() => api('/mcp-tokens', { method: 'POST', body: { name: name.trim(), scope } }), { refresh: ['mcp-tokens'] })
    if (r) setCreated(r)
  }
  return (
    <>
      <PageHeader title="Conectar ao Claude Code" description="O Claude Code lê os backups mascarados, grava o inventário e registra os problemas." />
      <ol className="max-w-2xl px-4 pt-3 pb-8 lg:px-6">
        <Step n={1} title="Crie um token">
          {created ? (
            <p className="flex items-center gap-2 text-sm"><CircleCheck size={18} className="text-ok" aria-hidden /> Token “{created.name}” criado.</p>
          ) : (
            <form onSubmit={create} className="space-y-3">
              <Field label="Nome" hint="Para você reconhecer depois. Crie um por pessoa.">{(p) => <Input {...p} value={name} maxLength={80} onChange={(e) => setName(e.target.value)} required />}</Field>
              <div>
                <Segmented label="O que ele pode fazer" value={scope} onChange={setScope} options={[{ value: 'read_write', label: 'Ler e registrar' }, { value: 'read', label: 'Só consultar' }]} />
                <p className="mt-1 text-xs text-ink-3">{scope === 'read' ? 'Consulta inventário, ligações e achados. Não grava nada.' : 'Necessário para ler a fila e registrar achados. Nunca apaga nada.'}</p>
              </div>
              <Button type="submit" look="primary" busy={busy}>Criar token</Button>
            </form>
          )}
        </Step>
        <Step n={2} title="Rode este comando no terminal">
          {created ? (
            <>
              <CommandBlock label="Terminal onde você usa o Claude Code" text={`claude mcp add --transport http tiiv-network ${url} \\\n  --header "Authorization: Bearer ${created.token}"`} />
              <Notice tone="warn">Copie agora. O token não aparece de novo. Se perder, crie outro e revogue este em <Link to="/configuracoes" className="underline underline-offset-4">Configurações</Link>.</Notice>
            </>
          ) : (
            <p className="text-sm text-ink-2">O comando aparece aqui assim que você criar o token.</p>
          )}
        </Step>
        <Step n={3} title="Abra o Claude Code e peça">
          <CommandBlock label="Para ler os backups na ordem dos caminhos" text="Use o tiiv-network e leia a fila." />
          <CommandBlock label="Depois, para procurar problemas entre os equipamentos" text="Use o tiiv-network e analise a rede." />
          <div role="status">
            {connected ? (
              <Notice tone="ok" title="Conectado">Primeira chamada recebida {fmtAgo(mine.last_used_at)}. Acompanhe a leitura na <Link to="/" className="underline underline-offset-4">Visão geral</Link>.</Notice>
            ) : created ? (
              <Notice><span className="inline-flex items-center gap-2"><LoaderCircle size={16} className="animate-spin" aria-hidden /> Esperando a primeira chamada</span></Notice>
            ) : (
              others.length > 0 && <p className="text-sm text-ink-2">Já conectado: {others.map((t) => `${t.name} (${fmtAgo(t.last_used_at)})`).join(', ')}.</p>
            )}
          </div>
        </Step>
      </ol>
    </>
  )
}
