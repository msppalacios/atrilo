/** Minutes a day someone can aim for. */
export const GOALS = [5, 10, 15, 20, 30, 45, 60, 90, 120]

/** The date `back` days ago, as the server writes days. */
export function dayKey(back: number) {
  const d = new Date(Date.now() - back * 86400000)
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

/** Days read in the run that reaches today; one day off in each week is allowed. */
export function run(read: Set<string>) {
  let count = 0
  let off = -7
  for (let i = 0; i < 400; i++) {
    if (read.has(dayKey(i))) count++
    else if (i === 0) continue // today is not over
    else if (i - off >= 7) off = i
    else break
  }
  return count
}
