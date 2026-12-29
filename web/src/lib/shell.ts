// The desktop apps say who they are. Their pages reach the window's top edge,
// so the top of every screen leaves room for the window's buttons.
const found = navigator.userAgent.match(/AtriloApp\/([\d.]+) \((mac|linux)\b/)
export const shell = found ? { version: found[1], mac: found[2] === 'mac' } : null
if (shell) document.documentElement.classList.add('desktop-app')
