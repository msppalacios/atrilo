<script lang="ts">
  import { at } from '../lib/base'

  let { name, size = 44, person }: { name: string; size?: number; person?: { id: number; photo?: number } } = $props()
  const colors = ['#ff8a63', '#7fc4b4', '#d4ee69', '#a9d5f4', '#feb2c4', '#ffcf6b']
  let color = $derived(colors[[...name].reduce((a, c) => a + c.codePointAt(0)!, 0) % colors.length])
</script>

{#if person?.photo}
  <img src={at(`/api/people/${person.id}/photo?v=${person.photo}`)} alt="" width={size} height={size} />
{:else}
  <span class="disp" style="width:{size}px;height:{size}px;border-radius:{size / 2}px;background:{color};font-size:{size * 0.44}px">{[...name][0]?.toUpperCase()}</span>
{/if}

<style>
  img {
    border-radius: 50%;
    flex: none;
  }
  span {
    display: flex;
    align-items: center;
    justify-content: center;
    flex: none;
    color: #0b0b0b;
  }
</style>
