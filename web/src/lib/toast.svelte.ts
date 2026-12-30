type Action = { label: string; run: () => void }
export const toast = $state<{ text: string; show: boolean; action?: Action }>({ text: '', show: false })
let timer: ReturnType<typeof setTimeout>

export function say(text: string, ms = 3600, action?: Action) {
  clearTimeout(timer)
  toast.text = text
  toast.action = action
  toast.show = true
  timer = setTimeout(() => (toast.show = false), ms)
}

export const oops = (e: unknown) => say(e instanceof Error ? e.message : String(e), 5000)
