import { createApp } from 'vue'
import App from './App.vue'
import router from './router'
import './styles/admin-forms.css'

const app = createApp(App)

// Global error boundary: log uncaught errors from components (render, lifecycle
// hooks, watchers) instead of letting them silently freeze the page. This is
// the single seam where an error tracker (e.g. Sentry) would be wired in.
app.config.errorHandler = (err, _instance, info) => {
  console.error('[vue error]', info, err)
}

// Also catch errors outside Vue's reactivity (async handlers, timers).
window.addEventListener('unhandledrejection', (e) => {
  console.error('[unhandled rejection]', e.reason)
})

app.use(router)
app.mount('#app')
