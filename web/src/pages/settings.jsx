import { useQuery } from '@tanstack/react-query'
import { Plug, Plus, UserPlus } from 'lucide-react'
import { useState } from 'react'
import { Link } from 'react-router'
import { Button, buttonClass, cx, Dialog, Field, Input, PageHeader, QueryState, Section, SkeletonRows, useAction } from '../components/ui'
import { api } from '../lib/api'
import { fmtAgo, fmtDate, plural } from '../lib/format'
import { useTitle } from '../lib/hooks'
import { useSession } from '../lib/session'

const row = 'flex flex-wrap items-center gap-x-4 gap-y-1 border-b border-line px-4 py-2.5 text-sm last:border-0'

function Tokens() {
  const q = useQuery({ queryKey: ['mcp-tokens'], queryFn: () => api('/mcp-tokens') })
  const { run, busy } = useAction()
  return (
    <Section title="Claude Code" flush action={<Link to="/conectar" className={buttonClass('secondary', 'sm')}><Plug size={15} aria-hidden />Conectar</Link>}>
      <QueryState query={q} skeleton={<SkeletonRows rows={2} />}>
        {(d) => (
          <ul>
            {d.items.length === 0 && <li className={row}>Nenhum token criado.</li>}
            {d.items.map((t) => (
              <li key={t.id} className={cx(row, t.revoked_at && 'text-ink-3')}>
                <span className="min-w-0 flex-1 basis-52">
                  <span className="font-medium">{t.name}</span>
                  <span className="block text-xs text-ink-2">{t.scope === 'read' ? 'Só consulta' : 'Lê e registra'}, criado por {t.created_by_name}</span>
                </span>
                <span className="text-ink-2">{t.revoked_at ? 'Revogado' : t.last_used_at ? `Usado ${fmtAgo(t.last_used_at)}` : 'Nunca usado'}</span>
                {!t.revoked_at && <Button size="sm" disabled={busy} onClick={() => run(() => api(`/mcp-tokens/${t.id}/revoke`, { method: 'POST' }), { refresh: ['mcp-tokens'], success: `“${t.name}” não acessa mais.` })}>Revogar</Button>}
              </li>
            ))}
          </ul>
        )}
      </QueryState>
    </Section>
  )
}

function UserDialog({ user, onClose }) {
  const { run, busy } = useAction()
  const [form, setForm] = useState({ name: '', username: '', password: '' })
  const bind = (k) => ({ value: form[k], onChange: (e) => setForm({ ...form, [k]: e.target.value }) })
  const submit = async (e) => {
    e.preventDefault()
    const ok = await run(() => api(user ? `/users/${user.id}/password` : '/users', { method: 'POST', body: user ? { password: form.password } : form }), { refresh: ['users'], success: user ? 'Senha trocada.' : 'Usuário criado.' })
    if (ok) onClose()
  }
  return (
    <Dialog title={user ? `Trocar a senha de ${user.name}` : 'Novo usuário'} onClose={onClose} footer={<><Button onClick={onClose}>Cancelar</Button><Button look="primary" type="submit" form="usuario" busy={busy}>Salvar</Button></>}>
      <form id="usuario" onSubmit={submit} className="space-y-4">
        {!user && <Field label="Nome">{(p) => <Input {...p} {...bind('name')} required />}</Field>}
        {!user && <Field label="Usuário">{(p) => <Input {...p} {...bind('username')} autoCapitalize="none" autoComplete="off" required />}</Field>}
        <Field label="Senha" hint="Pelo menos 10 caracteres.">{(p) => <Input {...p} {...bind('password')} type="password" autoComplete="new-password" minLength={10} required />}</Field>
      </form>
    </Dialog>
  )
}

function Users() {
  const { user: me } = useSession()
  const q = useQuery({ queryKey: ['users'], queryFn: () => api('/users') })
  const { run, busy } = useAction()
  const [dialog, setDialog] = useState(null)
  return (
    <Section title="Equipe" flush action={<Button size="sm" icon={UserPlus} onClick={() => setDialog({})}>Novo usuário</Button>}>
      <QueryState query={q} skeleton={<SkeletonRows rows={2} />}>
        {(d) => (
          <ul>
            {d.items.map((u) => (
              <li key={u.id} className={cx(row, u.disabled_at && 'text-ink-3')}>
                <span className="min-w-0 flex-1 basis-40"><span className="font-medium">{u.name}</span>{u.id === me.id && ' (você)'}<span className="block text-xs text-ink-2">{u.username}{u.disabled_at && ', sem acesso'}</span></span>
                <Button size="sm" look="quiet" onClick={() => setDialog({ user: u })}>Trocar senha</Button>
                {u.id !== me.id && <Button size="sm" disabled={busy} onClick={() => run(() => api(`/users/${u.id}/disabled`, { method: 'POST', body: { disabled: !u.disabled_at } }), { refresh: ['users'] })}>{u.disabled_at ? 'Devolver acesso' : 'Tirar acesso'}</Button>}
              </li>
            ))}
          </ul>
        )}
      </QueryState>
      {dialog && <UserDialog user={dialog.user} onClose={() => setDialog(null)} />}
    </Section>
  )
}

function Sites() {
  const q = useQuery({ queryKey: ['sites'], queryFn: () => api('/sites') })
  const { run, busy } = useAction()
  const [name, setName] = useState('')
  const refresh = ['sites', 'devices', 'overview', 'map']
  const add = async (e) => {
    e.preventDefault()
    if (await run(() => api('/sites', { method: 'POST', body: { name: name.trim() } }), { refresh })) setName('')
  }
  return (
    <Section title="Locais" flush>
      <QueryState query={q} skeleton={<SkeletonRows rows={2} />}>
        {(d) => (
          <ul>
            {d.items.map((s) => (
              <li key={s.id} className={row}>
                <span className="flex-1 font-medium">{s.name}</span>
                <span className="text-ink-2">{plural(s.device_count, 'equipamento', 'equipamentos')}</span>
                {s.device_count === 0 && <Button size="sm" look="quiet" disabled={busy} onClick={() => run(() => api(`/sites/${s.id}`, { method: 'DELETE' }), { refresh, success: `${s.name} foi apagado.` })}>Apagar</Button>}
              </li>
            ))}
          </ul>
        )}
      </QueryState>
      <form onSubmit={add} className="flex gap-2 border-t border-line p-3">
        <Input aria-label="Nome do local" placeholder="Cidade ou POP" value={name} maxLength={80} onChange={(e) => setName(e.target.value)} />
        <Button type="submit" icon={Plus} disabled={!name.trim() || busy}>Adicionar</Button>
      </form>
    </Section>
  )
}

function Rules() {
  const q = useQuery({ queryKey: ['redaction-rules'], queryFn: () => api('/redaction-rules') })
  const { run, busy } = useAction()
  const [removing, setRemoving] = useState(null)
  const remove = async () => {
    if (await run(() => api(`/redaction-rules/${removing.id}`, { method: 'DELETE' }), { refresh: ['redaction-rules', 'text', 'pending'], success: 'Regra apagada.' })) setRemoving(null)
  }
  return (
    <Section title="Regras de máscara da equipe" flush>
      <QueryState query={q} skeleton={<SkeletonRows rows={2} />}>
        {(d) => (
          <ul>
            {d.items.length === 0 && <li className={row}>Nenhuma. Elas nascem do botão “Mascarar isto também”, na conferência.</li>}
            {d.items.map((r) => (
              <li key={r.id} className={row}>
                <span className="min-w-0 flex-1 basis-48"><span className="font-mono font-medium wrap-anywhere">{r.name}</span><span className="block text-xs text-ink-2">{r.created_by_name}, {fmtDate(r.created_at)}</span></span>
                <Button size="sm" look="quiet" onClick={() => setRemoving(r)}>Apagar</Button>
              </li>
            ))}
          </ul>
        )}
      </QueryState>
      {removing && (
        <Dialog title="Apagar esta regra?" onClose={() => setRemoving(null)} footer={<><Button onClick={() => setRemoving(null)}>Cancelar</Button><Button look="danger" busy={busy} onClick={remove}>Apagar regra</Button></>}>
          <p>O que ela esconde volta a aparecer, inclusive para o Claude, nos arquivos já liberados.</p>
        </Dialog>
      )}
    </Section>
  )
}

const actionText = {
  login: 'entrou', setup: 'criou o primeiro usuário', usuario_criado: 'criou o usuário', usuario_desativado: 'mudou o acesso de', senha_trocada: 'trocou a senha de',
  token_criado: 'criou o token', token_revogado: 'revogou o token',
}

function Audit() {
  const q = useQuery({ queryKey: ['audit'], queryFn: () => api('/audit') })
  return (
    <Section title="Histórico" flush>
      <QueryState query={q} skeleton={<SkeletonRows rows={3} />}>
        {(d) => (
          <ul className="max-h-96 overflow-y-auto">
            {d.items.map((a) => (
              <li key={a.id} className={row}>
                <span className="min-w-0 flex-1 basis-48 wrap-anywhere"><span className="font-medium">{a.user_name ?? a.token_name ?? 'App'}</span> {actionText[a.action] ?? a.action.replaceAll('_', ' ')} {a.target}</span>
                <span className="text-xs text-ink-2">{fmtDate(a.at)}</span>
              </li>
            ))}
          </ul>
        )}
      </QueryState>
    </Section>
  )
}

export default function SettingsPage() {
  useTitle('Configurações')
  return (
    <>
      <PageHeader title="Configurações" />
      <div className="grid grid-cols-[minmax(0,1fr)] items-start gap-4 px-4 pb-8 lg:grid-cols-2 lg:px-6">
        <div className="space-y-4"><Tokens /><Users /><Audit /></div>
        <div className="space-y-4"><Sites /><Rules /></div>
      </div>
    </>
  )
}
