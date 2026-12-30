// What is written over a cover's light has to be readable, whatever the cover.
// The light is measured where the words are. The ink that needs the least help
// is chosen, and the whole light is held back only as far as that ink needs.

/** The two inks, as they are written. */
export const INK = { light: '#f1efeb', dark: '#1c1710' }

// WCAG asks 4.5 to 1 for text. The little over it covers the light's drift.
const RATIO = 4.7

const lin = (c: number) => (c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4)
const lum = (r: number, g: number, b: number) => 0.2126 * lin(r) + 0.7152 * lin(g) + 0.0722 * lin(b)
const of = (hex: string) => lum(...([1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16) / 255) as [number, number, number]))

const DARKEST_UNDER_LIGHT = (of(INK.light) + 0.05) / RATIO - 0.05
const LIGHTEST_UNDER_DARK = (of(INK.dark) + 0.05) * RATIO - 0.05

export type Veil = { dark: boolean; veil: number }

/** A running measure: feed it the pixels under the words, then ask. */
export function measure() {
  // How much veil each ink needs: black under light ink, white under dark.
  const need = [0, 0]
  const fits = (p: Uint8ClampedArray, i: number, ink: 0 | 1, a: number) => {
    const at = (k: number) => (p[i + k] / 255) * (1 - a) + ink * a
    const l = lum(at(0), at(1), at(2))
    return ink ? l >= LIGHTEST_UNDER_DARK : l <= DARKEST_UNDER_LIGHT
  }
  return {
    add(pixels: Uint8ClampedArray) {
      for (let i = 0; i < pixels.length; i += 4)
        for (const ink of [0, 1] as const) {
          if (fits(pixels, i, ink, need[ink])) continue
          let low = need[ink]
          let high = 1
          for (let n = 0; n < 8; n++) {
            const mid = (low + high) / 2
            if (fits(pixels, i, ink, mid)) high = mid
            else low = mid
          }
          need[ink] = high
        }
    },
    // Dark ink means a white veil. White text is kept unless dark is plainly easier.
    result: (): Veil => (need[1] + 0.02 < need[0] ? { dark: true, veil: need[1] } : { dark: false, veil: need[0] }),
  }
}

/** Where the words stand inside `host`, leaving out those on a ground of their own. */
export function words(host: Element, but: Element): DOMRect[] {
  const found: DOMRect[] = []
  const walk = document.createTreeWalker(host, NodeFilter.SHOW_TEXT)
  const range = document.createRange()
  const grounded = (el: Element | null): boolean =>
    !!el && el !== host && (Number(getComputedStyle(el).backgroundColor.match(/[\d.]+/g)?.[3] ?? 1) > 0.5 || grounded(el.parentElement))
  for (let node = walk.nextNode(); node; node = walk.nextNode()) {
    if (!node.textContent?.trim() || but.contains(node) || grounded(node.parentElement)) continue
    range.selectNodeContents(node)
    found.push(...range.getClientRects())
  }
  return found
}
