<script lang="ts">
  import type { Snippet } from 'svelte'
  import { post } from '../lib/api'
  import { oops, say } from '../lib/toast.svelte'
  import type { Book } from '../lib/types'

  let { done, children }: { done: (b: Book) => void; children: Snippet<[() => void, boolean]> } = $props()
  let input: HTMLInputElement
  let busy = $state(false)

  async function add() {
    const files = [...(input.files ?? [])]
    input.value = ''
    let last: Book | undefined
    busy = true
    for (const file of files) {
      if (!/\.(epub|pdf)$/i.test(file.name)) {
        say('Atrilo reads EPUB and PDF books.')
        continue
      }
      try {
        last = await post<Book>('/books?name=' + encodeURIComponent(file.name), file)
      } catch (e) {
        oops(e)
      }
    }
    busy = false
    if (last) done(last)
  }
</script>

<input bind:this={input} type="file" accept=".epub,.pdf,application/epub+zip,application/pdf" multiple hidden onchange={add} />
{@render children(() => input.click(), busy)}
