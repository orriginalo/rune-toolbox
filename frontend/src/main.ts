import { createApp } from 'vue'
import '@wailsio/runtime'
import '@fontsource/ibm-plex-sans/latin-400.css'
import '@fontsource/ibm-plex-sans/latin-500.css'
import '@fontsource/ibm-plex-sans/latin-600.css'
import '@fontsource/ibm-plex-sans/cyrillic-400.css'
import '@fontsource/ibm-plex-sans/cyrillic-500.css'
import '@fontsource/ibm-plex-sans/cyrillic-600.css'
import '@fontsource/jetbrains-mono/latin-400.css'
import '@fontsource/jetbrains-mono/cyrillic-400.css'
import './style.css'
import App from './App.vue'
import OverlayRoot from './overlay/OverlayRoot.vue'
import './overlay/overlay.css'

const surface = new URLSearchParams(location.search).get('surface')
if (surface === 'overlay' || surface === 'pinned') document.documentElement.classList.add('overlay-surface')
createApp(surface === 'overlay' || surface === 'pinned' ? OverlayRoot : App).mount('#app')
