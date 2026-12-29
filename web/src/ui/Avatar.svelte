<script lang="ts">
  let { name, size = 44 }: { name: string; size?: number } = $props()
  const colors = ['#ff8a63', '#7fc4b4', '#d4ee69', '#a9d5f4', '#feb2c4', '#ffcf6b']
  let color = $derived(colors[[...name].reduce((a, c) => a + c.codePointAt(0)!, 0) % colors.length])
</script>

<span class="disp" style="width:{size}px;height:{size}px;border-radius:{size / 2}px;background:{color};font-size:{size * 0.44}px">{[...name][0]?.toUpperCase()}</span>

<style>
  span {
    display: flex;
    align-items: center;
    justify-content: center;
    flex: none;
    color: #0b0b0b;
  }
</style>
