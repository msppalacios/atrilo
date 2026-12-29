/** The path the site is served under, such as "/atrilo", or empty. */
export const base = document.querySelector('meta[name="atrilo-base"]')?.getAttribute('content') ?? ''

/** This app's address for a path of its own. */
export const at = (path: string) => base + path
