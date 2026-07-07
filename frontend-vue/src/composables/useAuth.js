import { ref, computed } from 'vue'
import axios from 'axios'

const API_BASE = window.location.hostname === 'localhost' || window.location.hostname === '127.0.0.1'
  ? 'http://localhost:8080/api'
  : '/api'

// Shared state for global authentication
const token = ref(localStorage.getItem('token') || null)
const username = ref(localStorage.getItem('username') || '')
const role = ref(localStorage.getItem('role') || '')
const authError = ref('')
const authLoading = ref(false)

// Set initial axios auth header if token exists
if (token.value) {
  axios.defaults.headers.common['Authorization'] = `Bearer ${token.value}`
}

// Global response interceptor to handle 401 Unauthorized (automatic logout)
axios.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response && error.response.status === 401) {
      token.value = null
      username.value = ''
      role.value = ''
      localStorage.removeItem('token')
      localStorage.removeItem('username')
      localStorage.removeItem('role')
      delete axios.defaults.headers.common['Authorization']
    }
    return Promise.reject(error)
  }
)

export function useAuth() {
  const login = async (userVal, passwordVal) => {
    authLoading.value = true
    authError.value = ''
    try {
      const res = await axios.post(`${API_BASE}/auth/login`, {
        username: userVal,
        password: passwordVal
      })
      
      token.value = res.data.token
      username.value = res.data.username
      role.value = res.data.role

      localStorage.setItem('token', res.data.token)
      localStorage.setItem('username', res.data.username)
      localStorage.setItem('role', res.data.role)

      // Set global axios auth header
      axios.defaults.headers.common['Authorization'] = `Bearer ${res.data.token}`
      return true
    } catch (err) {
      console.error('Login failed:', err)
      authError.value = err.response?.data?.error || 'Gagal terhubung ke server autentikasi.'
      return false
    } finally {
      authLoading.value = false
    }
  }

  const logout = () => {
    token.value = null
    username.value = ''
    role.value = ''
    authError.value = ''

    localStorage.removeItem('token')
    localStorage.removeItem('username')
    localStorage.removeItem('role')

    // Remove global axios header
    delete axios.defaults.headers.common['Authorization']
  }

  const isAuthenticated = computed(() => !!token.value)
  const isSuperAdmin = computed(() => role.value === 'super_admin')
  const isAdmin = computed(() => role.value === 'admin')
  const isUser = computed(() => role.value === 'user')
  const canManageUsers = computed(() => role.value === 'super_admin' || role.value === 'admin')

  return {
    token,
    username,
    role,
    authError,
    authLoading,
    login,
    logout,
    isAuthenticated,
    isSuperAdmin,
    isAdmin,
    isUser,
    canManageUsers,
    API_BASE
  }
}
