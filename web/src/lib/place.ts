// Words and options follow what holds the library, whatever shows it.
import { app } from './app.svelte'

/** Is the library kept by a desktop app, on a person's own computer? */
export const computer = () => !!app.host
/** What to call what holds it: 'Mac', 'computer' or 'server'. */
export const place = () => (app.host === 'mac' ? 'Mac' : app.host ? 'computer' : 'server')
