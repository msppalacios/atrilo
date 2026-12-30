// Whether the window has room for the desktop layout.
const media = matchMedia('(min-width: 900px)')
export const screen = $state({ wide: media.matches })
media.addEventListener('change', () => (screen.wide = media.matches))
