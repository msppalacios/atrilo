// What is newer than what is running: the server, or the desktop app showing it.
import { shell } from './shell'
import type { Updates } from './types'

export function newer(latest: string, current: string) {
  const [a, b] = [latest, current].map((v) => v.split('.').map(Number))
  if (a.length !== 3 || b.length !== 3) return false
  const i = a.findIndex((n, j) => n !== b[j])
  return i >= 0 && a[i] > b[i]
}

export type Notice = { title: string; how: string; action?: { label: string; href: string } }

export function notices(u: Updates): Notice[] {
  const out: Notice[] = []
  const download = u.page ? { label: 'Download', href: u.page } : undefined
  // A desktop app keeping its own library has one version, the app's.
  if (u.server && u.install !== 'app' && newer(u.latest, u.server)) {
    const title = `Atrilo ${u.latest} is available`
    if (u.install === 'docker') out.push({ title, how: 'On the server, run git pull, then docker compose up -d --build.' })
    else if (u.install === 'package') out.push({ title, how: 'On the server, update with your package manager.' })
    else out.push({ title, how: 'Install the new version on the server.', action: download })
  }
  if (shell && newer(u.latest, shell.version)) {
    const title = `Atrilo ${u.latest} is ready for this ${shell.mac ? 'Mac' : 'computer'}`
    const stays = 'Your books and settings stay.'
    if (!shell.updates) out.push({ title, how: stays, action: download })
    else out.push({ title, how: shell.mac ? stays : `Atrilo restarts when it is done. ${stays}`, action: { label: 'Update', href: 'atrilo://update' } })
  }
  return out
}
