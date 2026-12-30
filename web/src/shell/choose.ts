// The first screen of the Mac and Linux apps: where the books are. It is one
// self-contained page, because there is no server yet to load it from. The apps
// act on the atrilo: links it opens.
import { mount, unmount } from 'svelte'
import { light, mix } from '../lib/light'
import Opening from '../ui/Opening.svelte'
import Tour from '../ui/Tour.svelte'

const MOBY = ['#032234', '#163c53', '#fe8a60', '#ffbe9e']
const ROSE = ['#1b1036', '#46245f', '#d9628f', '#ffb3b0']

const canvas = document.querySelector('canvas')!
const still = matchMedia('(prefers-reduced-motion: reduce)').matches

function draw(seconds: number) {
  const turn = (2 * Math.PI * seconds) / 16
  const m = 0.85 * (0.5 - 0.5 * Math.cos(turn))
  return light(canvas, {
    pal: MOBY.map((c, i) => mix(c, ROSE[i], m)),
    seed: 1,
    t: 2 + 4.5 * Math.sin(turn),
    live: still ? 0 : 1,
    mv: [1.3 * Math.cos(turn), 1.3 * Math.sin(turn)],
    shp: [-0.05, 0.9, 1, 0.26],
    dim: 0.66,
    px: 1.6,
  })
}

function size() {
  canvas.width = canvas.clientWidth
  canvas.height = canvas.clientHeight
  draw(0)
}
addEventListener('resize', size)
size()
if (!still) {
  const start = performance.now()
  let last = 0
  const loop = (now: number) => {
    requestAnimationFrame(loop)
    if (now - last < 40) return
    last = now
    draw((now - start) / 1000)
  }
  requestAnimationFrame(loop)
}

const show = (id: string) => {
  for (const s of document.querySelectorAll('section')) s.hidden = s.id !== id
  document.querySelector<HTMLInputElement>(`#${id} input[type=url]`)?.focus()
}
for (const b of document.querySelectorAll<HTMLElement>('[data-show]')) b.addEventListener('click', () => show(b.dataset.show!))

document.querySelector('#server form')!.addEventListener('submit', (e) => {
  e.preventDefault()
  let address = document.querySelector<HTMLInputElement>('#address')!.value.trim()
  const problem = document.querySelector('#problem')!
  // Without a scheme: a name is a proxy with https, an address or a port is the server itself.
  if (!/^https?:\/\//.test(address)) {
    const plain = /^(\[|[\d.]+($|[:/])|[^/]+:\d+|localhost)/.test(address)
    address = (plain ? 'http://' : 'https://') + address
  }
  let url: URL
  try {
    url = new URL(address)
  } catch {
    problem.textContent = 'That address does not look right.'
    return
  }
  problem.textContent = ''
  location.href = 'atrilo://server?url=' + encodeURIComponent(url.origin + url.pathname.replace(/\/+$/, ''))
})

// A phone is added later, from the app.
// Starting takes a moment, so say so, once.
const here = document.querySelector<HTMLButtonElement>('#here')!
here.addEventListener('click', () => {
  here.disabled = true
  here.querySelector('.sub')!.textContent = 'Starting…'
  location.href = 'atrilo://local?phone=0'
})

// The greeting and the tour come first, once: the app says when this is its
// first start.
const opening = document.querySelector<HTMLElement>('#opening')!
function leave(then: () => void) {
  opening.classList.add('leaving')
  setTimeout(then, 450)
}
if (document.body.hasAttribute('data-first')) {
  const greeting = mount(Opening, {
    target: opening,
    props: {
      onstart: () =>
        leave(() => {
          unmount(greeting)
          opening.classList.replace('leaving', 'touring')
          const tour = mount(Tour, {
            target: opening,
            props: {
              done: () =>
                leave(() => {
                  unmount(tour)
                  opening.remove()
                }),
            },
          })
        }),
    },
  })
} else opening.remove()
