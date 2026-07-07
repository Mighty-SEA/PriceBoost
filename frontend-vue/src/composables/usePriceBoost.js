import { ref } from 'vue'
import axios from 'axios'

const API_BASE = window.location.hostname === 'localhost' || window.location.hostname === '127.0.0.1'
  ? 'http://localhost:8080/api'
  : '/api'

// Shared global state refs (singleton pattern for Vue 3 composables)
const products = ref([])
const loading = ref(false)
const error = ref('')

const stats = ref({
  total_products: 0,
  total_shops: 0,
  total_snapshots: 0,
  average_rating: 0
})
const statsLoading = ref(false)

const sessionActive = ref(false)
const lastSessionUpdated = ref('')
const sessionCookies = ref('')
const sessionLoading = ref(false)

const scraperJobStatus = ref({
  status: 'idle',
  keyword: '',
  total: 0,
  current: 0,
  current_name: '',
  logs: [],
  error_message: '',
  updated_at: ''
})
const scraperJobLoading = ref(false)

const keywords = ref([])
const keywordsLoading = ref(false)

// Isolated pending products for Scraper Control Card 2
const pendingProducts = ref([])
const selectedKeywordFilter = ref('')
const pendingLoading = ref(false)

export function usePriceBoost() {

  // Fetch products listing (optional filter by keyword ID)
  const fetchProducts = async (keywordId = null) => {
    loading.value = true
    error.value = ''
    try {
      const url = keywordId ? `${API_BASE}/products?keyword_id=${keywordId}` : `${API_BASE}/products`
      const res = await axios.get(url)
      products.value = res.data.data || []
    } catch (err) {
      console.error('Failed to load products:', err)
      error.value = err.response?.data?.error || 'Gagal memuat produk dari database.'
      products.value = []
    } finally {
      loading.value = false
    }
  }

  // Fetch db stats
  const fetchStats = async () => {
    statsLoading.value = true
    try {
      const res = await axios.get(`${API_BASE}/stats`)
      if (res.data && res.data.data) {
        stats.value = res.data.data
      }
    } catch (err) {
      console.error('Failed to load stats:', err)
    } finally {
      statsLoading.value = false
    }
  }

  // Check Tokopedia session cookie status
  const checkSessionStatus = async () => {
    sessionLoading.value = true
    try {
      const res = await axios.get(`${API_BASE}/session`)
      sessionActive.value = res.data.has_session
      if (res.data.has_session) {
        lastSessionUpdated.value = res.data.updated_at
        sessionCookies.value = res.data.cookies || ''
      } else {
        sessionCookies.value = ''
      }
    } catch (err) {
      console.error('Failed to check session status:', err)
    } finally {
      sessionLoading.value = false
    }
  }

  // Fetch active background scraper status and logs
  const fetchScraperStatus = async () => {
    scraperJobLoading.value = true
    try {
      const res = await axios.get(`${API_BASE}/scrape/status`)
      if (res.data && res.data.data) {
        scraperJobStatus.value = res.data.data
      }
    } catch (err) {
      console.error('Failed to fetch background scraper status:', err)
    } finally {
      scraperJobLoading.value = false
    }
  }

  // Fetch all keywords and their detailed progress
  const fetchKeywords = async () => {
    keywordsLoading.value = true
    try {
      const res = await axios.get(`${API_BASE}/scrape/keywords`)
      keywords.value = res.data.data || []
    } catch (err) {
      console.error('Failed to load keywords progress:', err)
    } finally {
      keywordsLoading.value = false
    }
  }

  // Fetch isolated pending products list (for Scraper Control Card 2)
  const fetchPendingProducts = async () => {
    pendingLoading.value = true
    try {
      const url = selectedKeywordFilter.value 
        ? `${API_BASE}/products?keyword_id=${selectedKeywordFilter.value}` 
        : `${API_BASE}/products`
      const res = await axios.get(url)
      pendingProducts.value = (res.data.data || []).filter(p => !p.has_detail)
    } catch (err) {
      console.error('Failed to load pending products:', err)
    } finally {
      pendingLoading.value = false
    }
  }

  // Helper formatting functions
  const formatPrice = (val) => {
    if (val === undefined || val === null) return '0'
    return val.toLocaleString('id-ID')
  }

  const formatDate = (dateStr) => {
    if (!dateStr) return '-'
    const d = new Date(dateStr)
    return d.toLocaleDateString('id-ID', { year: 'numeric', month: 'short', day: 'numeric' })
  }

  return {
    // Shared API States
    products,
    loading,
    error,
    stats,
    statsLoading,
    sessionActive,
    lastSessionUpdated,
    sessionCookies,
    sessionLoading,
    scraperJobStatus,
    scraperJobLoading,
    keywords,
    keywordsLoading,
    pendingProducts,
    selectedKeywordFilter,
    pendingLoading,
    
    // Shared Actions
    fetchProducts,
    fetchStats,
    checkSessionStatus,
    fetchScraperStatus,
    fetchKeywords,
    fetchPendingProducts,
    
    // Formatting Helpers
    formatPrice,
    formatDate,
    API_BASE
  }
}
