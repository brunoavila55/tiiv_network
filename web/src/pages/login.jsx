import { useState } from 'react'
import { Logo } from '../components/logo'
import { Button, Field, Input, Notice } from '../components/ui'
import { api } from '../lib/api'
import { useTitle } from '../lib/hooks'
import { useSession } from '../lib/session'

export default function LoginPage() {
  const { status, expired, error: offline, enter, reload } = useSession()
  const setup = status === 'setup'
  useTitle(setup ? 'Criar o primeiro usuário' : 'Entrar')
  const [form, setForm] = useState({ name: '', username: '', password: '' })
  const [error, setError] = useState(null)
  const [busy, setBusy] = useState(false)
  const bind = (k) => ({ value: form[k], onChange: (e) => setForm({ ...form, [k]: e.target.value }) })

  const submit = async (e) => {
    e.preventDefault()
    setBusy(true)
    setError(null)
    try {
      enter(await api(setup ? '/setup' : '/login', { method: 'POST', body: setup ? form : { username: form.username, password: form.password } }))
    } catch (err) {
      setError(err.message)
      setBusy(false)
      if (err.code === 'ja_configurado') reload()
    }
  }
  return (
    <main className="grid min-h-full place-items-center px-4 py-10">
      <div className="w-full max-w-sm">
        <div className="mb-7 flex flex-col items-center text-center">
          <Logo size={120} />
          <h1 className="mt-3 text-xl font-semibold">Tiiv Network</h1>
          {setup && <p className="mt-1 text-sm text-ink-2">Crie o primeiro usuário. Depois você adiciona o resto da equipe.</p>}
        </div>
        {status === 'offline' ? (
          <Notice tone="danger" title="Servidor indisponível" action={<Button size="sm" onClick={reload}>Tentar de novo</Button>}>
            {offline?.message}
          </Notice>
        ) : (
          <form onSubmit={submit} className="space-y-4 rounded-panel border border-line bg-surface p-5">
            {expired && !error && <Notice>Sua sessão terminou. Entre de novo para continuar de onde parou.</Notice>}
            {error && <Notice tone="danger">{error}</Notice>}
            {setup && <Field label="Seu nome">{(p) => <Input {...p} {...bind('name')} autoComplete="name" required />}</Field>}
            <Field label="Usuário">
              {/* The login screen has a single purpose, so focus starts in its first field. */}
              {/* eslint-disable-next-line jsx-a11y/no-autofocus */}
              {(p) => <Input {...p} {...bind('username')} autoComplete="username" autoCapitalize="none" spellCheck={false} autoFocus={!setup} required />}
            </Field>
            <Field label="Senha" hint={setup ? 'Pelo menos 10 caracteres.' : undefined}>
              {(p) => <Input {...p} {...bind('password')} type="password" autoComplete={setup ? 'new-password' : 'current-password'} minLength={setup ? 10 : undefined} required />}
            </Field>
            <Button type="submit" look="primary" busy={busy} className="w-full">
              {setup ? 'Criar usuário e entrar' : 'Entrar'}
            </Button>
          </form>
        )}
      </div>
    </main>
  )
}
