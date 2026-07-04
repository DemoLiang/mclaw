import { defineStore } from 'pinia'
import { ref } from 'vue'

export interface User {
  id: number
  username: string
  nickname: string
  avatar: string
  role: string
}

export const useUserStore = defineStore('user', () => {
  const user = ref<User | null>(null)
  const token = ref(localStorage.getItem('access_token') || '')

  function setUser(u: User) {
    user.value = u
  }

  function setToken(t: string) {
    token.value = t
    localStorage.setItem('access_token', t)
  }

  function logout() {
    user.value = null
    token.value = ''
    localStorage.removeItem('access_token')
  }

  return { user, token, setUser, setToken, logout }
})
