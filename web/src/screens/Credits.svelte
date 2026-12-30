<script lang="ts">
  import Head from '../ui/Head.svelte'

  // Keep in step with server/internal/audio/sounds/CREDITS.md.
  const cc0 = 'https://creativecommons.org/publicdomain/zero/1.0/'
  const by = 'https://creativecommons.org/licenses/by/4.0/'
  const sounds = [
    ['Shore', 'Beach atmos gentle waves up close', 'jedg', 'https://freesound.org/people/jedg/sounds/505813/', 'CC0', cc0],
    ['Shore', 'Busy gentle waves', 'jackmichaelking', 'https://freesound.org/people/jackmichaelking/sounds/610326/', 'CC0', cc0],
    ['Rain', 'rain medium on group with leaves', 'kyles', 'https://freesound.org/people/kyles/sounds/451154/', 'CC0', cc0],
    ['Rain', 'rain on veranda roof and window glass', '1888software', 'https://freesound.org/people/1888software/sounds/554576/', 'CC0', cc0],
    ['Drift', 'Featherlight', 'Lee Rosevere', 'https://leerosevere.bandcamp.com/album/music-for-podcasts', 'CC BY 4.0', by],
    ['Hush', 'I Am Running a Marathon…', 'Chris Zabriskie', 'https://chriszabriskie.com/honor/', 'CC BY 4.0', by],
    ['Lamplight', 'The Sun Is Scheduled to Come Out Tomorrow', 'Chris Zabriskie', 'https://chriszabriskie.com/honor/', 'CC BY 4.0', by],
  ]
</script>

<main class="page plain">
  <Head title="Credits" fallback="/settings" />
  {#each sounds as [name, track, artist, url, license, terms] (url + track)}
    <div class="row">
      <span class="grow"><a href={url} target="_blank" rel="noreferrer noopener">{track}</a> by {artist}<br /><small class="mut">{name}, <a href={terms} target="_blank" rel="noreferrer noopener">{license}</a></small></span>
    </div>
  {/each}
  <p class="mut" style="margin-top:20px">Each sound is one loop: trimmed, leveled and crossfaded end to start.</p>
  <p class="mut" style="margin-top:20px">The built-in voice is <a href="https://huggingface.co/hexgrad/Kokoro-82M" target="_blank" rel="noreferrer noopener">Kokoro</a> (Apache 2.0). Chat finds passages with <a href="https://huggingface.co/Snowflake/snowflake-arctic-embed-xs" target="_blank" rel="noreferrer noopener">Arctic Embed</a> (Apache 2.0).</p>
  <p class="mut" style="margin-top:20px">Icons are by <a href="https://lucide.dev" target="_blank" rel="noreferrer noopener">Lucide</a> (ISC) and <a href="https://github.com/lobehub/lobe-icons" target="_blank" rel="noreferrer noopener">Lobe Icons</a> (MIT). The marks of model services belong to their owners.</p>
</main>
