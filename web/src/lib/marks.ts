// The colors of highlights, by the names the server keeps.
import { app } from './app.svelte'

export const inks = [
  { id: 'yellow', name: 'Yellow', color: '#ffcf6b' },
  { id: 'green', name: 'Green', color: '#9ddb8b' },
  { id: 'blue', name: 'Blue', color: '#84bcff' },
  { id: 'pink', name: 'Pink', color: '#ff9cc4' },
  { id: 'purple', name: 'Purple', color: '#c2a5ff' },
]
export const markOf = (id?: string) => (inks.find((m) => m.id === id) ?? inks[0]).color
/** The color used last, for a highlight made without choosing one. */
export const lastMark = () => app.settings.mark ?? 'yellow'
