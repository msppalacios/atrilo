export type User = { id: number; name: string; owner: boolean; mayShare: boolean; photo?: number }
export type Updates = { failed?: string; latest: string; page?: string; server?: string; install?: string }
export type State = { setup: boolean; version: string; host: '' | 'mac' | 'linux'; user?: User }
export type Book = {
  id: number; title: string; author: string; format: string; cover: boolean; changed?: boolean; palette?: string[]
  shelf: 'reading' | 'want' | 'finished'; fiction: boolean; blocks: number; words: number; position: number; opened: number
  recording?: number; of?: number; added: number; finished?: number
}
export type Chapter = { n: number; title: string; first: number; count: number; words: number }
export type FullBook = Book & { chapters: Chapter[]; tracks?: { file: string; start: number }[]; short?: boolean }
/** A paragraph of a chapter in short, and the block of the book it stands for. */
export type Short = { n: number; kind: string; text: string; at: number }
export type Bookmark = { id: number; block: number; text: string; chapter: string; created: number }
export type Block = { n: number; kind: 'p' | 'h' | 'quote' | 'li' | 'img'; text: string; src?: string }
export type Kept = {
  id: number; kind: 'underline' | 'echo' | 'bookmark'; book: number; title: string; author: string; block: number; chapter: string; place: number; text: string; note: string; color?: string; question?: string; created: number; short?: boolean
}
export type Sent = { id: number; from: string; kind: 'underline' | 'echo'; title: string; author: string; text: string; created: number; short?: boolean }
export type Message = { id: number; role: 'user' | 'assistant'; content: string }
export type ChatRow = { book: number; title: string; last: string; created: number }
export type Sound = { id: string; name: string; line: string }
export type Voice = { id: string; name: string; about: string }
export type Named = { id: string; name: string; plan?: 'free' | 'paid'; pick?: boolean }
/** How a model would run on the computer that holds the library. Only the owner is told what that has. */
export type Suits = 'well' | 'slowly' | 'not'
export type Storage = { kept: number; needed: number; voice: Suits; chat: Suits; host?: { cpus: number; memory: number; free: number } }
export type Service = { kind: 'chat' | 'voice'; provider: string; url: string; model: string; hasKey: boolean; shared: boolean; mine: boolean }
export type Provider = { id: string; name: string; chat: boolean; voice: boolean; url: string; keyPage?: string; model?: string; voiceModel?: string; plan: '' | 'free' | 'paid' | 'here'; note?: string }
export type Voices = {
  sounds: Sound[]; builtin: Voice[]; audioProblem: string; builtinProblem: string; installed: Record<string, boolean>
  service?: Service; serviceVoices?: Named[]; serviceProblem?: string; expressive?: boolean
}
export type Mark = { b: number; a?: number; f: number; t: number; s: number; e: number }
export type Settings = Partial<Record<'talking' | 'voice' | 'serviceVoice' | 'useService' | 'sound' | 'soundLevel' | 'size' | 'theme' | 'speed' | 'streaks' | 'short' | 'onboarded' | 'spacing' | 'warnNear' | 'stopAtLimit' | 'turn' | 'goal' | 'mark' | 'hiddenVoices', string>>
/** Characters sent this month, and what each of the person's keys reports it has left. */
export type Usage = {
  sent: { name: string; kind: string; amount: number }[]
  /** The same by day of the month. */
  days?: { day: number; kind: string; amount: number }[]
  plans: { kind: string; provider: string; used: number; limit: number; unit: 'characters' | 'usd'; resets?: number }[]
}
export type Person = { id: number; name: string; about: string; voice: string }
export type Line = { q: number; text: string; who: number }

export type Phone = { step: 'off' | 'starting' | 'signin' | 'allow' | 'opening' | 'ready' | 'error'; link?: string; address?: string; error?: string; /** What opening the address is at, 1 to 3, and when it began, in seconds. */ stage?: number; since?: number }
