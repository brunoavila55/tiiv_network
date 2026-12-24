import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { act, render, screen } from '@testing-library/react'
import { afterEach, expect, test, vi } from 'vitest'
import { api, setCsrf } from './api'
import { SessionProvider, useSession } from './session'
import { UploadProvider, useUploads } from './uploads'

afterEach(() => {
  vi.unstubAllGlobals()
  setCsrf('')
})

function Queue() {
  const { add } = useUploads()
  return <button onClick={() => add(Array.from({ length: 6 }, () => new File(['config'], 'router.txt')))}>Upload</button>
}

function Screen() {
  const { status, enter } = useSession()
  if (status === 'ready') return <UploadProvider><Queue /></UploadProvider>
  return <button onClick={() => enter({ user: { id: 2 }, csrf_token: 'second' })}>{status}</button>
}

test('expiry clears cached text, stops uploads and ignores late 401 from the old session', async () => {
  const client = new QueryClient()
  const uploads = []
  const late = Promise.withResolvers()
  const denied = () => Response.json({ error: { code: 'sem_sessao' } }, { status: 401 })
  const fetch = vi.fn(async (url, init) => {
    if (url === '/api/session') return Response.json({ user: { id: 1 }, csrf_token: 'first' })
    if (url === '/api/late') return late.promise
    if (url === '/api/expire') return denied()
    if (url === '/api/backups') {
      uploads.push(init.signal)
      return new Promise((_, reject) => init.signal.addEventListener('abort', () => reject(init.signal.reason)))
    }
    return Response.json({ token: init.headers['X-CSRF-Token'] })
  })
  vi.stubGlobal('fetch', fetch)
  render(<QueryClientProvider client={client}><SessionProvider><Screen /></SessionProvider></QueryClientProvider>)
  const button = await screen.findByText('Upload')
  client.setQueryData(['text', 1, 0], ['private'])
  act(() => button.click())
  expect(uploads).toHaveLength(4)
  const pending = api('/late')
  await act(async () => { await expect(api('/expire')).rejects.toMatchObject({ status: 401 }) })
  expect(client.getQueryData(['text', 1, 0])).toBeUndefined()
  expect(uploads.every((s) => s.aborted)).toBe(true)
  expect(uploads).toHaveLength(4)
  expect(await api('/probe', { method: 'POST' })).toEqual({ token: '' })
  act(() => screen.getByText('login').click())
  await act(async () => {
    late.resolve(denied())
    await expect(pending).rejects.toMatchObject({ status: 401 })
  })
  expect(screen.getByText('Upload')).toBeTruthy()
  expect(await api('/probe', { method: 'POST' })).toEqual({ token: 'second' })
})
