// The clipboard API only exists on https, and servers are often plain http.
export async function copy(text: string): Promise<boolean> {
  if (navigator.clipboard) return navigator.clipboard.writeText(text).then(() => true, () => false)
  const box = document.createElement('textarea')
  box.value = text
  box.style.position = 'fixed'
  box.style.opacity = '0'
  // Inside an open dialog, or the box cannot be selected.
  const home = document.querySelector('dialog[open]') ?? document.body
  home.append(box)
  box.select()
  const done = document.execCommand('copy')
  box.remove()
  return done
}
