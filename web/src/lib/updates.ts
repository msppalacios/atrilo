// What is newer than what is running: what holds the library, or the desktop app
// showing it.
import { app } from './app.svelte'
import { computer, place } from './place'
import { hosting, shell } from './shell'
import type { Updates } from './types'

export function newer(latest: string, current: string) {
  const [a, b] = [latest, current].map((v) => v.split('.').map(Number))
  if (a.length !== 3 || b.length !== 3) return false
  const i = a.findIndex((n, j) => n !== b[j])
  return i >= 0 && a[i] > b[i]
}

/** yours: something this person can do here, so worth a mark in Settings. */
export type Notice = { title: string; how: string; yours: boolean; action?: { label: string; href: string } }

export function notices(u: Updates): Notice[] {
  const out: Notice[] = []
  const download = u.page ? { label: 'Download', href: u.page } : undefined
  const owner = !!app.user?.owner
  // The app showing its own library has one version, the app's, told below.
  if (!hosting && newer(u.latest, app.version)) {
    const title = `Atrilo ${u.latest} is available`
    if (computer()) out.push({ title, yours: owner, how: owner ? `Update Atrilo on the ${place()}.` : `The owner can update Atrilo on the ${place()}.` })
    else if (!owner) out.push({ title, yours: false, how: 'The owner can update the server.' })
    else if (u.install === 'docker') out.push({ title, yours: true, how: 'On the server, run git pull, then docker compose up -d --build.' })
    else if (u.install === 'package') out.push({ title, yours: true, how: 'On the server, update with your package manager.' })
    else out.push({ title, yours: true, how: 'Install the new version on the server.', action: download })
  }
  if (shell && newer(u.latest, shell.version)) {
    const title = `Atrilo ${u.latest} is ready for this ${shell.mac ? 'Mac' : 'computer'}`
    const stays = 'Your books and settings stay.'
    if (!shell.updates) out.push({ title, yours: true, how: stays, action: download })
    else out.push({ title, yours: true, how: shell.mac ? stays : `Atrilo restarts when it is done. ${stays}`, action: { label: 'Update', href: 'atrilo://update' } })
  }
  return out
}
