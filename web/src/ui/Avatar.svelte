<script lang="ts">
  import { colorOf, photoOf } from '../lib/face'

  let { name, size = 44, person }: { name: string; size?: number; person?: { id: number; photo?: number } } = $props()
  let color = $derived(colorOf(name))
</script>

{#if person?.photo}
  <img src={photoOf({ id: person.id, photo: person.photo })} alt="" width={size} height={size} />
{:else}
  <span class="disp" style="width:{size}px;height:{size}px;border-radius:{size / 2}px;background:{color};font-size:{size * 0.44}px">{[...name][0]?.toUpperCase()}</span>
{/if}

<style>
  img {
    border-radius: 50%;
    flex: none;
    object-fit: cover;
  }
  span {
    display: flex;
    align-items: center;
    justify-content: center;
    flex: none;
    color: #0b0b0b;
  }
</style>
