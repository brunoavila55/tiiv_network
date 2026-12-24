// Small fetch wrapper: JSON, CSRF header and errors with a message ready to show.
let csrf = ''
export const setCsrf = (token) => {
  csrf = token ?? ''
}

export class ApiError extends Error {
  constructor(status, code, message) {
    super(message)
    this.status = status
    this.code = code
  }
}

const OFFLINE = 'Sem resposta do servidor. Confira a rede ou a VPN e tente de novo.'

let transport = (path, init) => fetch('/api' + path, init)
// Only used by the example data mode (npm run demo) and by tests.
export const setTransport = (fn) => {
  transport = fn
}

export async function api(path, { method = 'GET', body, signal } = {}) {
  const requestToken = csrf
  const headers = {}
  if (method !== 'GET') headers['X-CSRF-Token'] = csrf
  const isForm = body instanceof FormData
  if (body !== undefined && !isForm) headers['Content-Type'] = 'application/json'
  let res
  try {
    res = await transport(path, {
      method,
      headers,
      signal,
      credentials: 'same-origin',
      body: body === undefined || isForm ? body : JSON.stringify(body),
    })
  } catch (e) {
    if (e.name === 'AbortError') throw e
    throw new ApiError(0, 'sem_conexao', OFFLINE)
  }
  if (res.status === 204) return null
  const data = await res.json().catch(() => null)
  if (!res.ok) {
    const err = data?.error
    if (requestToken === csrf && res.status === 401 && err?.code === 'sem_sessao') window.dispatchEvent(new Event('session-ended'))
    throw new ApiError(res.status, err?.code ?? 'erro', err?.message ?? 'O servidor não conseguiu responder. Tente de novo.')
  }
  return data
}

export const query = (params) => {
  const p = new URLSearchParams()
  for (const [k, v] of Object.entries(params ?? {})) {
    if (v !== undefined && v !== null && v !== '') p.set(k, v)
  }
  const s = p.toString()
  return s ? '?' + s : ''
}
