import { at } from './base'

export class ApiError extends Error {
  constructor(public status: number, message: string) {
    super(message)
  }
}

let signedOut = () => {}
export const onSignedOut = (f: () => void) => (signedOut = f)

// How long to wait for an answer, in ms. A browser keeps only a few requests to
// one place open at a time: one that never ends would take a place from all others.
export const patience = { short: 15_000, usual: 45_000, long: 120_000 }

async function request(method: string, path: string, body?: unknown, signal?: AbortSignal, wait = 0): Promise<Response> {
  const own = new AbortController()
  signal?.addEventListener('abort', () => own.abort())
  if (signal?.aborted) own.abort()
  const late = wait ? setTimeout(() => own.abort(), wait) : undefined
  const init: RequestInit = { method, signal: own.signal }
  if (body instanceof Blob) init.body = body
  else if (body !== undefined) {
    init.body = JSON.stringify(body)
    init.headers = { 'Content-Type': 'application/json' }
  }
  let res: Response
  try {
    res = await fetch(at('/api') + path, init)
  } catch (e) {
    if (signal?.aborted) throw e
    throw new ApiError(0, 'Atrilo cannot be reached.')
  } finally {
    clearTimeout(late)
  }
  if (!res.ok) {
    let msg = 'Something went wrong.'
    try {
      msg = (await res.json()).error ?? msg
    } catch {
      // not JSON
    }
    if (res.status === 401 && path !== '/login') signedOut()
    throw new ApiError(res.status, msg.charAt(0).toUpperCase() + msg.slice(1))
  }
  return res
}

async function json<T>(res: Response): Promise<T> {
  return res.status === 204 ? (undefined as T) : res.json()
}

export const get = <T>(path: string, signal?: AbortSignal) => request('GET', path, undefined, signal, patience.usual).then((r) => json<T>(r))
export const post = <T>(path: string, body: unknown = {}, wait = 0) => request('POST', path, body, undefined, wait).then((r) => json<T>(r))
export const put = <T>(path: string, body: unknown, wait = 0) => request('PUT', path, body, undefined, wait).then((r) => json<T>(r))
export const patch = <T>(path: string, body: unknown) => request('PATCH', path, body).then((r) => json<T>(r))
export const del = (path: string) => request('DELETE', path).then(() => {})

/** Reads a server-sent event stream. */
export async function stream(path: string, body: unknown, on: (event: string, data: any) => void, signal?: AbortSignal) {
  const res = await request('POST', path, body, signal)
  const reader = res.body!.pipeThrough(new TextDecoderStream()).getReader()
  let buffer = ''
  for (;;) {
    const { value, done } = await reader.read()
    if (done) return
    buffer += value
    let end: number
    while ((end = buffer.indexOf('\n\n')) >= 0) {
      const chunk = buffer.slice(0, end)
      buffer = buffer.slice(end + 2)
      const event = /^event: (.*)$/m.exec(chunk)?.[1]
      const data = /^data: (.*)$/m.exec(chunk)?.[1]
      if (event && data !== undefined) on(event, JSON.parse(data))
    }
  }
}
