import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import request from '../utils/request'

export const useUserStore = defineStore('user', () => {
  const token = ref(localStorage.getItem('token') || '')
  const userInfo = ref(null)

  const isLoggedIn = computed(() => !!token.value)

  const setToken = (newToken) => {
    token.value = newToken
    localStorage.setItem('token', newToken)
  }

  const clearToken = () => {
    token.value = ''
    userInfo.value = null
    localStorage.removeItem('token')
  }

  const login = async (credentials) => {
    const data = await request.post('/auth/login', credentials)
    setToken(data.token)
    userInfo.value = data.user
    return data
  }

  const register = async (credentials) => {
    const data = await request.post('/auth/register', credentials)
    setToken(data.token)
    userInfo.value = data.user
    return data
  }

  const getProfile = async () => {
    const data = await request.get('/user/profile')
    userInfo.value = data
    return data
  }

  const logout = () => {
    clearToken()
  }

  return {
    token,
    userInfo,
    isLoggedIn,
    login,
    register,
    getProfile,
    logout,
    setToken,
    clearToken
  }
})
