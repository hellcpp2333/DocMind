import { defineStore } from 'pinia'
import { ref } from 'vue'

// token 持久化在 localStorage，与参考前端和后端 JWT 中间件约定一致。
export const useAuthStore = defineStore('auth', () => {
  const token = ref<string | null>(localStorage.getItem('token'))

  function setToken(value: string) {
    token.value = value
    localStorage.setItem('token', value)
  }

  function clearToken() {
    token.value = null
    localStorage.removeItem('token')
  }

  const isLoggedIn = () => token.value !== null && token.value !== ''

  return { token, setToken, clearToken, isLoggedIn }
})
