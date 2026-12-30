// How far apart the lines of a page are.
export const spacings = [
  { id: 'close', name: 'Close lines', height: 1.45 },
  { id: 'normal', name: 'Normal lines', height: 1.65 },
  { id: 'open', name: 'Open lines', height: 1.95 },
]
export const spacing = (id?: string) => spacings.find((s) => s.id === id) ?? spacings[1]

// The page's colors, as the reader draws them.
export const looks = [
  { id: 'night', name: 'Night', page: '#000', ink: '#f1efeb' },
  { id: 'paper', name: 'Paper', page: '#f7f5f1', ink: '#181715' },
  { id: 'sand', name: 'Sand', page: '#ece0c6', ink: '#33291c' },
  { id: 'dusk', name: 'Dusk', page: '#25262b', ink: '#c9c9cf' },
  { id: 'clear', name: 'Clear', page: '#fff', ink: '#000' },
  { id: 'strong', name: 'Strong', page: '#fff', ink: '#000' },
]
