import '@fontsource-variable/inter'
import '@fontsource-variable/literata'
import '@fontsource-variable/bricolage-grotesque'
import './app.css'
import './lib/shell'
import { mount } from 'svelte'
import App from './App.svelte'
import { start } from './lib/offline.svelte'

start()
mount(App, { target: document.getElementById('app')! })
