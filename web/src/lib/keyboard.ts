// Keeps the page still while a phone's keyboard is up, as an app does: only what
// is typed into moves, to stand above the keys. See --kb in app.css.
const view = window.visualViewport
const iPhone = CSS.supports('-webkit-touch-callout', 'none')
const typed = (e: EventTarget | null): e is HTMLElement => e instanceof HTMLTextAreaElement || (e instanceof HTMLInputElement && !/^(range|checkbox|radio|file|button|submit|color)$/.test(e.type))

if (view && matchMedia('(pointer: coarse)').matches) {
  const root = document.documentElement
  let was = false
  const fit = () => {
    const covered = Math.round(innerHeight - view.height - view.offsetTop)
    // Zoomed in, the view is small for another reason. Less than this is the
    // browser's own bar.
    const up = view.scale < 1.05 && covered > 100
    root.style.setProperty('--kb', up ? `${covered}px` : '0px')
    root.classList.toggle('typing', up)
    if (up && !was) requestAnimationFrame(() => clear(document.activeElement))
    was = up
  }
  view.addEventListener('resize', fit)
  view.addEventListener('scroll', fit)

  // A field that is part of a page or a form, and now under the keys, is brought up.
  const clear = (field: Element | null) => {
    if (!typed(field)) return
    const box = field.getBoundingClientRect()
    if (box.bottom > view.height - 12) field.scrollIntoView({ block: 'center', behavior: 'smooth' })
  }

  // Safari moves the whole page to show a field it thinks the keyboard will
  // cover. For the moment of the focus the field says it is above the screen, so
  // the page is left where it is.
  if (iPhone) {
    let aside: HTMLElement | null = null
    const still = (field: HTMLElement) => {
      if (aside === field) return
      const before = field.style.transform
      aside = field
      field.style.transform = 'translateY(-2000px)'
      requestAnimationFrame(() => {
        field.style.transform = before
        aside = null
      })
    }
    addEventListener('focus', (e) => typed(e.target) && still(e.target), true)
    // A tap is answered here, before Safari has looked where the field is.
    let from: Touch | null = null
    addEventListener('touchstart', (e) => (from = e.touches.length === 1 ? e.touches[0] : null), { capture: true, passive: true })
    addEventListener(
      'touchend',
      (e) => {
        const field = e.target
        const to = e.changedTouches[0]
        if (!from || !typed(field) || field === document.activeElement || Math.hypot(to.clientX - from.clientX, to.clientY - from.clientY) > 10) return
        e.preventDefault()
        still(field)
        field.focus()
      },
      { capture: true, passive: false },
    )
  }
}
