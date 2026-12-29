export const toast = $state({ text: '', show: false })
let timer: ReturnType<typeof setTimeout>

export function say(text: string, ms = 3600) {
  clearTimeout(timer)
  toast.text = text
  toast.show = true
  timer = setTimeout(() => (toast.show = false), ms)
}

export const oops = (e: unknown) => say(e instanceof Error ? e.message : String(e), 5000)
