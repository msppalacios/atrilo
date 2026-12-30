// What a list showed last, so that coming back to it has no empty moment.
// Kept by person, and only while the app is open.
import { app } from './app.svelte'

const seen = new Map<string, unknown>()
const key = (path: string) => `${app.user?.name}\n${path}`

export const last = <T>(path: string) => (seen.get(key(path)) as T | undefined) ?? null
export const keep = <T>(path: string, value: T) => (seen.set(key(path), value), value)
