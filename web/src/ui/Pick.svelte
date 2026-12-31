<script lang="ts">
  // One of a list: the choice made, and a menu of the others that opens from it.
  import { Check, ChevronsUpDown, Search } from '@lucide/svelte'
  import Sheet from './Sheet.svelte'

  type Option = { value: string; label: string; /** Options under one heading stand together. */ group?: string }
  let { value, options, label, change, disabled = false, block = false }: { value: string; options: Option[]; label: string; change: (value: string) => void; disabled?: boolean; /** As wide as what it stands in, with its arrows at the end. */ block?: boolean } = $props()

  let open = $state(false)
  let typed = $state('')
  let button = $state<HTMLElement>()
  let chosen = $derived(options.find((o) => o.value === value))
  let long = $derived(options.length > 12)
  let found = $derived(options.filter((o) => o.label.toLowerCase().includes(typed.trim().toLowerCase())))

  function pick(v: string) {
    open = false
    if (v !== value) change(v)
  }
  // A long list opens at what is chosen.
  function here(node: HTMLElement, on: boolean) {
    const list = on && node.closest<HTMLElement>('.body')
    if (list) list.scrollTop = node.offsetTop - list.offsetTop - list.clientHeight / 2
  }
</script>

<button type="button" class="pick" class:block bind:this={button} {disabled} aria-label="{label}: {chosen?.label ?? 'choose one'}" aria-haspopup="dialog" aria-expanded={open} onclick={() => ((typed = ''), (open = true))}>
  <span class="now" class:mut={!chosen}>{chosen?.label ?? (value || 'Choose one')}</span><ChevronsUpDown size={15} />
</button>

{#if open}
  <Sheet close={() => (open = false)} title={label} from={button} typed={long} whole>
    {#if long}
      <label class="find"><Search size={17} /><input type="search" bind:value={typed} placeholder="Search" aria-label="Search" /></label>
    {/if}
    {#each found as o, i (o.value)}
      {#if o.group && o.group !== found[i - 1]?.group}<h3>{o.group}</h3>{/if}
      <button type="button" class="row" aria-pressed={o.value === value} use:here={o.value === value} onclick={() => pick(o.value)}>
        <span class="tick">{#if o.value === value}<Check size={18} />{/if}</span><span class="grow">{o.label}</span>
      </button>
    {:else}
      <p class="empty">Nothing by that name.</p>
    {/each}
  </Sheet>
{/if}

<style>
  .pick {
    display: inline-flex;
    align-items: center;
    gap: 7px;
    max-width: 100%;
    min-height: 40px;
    text-align: left;
  }
  .pick > :global(svg) {
    flex: none;
    color: var(--mut);
  }
  .pick:disabled {
    opacity: 0.5;
  }
  .block {
    display: flex;
    width: 100%;
    justify-content: space-between;
  }
  .now {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .tick {
    flex: none;
    width: 18px;
    height: 18px;
  }
  h3 {
    padding: 12px 14px 4px;
    font-size: var(--t-note);
    font-weight: 500;
    color: var(--mut);
  }
  .find {
    display: flex;
    align-items: center;
    gap: 10px;
    height: 42px;
    margin: 0 4px 6px;
    padding: 0 14px;
    border-radius: 21px;
    background: rgba(255, 255, 255, 0.08);
  }
  .find input {
    flex: 1;
    min-width: 0;
    font-size: var(--t-text);
  }
  .empty {
    padding: 14px;
    color: var(--mut);
  }
</style>
