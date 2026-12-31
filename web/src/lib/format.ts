import type { Book } from './types'

// A narrator reads about this many words a minute.
/** A file's size, as people say it. */
export const size = (n: number) => (n < 1e6 ? 'Under 1 MB' : n < 1e9 ? `${Math.round(n / 1e6)} MB` : `${(n / 1e9).toFixed(1)} GB`)

export const WPM = 165

export function duration(words: number) {
  const m = Math.max(1, Math.round(words / WPM))
  return m < 60 ? `${m}m` : `${Math.floor(m / 60)}h ${m % 60}m`
}

export function clock(seconds: number) {
  const s = Math.max(0, Math.round(seconds))
  const h = Math.floor(s / 3600)
  const m = Math.floor((s % 3600) / 60)
  const sec = String(s % 60).padStart(2, '0')
  return h ? `${h}:${String(m).padStart(2, '0')}:${sec}` : `${m}:${sec}`
}

export const progress = (b: Book) => (b.blocks > 1 ? b.position / (b.blocks - 1) : 0)

export const left = (b: Book) => (b.position === 0 ? 'New' : `${duration(b.words * (1 - progress(b)))} left`)

export function when(unix: number) {
  const d = new Date(unix * 1000)
  const now = new Date()
  const days = Math.round((new Date(now.toDateString()).getTime() - new Date(d.toDateString()).getTime()) / 86400000)
  if (days === 0) return d.toLocaleTimeString([], { hour: 'numeric', minute: '2-digit' })
  if (days < 7) return d.toLocaleDateString('en-US', { weekday: 'long' })
  return d.toLocaleDateString('en-US', { month: 'short', day: 'numeric' })
}

// Colors used when a book has no cover to take them from.
export const PLAIN = ['#1b1210', '#43271f', '#d97a55', '#ffc4a8', '#ff8a63']
export const paletteOf = (b?: { palette?: string[] } | null) => (b?.palette?.length === 5 ? b.palette : PLAIN)
