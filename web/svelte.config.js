import { vitePreprocess } from '@sveltejs/vite-plugin-svelte'

export default {
  preprocess: vitePreprocess(),
  // class: and use: still work; the newer forms can come with their own change.
  onwarn: (warning, handler) => {
    if (!['class_directive_deprecated', 'action_deprecated'].includes(warning.code)) handler(warning)
  },
}
