import { defineStore } from 'pinia'
import api from '@/utils/api'

export const useAuthStore = defineStore('auth', {
  state: () => ({
    token: localStorage.getItem('token') || '',
    user: JSON.parse(localStorage.getItem('user') || 'null'),
    currentTenant: localStorage.getItem('currentTenant') || ''
  }),

  getters: {
    isAuthenticated: (state) => !!state.token,
    userRoles: (state) => state.user?.roles || [],
    tenantId: (state) => state.currentTenant || state.user?.tenantId
  },

  actions: {
    async login(credentials) {
      try {
        const response = await api.post('/auth/login', credentials)
        const { token, user } = response.data
        
        this.token = token
        this.user = user
        this.currentTenant = user.tenantId
        
        localStorage.setItem('token', token)
        localStorage.setItem('user', JSON.stringify(user))
        localStorage.setItem('currentTenant', user.tenantId)
        
        return { success: true }
      } catch (error) {
        return { success: false, message: error.response?.data?.message || '登录失败' }
      }
    },

    logout() {
      this.token = ''
      this.user = null
      this.currentTenant = ''
      
      localStorage.removeItem('token')
      localStorage.removeItem('user')
      localStorage.removeItem('currentTenant')
    },

    hasRole(roles) {
      if (!Array.isArray(roles)) roles = [roles]
      return roles.some(role => this.userRoles.includes(role))
    },

    switchTenant(tenantId) {
      this.currentTenant = tenantId
      localStorage.setItem('currentTenant', tenantId)
    }
  }
}) 