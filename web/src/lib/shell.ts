// The desktop apps say who they are. Their pages reach the window's top edge,
// so the top of every screen leaves room for the window's buttons.
const found = navigator.userAgent.match(/AtriloApp\/([\d.]+) \((mac|linux)\b/)
// "AtriloUpdates" marks an app that can install its own updates.
export const shell = found ? { version: found[1], mac: found[2] === 'mac', updates: navigator.userAgent.includes('AtriloUpdates'), ways: navigator.userAgent.includes('AtriloWays') } : null
if (shell) document.documentElement.classList.add('desktop-app', shell.mac ? 'on-mac' : 'on-linux')

/** Is this the app showing the library it keeps itself? Only then do its own
 *  controls, the atrilo: links, work. For words, see place.ts. */
export const hosting = !!shell && location.hostname === '127.0.0.1'
