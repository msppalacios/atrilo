<script lang="ts">
  // Chooses files and puts them in the queue. See lib/adding.
  import type { Snippet } from 'svelte'
  import { add, join, queue } from '../lib/adding.svelte'
  import Sheet from './Sheet.svelte'
  import type { Book } from '../lib/types'

  // done is told of each book. busy and status say how the first is going.
  let { done, children }: { done: (b: Book) => void; children: Snippet<[() => void, boolean, string]> } = $props()
  let input: HTMLInputElement
  let first = $state(0) // the key of the one waited for
  let item = $derived(queue.items.find((i) => i.key === first))
  let busy = $derived(!!item && ['waiting', 'sending', 'adding'].includes(item.state))
  let status = $derived(item?.state === 'adding' ? 'Adding…' : `Uploading ${item?.how ?? ''}`)
  // One recording of a book that is here is asked about at once; of many, in the list.
  let match = $state(false)

  function chosen() {
    const files = [...(input.files ?? [])]
    input.value = ''
    if (!files.length) return
    add(files, (b, m) => {
      done(b)
      if (m && files.length === 1) match = true
    })
    first = queue.items.at(-files.length)!.key
  }
</script>

<input bind:this={input} type="file" accept=".epub,.pdf,.mp3,.m4a,.m4b,.zip,application/epub+zip,application/pdf,audio/mpeg,audio/mp4" multiple hidden onchange={chosen} />
{@render children(() => input.click(), busy, status)}

{#if match && item?.match}
  <Sheet close={() => ((match = false), (item!.match = undefined))} title="This is the audiobook of {item.match.title}" kind="form">
    <p class="mut" style="margin-bottom:18px">Put them together to find the recording with the book.</p>
    <button class="btn" style="width:100%" onclick={() => join(item!)}>Put them together</button>
    <button class="btn g" style="width:100%;margin-top:10px" onclick={() => (item!.match = undefined)}>Keep them separate</button>
  </Sheet>
{/if}
