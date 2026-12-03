import { defineStore } from 'pinia'
import { ref } from 'vue'

export type ThemeMode = 'light' | 'dark'

const STORAGE_KEY = 'theme'

function initialTheme(): ThemeMode {
  const saved = localStorage.getItem(STORAGE_KEY)
  if (saved === 'light' || saved === 'dark') return saved
  return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
}

// 主题 store：亮色为 Notion 规范基类，暗色通过 <html class="dark"> 启用 dark: 变体。
export const useThemeStore = defineStore('theme', () => {
  const mode = ref<ThemeMode>(initialTheme())
  apply(mode.value)

  function apply(value: ThemeMode) {
    document.documentElement.classList.toggle('dark', value === 'dark')
  }

  function toggle() {
    mode.value = mode.value === 'dark' ? 'light' : 'dark'
    apply(mode.value)
    localStorage.setItem(STORAGE_KEY, mode.value)
  }

  return { mode, toggle }
})
