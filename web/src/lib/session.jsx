import { useQueryClient } from '@tanstack/react-query'
import { createContext, useContext, useEffect, useState } from 'react'
import { api, setCsrf } from './api'

const SessionContext = createContext(null)
export const useSession = () => useContext(SessionContext)

const ready = (s) => {
  setCsrf(s.csrf_token)
  return { status: 'ready', user: s.user }
}

async function currentState() {
  try {
    return ready(await api('/session'))
  } catch (error) {
    if (error.status !== 401) return { status: 'offline', user: null, error }
  }
  try {
    const { needed } = await api('/setup')
    return { status: needed ? 'setup' : 'login', user: null }
  } catch (error) {
    return { status: 'offline', user: null, error }
  }
}

/** status: loading | setup | login | ready | offline */
export function SessionProvider({ children }) {
  const client = useQueryClient()
  const [state, setState] = useState({ status: 'loading', user: null })
  const enter = (s) => setState(ready(s))
  const reload = () => currentState().then(setState)
  useEffect(() => {
    currentState().then(setState)
    const ended = () => {
      setCsrf('')
      client.clear()
      setState((s) => (s.status === 'ready' ? { status: 'login', user: null, expired: true } : s))
    }
    window.addEventListener('session-ended', ended)
    return () => window.removeEventListener('session-ended', ended)
  }, [client])

  const logout = async () => {
    await api('/logout', { method: 'POST' }).catch(() => {})
    client.clear()
    setCsrf('')
    setState({ status: 'login', user: null })
  }
  return <SessionContext value={{ ...state, enter, logout, reload }}>{children}</SessionContext>
}
