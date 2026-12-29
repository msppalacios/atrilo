<script lang="ts">
  // The mark of each provider, as its owner draws it (@lobehub/icons-static-svg, MIT).
  import { AudioLines, MessageCircle, Plug } from '@lucide/svelte'
  import anthropic from '@lobehub/icons-static-svg/icons/anthropic.svg?raw'
  import google from '@lobehub/icons-static-svg/icons/aistudio.svg?raw'
  import cloudflare from '@lobehub/icons-static-svg/icons/cloudflare.svg?raw'
  import elevenlabs from '@lobehub/icons-static-svg/icons/elevenlabs.svg?raw'
  import groq from '@lobehub/icons-static-svg/icons/groq.svg?raw'
  import lmstudio from '@lobehub/icons-static-svg/icons/lmstudio.svg?raw'
  import ollama from '@lobehub/icons-static-svg/icons/ollama.svg?raw'
  import openai from '@lobehub/icons-static-svg/icons/openai.svg?raw'
  import openrouter from '@lobehub/icons-static-svg/icons/openrouter.svg?raw'

  let { id, size = 22 }: { id: string; size?: number } = $props()
  const marks: Record<string, string> = { anthropic, google, cloudflare, elevenlabs, groq, lmstudio, ollama, openai, openrouter }
</script>

<span style="font-size:{size}px;width:{size}px" aria-hidden="true">
  {#if marks[id]}<!-- eslint-disable-next-line svelte/no-at-html-tags -- files from the pinned package -->{@html marks[id]}
  {:else if id === 'chat'}<MessageCircle {size} />
  {:else if id === 'voice'}<AudioLines {size} />
  {:else}<Plug {size} />{/if}
</span>

<style>
  span {
    display: inline-flex;
    flex: none;
    justify-content: center;
  }
</style>
