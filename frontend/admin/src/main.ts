import { createApp } from 'vue'
import { createPinia } from 'pinia'
import './style.css'
import App from './App.vue'
import router from './router'
import i18n from './i18n'

const ACCENTS = new Set(['jade', 'indigo', 'clay', 'amber'])

// 首屏前先把纸墨外观写到根节点，避免刷新时先闪白再切暗色。
const bootAppearance = () => {
  if (typeof window === 'undefined') return
  const root = document.documentElement
  const savedTheme = localStorage.getItem('admin_theme')
  const prefersDark = window.matchMedia?.('(prefers-color-scheme: dark)').matches
  const theme = savedTheme === 'light' || savedTheme === 'dark'
    ? savedTheme
    : (prefersDark ? 'dark' : 'light')
  const savedAccent = localStorage.getItem('admin_accent') || 'jade'
  const accent = ACCENTS.has(savedAccent) ? savedAccent : 'jade'

  root.dataset.mode = theme
  root.dataset.accent = accent
  root.classList.toggle('dark', theme === 'dark')
}

bootAppearance()

const app = createApp(App)
app.use(createPinia())
app.use(router)
app.use(i18n)
app.mount('#app')
