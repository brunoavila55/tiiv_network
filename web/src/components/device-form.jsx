import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { api } from '../lib/api'
import { ROLES, roleLabel, VENDORS, vendorLabel } from '../lib/labels'
import { Combobox } from './combobox'
import { Button, Dialog, Field, Input, Select, useAction } from './ui'

/** Creates a device without backup, or edits an existing one. */
export function DeviceDialog({ device, name: initialName = '', onClose, onSaved }) {
  const { run, busy } = useAction()
  const sites = useQuery({ queryKey: ['sites'], queryFn: () => api('/sites') })
  const [form, setForm] = useState({
    name: device?.name ?? initialName,
    role: device?.role ?? 'outro',
    site_id: device?.site_id ?? null,
    vendor: device?.vendor ?? '',
    model: device?.model ?? '',
  })
  const set = (k) => (e) => setForm({ ...form, [k]: e.target.value })
  const createSite = async (name) => {
    const s = await run(() => api('/sites', { method: 'POST', body: { name } }), { refresh: ['sites'] })
    if (s) setForm((f) => ({ ...f, site_id: s.id }))
  }
  const submit = async (e) => {
    e.preventDefault()
    const r = await run(() => api(device ? `/devices/${device.id}` : '/devices', { method: device ? 'PATCH' : 'POST', body: { ...form, name: form.name.trim() } }), {
      refresh: ['devices', 'device', 'map', 'overview', 'sites'],
      success: device ? 'Equipamento atualizado.' : 'Equipamento criado.',
    })
    if (r) {
      onSaved?.(r)
      onClose()
    }
  }
  return (
    <Dialog
      title={device ? 'Editar equipamento' : 'Novo equipamento'}
      onClose={onClose}
      footer={
        <>
          <Button onClick={onClose}>Cancelar</Button>
          <Button look="primary" type="submit" form="equipamento" busy={busy}>Salvar</Button>
        </>
      }
    >
      <form id="equipamento" onSubmit={submit} className="space-y-4">
        {!device && <p className="text-sm text-ink-2">Use para o que não tem backup: switch simples, rádio ou operadora. Os outros são criados quando você envia o .txt.</p>}
        <Field label="Nome">{(p) => <Input {...p} value={form.name} onChange={set('name')} maxLength={120} required />}</Field>
        <Field label="Função">
          {(p) => (
            <Select {...p} value={form.role} onChange={set('role')}>
              {ROLES.map((r) => <option key={r} value={r}>{roleLabel[r]}</option>)}
            </Select>
          )}
        </Field>
        <Field label="Local" optional>
          {(p) => (
            <Combobox {...p} placeholder="Cidade ou POP" value={form.site_id} onChange={(v) => setForm({ ...form, site_id: v })} onCreate={createSite} options={(sites.data?.items ?? []).map((s) => ({ value: s.id, label: s.name }))} />
          )}
        </Field>
        <div className="grid gap-4 sm:grid-cols-2">
          <Field label="Marca" optional>
            {(p) => (
              <Select {...p} value={form.vendor} onChange={set('vendor')}>
                <option value="">Não informada</option>
                {[...new Set([...VENDORS, form.vendor].filter(Boolean))].map((v) => <option key={v} value={v}>{vendorLabel(v)}</option>)}
              </Select>
            )}
          </Field>
          <Field label="Modelo" optional>{(p) => <Input {...p} value={form.model} onChange={set('model')} maxLength={120} />}</Field>
        </div>
      </form>
    </Dialog>
  )
}
