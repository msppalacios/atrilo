import '@fontsource-variable/inter'
import '@fontsource-variable/literata'
import '@fontsource-variable/bricolage-grotesque'
import './app.css'
import './lib/shell'
import './lib/keyboard'
import { mount } from 'svelte'
import App from './App.svelte'
import { start } from './lib/offline.svelte'

const root = document.getElementById('app')!
start()
// Takes the place of what index.html shows while this loads.
root.replaceChildren()
mount(App, { target: root })
