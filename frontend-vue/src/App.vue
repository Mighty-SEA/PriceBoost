<template>
  <!-- 1. Guest Mode: Show Login Screen -->
  <LoginView v-if="!isAuthenticated" :theme="theme" @toggle-theme="toggleTheme" />

  <!-- 2. Authenticated Mode: Show Dashboard Container -->
  <div v-else class="app-container">
    <!-- Mobile Top Bar Header (Visible only on mobile devices <= 768px) -->
    <header class="mobile-header">
      <button class="hamburger-btn" @click="isMobileMenuOpen = !isMobileMenuOpen" aria-label="Toggle Menu">
        <svg xmlns="http://www.w3.org/2000/svg" width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
          <line x1="3" y1="12" x2="21" y2="12"></line>
          <line x1="3" y1="6" x2="21" y2="6"></line>
          <line x1="3" y1="18" x2="21" y2="18"></line>
        </svg>
      </button>
      <div class="mobile-brand">
        <svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="var(--color-accent)" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round">
          <path d="M12 2L2 7l10 5 10-5-10-5zM2 17l10 5 10-5M2 12l10 5 10-5"/>
        </svg>
        <span>PriceBoost</span>
      </div>
      <div style="width: 22px;"></div> <!-- Empty spacer to perfectly center logo on mobile -->
    </header>

    <!-- Sidebar Overlay Drawer Closer (Visible only in mobile drawer state) -->
    <div v-if="isMobileMenuOpen" class="sidebar-overlay" @click="isMobileMenuOpen = false"></div>

    <!-- Sidebar Navigation -->
    <aside :class="['sidebar', isSidebarCollapsed ? 'collapsed' : '', isMobileMenuOpen ? 'mobile-open' : '']">
      <!-- Floating Sidebar Toggle Collapse Button -->
      <button 
        class="sidebar-toggle-floating" 
        @click="toggleSidebar"
        :title="isSidebarCollapsed ? 'Perluas Menu' : 'Ciutkan Menu'"
      >
        <svg v-if="isSidebarCollapsed" xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round">
          <polyline points="9 18 15 12 9 6"></polyline>
        </svg>
        <svg v-else xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round">
          <polyline points="15 18 9 12 15 6"></polyline>
        </svg>
      </button>

      <!-- Premium Logo Mark -->
      <div class="sidebar-logo">
        <svg xmlns="http://www.w3.org/2000/svg" width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="var(--color-accent)" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" style="filter: drop-shadow(0 0 5px var(--color-accent-glow)); flex-shrink: 0;">
          <path d="M12 2L2 7l10 5 10-5-10-5zM2 17l10 5 10-5M2 12l10 5 10-5"/>
        </svg>
        <span>PriceBoost</span>
      </div>

      <!-- Icon-Based Navigation Menu -->
      <ul class="sidebar-menu">
        <!-- 1. Dashboard Overview -->
        <li 
          :class="['menu-item', activeTab === 'dashboard' ? 'active' : '']"
          @click="setTab('dashboard')"
          :title="isSidebarCollapsed ? 'Dashboard' : ''"
        >
          <svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="menu-icon">
            <rect x="3" y="3" width="7" height="7"></rect>
            <rect x="14" y="3" width="7" height="7"></rect>
            <rect x="14" y="14" width="7" height="7"></rect>
            <rect x="3" y="14" width="7" height="7"></rect>
          </svg>
          <span>Dashboard</span>
        </li>

        <!-- 3. Scraper Control -->
        <li 
          :class="['menu-item', activeTab === 'scraper' ? 'active' : '']"
          @click="setTab('scraper')"
          :title="isSidebarCollapsed ? 'Kontrol Scraper' : ''"
        >
          <svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="menu-icon">
            <path d="M21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16z"></path>
            <polyline points="3.27 6.96 12 12.01 20.73 6.96"></polyline>
            <line x1="12" y1="22.08" x2="12" y2="12"></line>
          </svg>
          <span>Kontrol Scraper</span>
        </li>

        <!-- 5. AI Recommendations -->
        <li 
          :class="['menu-item', activeTab === 'recommendations' ? 'active' : '']"
          @click="setTab('recommendations')"
          :title="isSidebarCollapsed ? 'Rekomendasi AI' : ''"
        >
          <svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="menu-icon">
            <path d="m15 4 5 5"></path>
            <path d="m3 20 12-12"></path>
            <path d="m20.5 2.5-1.5 1.5"></path>
            <path d="m22 4-1.5 1.5"></path>
            <path d="m19 1-1.5 1.5"></path>
            <path d="M21.5 7.5 20 9"></path>
            <path d="M22 9l-1.5 1.5"></path>
            <path d="M19 6l-1.5 1.5"></path>
            <path d="M16 3l-1.5 1.5"></path>
            <path d="M14 1.5 12.5 3"></path>
            <path d="M14.5 4.5 13 6"></path>
          </svg>
          <span>Rekomendasi AI</span>
        </li>

        <!-- 6. User Management (Only for Super Admin & Admin) -->
        <li 
          v-if="canManageUsers"
          :class="['menu-item', activeTab === 'users' ? 'active' : '']"
          @click="setTab('users')"
          :title="isSidebarCollapsed ? 'Manajemen User' : ''"
        >
          <svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="menu-icon">
            <path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"></path>
            <circle cx="9" cy="7" r="4"></circle>
            <path d="M23 21v-2a4 4 0 0 0-3-3.87"></path>
            <path d="M16 3.13a4 4 0 0 1 0 7.75"></path>
          </svg>
          <span>Manajemen User</span>
        </li>
      </ul>

      <!-- Bottom Grouped Utilities -->
      <div style="margin-top: auto; display: flex; flex-direction: column; gap: 8px;">
        <!-- Academic Research Info Card -->
        <div class="academic-info-card">
          <div class="academic-badge">Aplikasi ini dibuat sebagai penelitian skripsi:</div>
          <p class="academic-title">
            PERANCANGAN APLIKASI PRICEBOOST UNTUK REKOMENDASI HARGA JUAL PRODUK TOKOPEDIA MENGGUNAKAN ALGORITMA XGBOOST
          </p>
          <div class="academic-author">
            Oleh: <strong>Hibban Habiburrahman</strong><br/>
            NIM: <strong>IF2021006</strong>
          </div>
        </div>

        <!-- Premium Theme Toggle Switch -->
        <div class="theme-toggle-container" style="margin-top: 0;">
          <button class="theme-toggle-btn" @click="toggleTheme" :title="isSidebarCollapsed ? (theme === 'dark' ? 'White Mode' : 'Dark Mode') : ''">
            <template v-if="theme === 'dark'">
              <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="menu-icon">
                <circle cx="12" cy="12" r="5"></circle>
                <line x1="12" y1="1" x2="12" y2="3"></line>
                <line x1="12" y1="21" x2="12" y2="23"></line>
                <line x1="4.22" y1="4.22" x2="5.64" y2="5.64"></line>
                <line x1="18.36" y1="18.36" x2="19.78" y2="19.78"></line>
                <line x1="1" y1="12" x2="3" y2="12"></line>
                <line x1="21" y1="12" x2="23" y2="12"></line>
                <line x1="4.22" y1="19.78" x2="5.64" y2="18.36"></line>
                <line x1="18.36" y1="5.64" x2="19.78" y2="4.22"></line>
              </svg>
              <span>White Mode</span>
            </template>
            <template v-else>
              <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="menu-icon">
                <path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z"></path>
              </svg>
              <span>Dark Mode</span>
            </template>
          </button>
        </div>

        <!-- User Profile Card -->
        <div 
          class="sidebar-user-card" style="margin-top: 0; margin-bottom: 0;"
          :title="isSidebarCollapsed ? `${username} (${formatRole(role)})` : ''"
        >
          <div class="avatar-circle">
            {{ currentUsernameChar }}
          </div>
          <div class="user-details">
            <div class="username-text">{{ username }}</div>
            <div class="role-text">{{ formatRole(role) }}</div>
          </div>
        </div>

        <!-- Logout Button -->
        <div>
          <button class="logout-btn" @click="handleLogout" :title="isSidebarCollapsed ? 'Keluar (Logout)' : ''">
            <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4"></path>
              <polyline points="16 17 21 12 16 7"></polyline>
              <line x1="21" y1="12" x2="9" y2="12"></line>
            </svg>
            <span>Keluar (Logout)</span>
          </button>
        </div>
      </div>
    </aside>

    <!-- Main Content Panel -->
    <main :class="['main-content', isSidebarCollapsed ? 'sidebar-collapsed' : '']">
      <!-- Floating Background Scraper Progress Drawer -->
      <div 
        v-if="scraperJobStatus.status === 'running'" 
        class="floating-scraper-banner"
        :class="{ expanded: isExpanded }"
      >
        <div class="banner-header" @click="isExpanded = !isExpanded" style="display: flex; justify-content: space-between; align-items: center; gap: 15px; width: 100%;">
          <div style="display: flex; align-items: center; gap: 10px; min-width: 0; flex: 1;">
            <div class="spinner" style="width: 14px; height: 14px; border-width: 2px; flex-shrink: 0;"></div>
            <div style="min-width: 0; flex: 1;">
              <div style="font-weight: 700; font-size: 13px; color: var(--text-primary); white-space: nowrap; overflow: hidden; text-overflow: ellipsis;">
                Scraping di Background...
              </div>
              <div style="font-size: 11px; color: var(--text-secondary); margin-top: 2px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis;">
                {{ scraperJobStatus.keyword ? `Mencari: "${scraperJobStatus.keyword}"` : `Memproses detail: ${scraperJobStatus.current_name || 'Menghubungkan...'}` }}
              </div>
            </div>
          </div>

          <div style="display: flex; align-items: center; gap: 12px; flex-shrink: 0; white-space: nowrap;">
            <span class="font-mono" style="font-size: 12px; font-weight: 700; color: var(--color-accent); white-space: nowrap;">
              {{ scraperJobStatus.current }} / {{ scraperJobStatus.total }}
            </span>
            <button class="expand-btn" style="white-space: nowrap;">
              {{ isExpanded ? 'Close Logs' : 'Open Logs' }}
            </button>
          </div>
        </div>

        <!-- Progress Bar -->
        <div class="progress-bar-container">
          <div class="progress-bar-fill" :style="{ width: progressPercentage + '%' }"></div>
        </div>

        <!-- Expandable Log Terminal -->
        <div v-if="isExpanded" class="console-logs-terminal">
          <div v-if="scraperJobStatus.logs.length === 0" style="color: var(--text-muted); font-style: italic;">
            Menunggu baris log dari backend...
          </div>
          <div v-for="(log, i) in scraperJobStatus.logs" :key="i" class="log-line">
            {{ log }}
          </div>
        </div>
      </div>

      <!-- Toast Notification when Scraper Finished -->
      <div v-if="showFinishedBanner" class="floating-finished-toast" :class="finishedStatus">
        <div style="display: flex; align-items: center; gap: 8px;">
          <div>
            <div style="font-weight: 700; font-size: 13px;">
              {{ finishedStatus === 'completed' ? 'Scraping Selesai!' : 'Scraping Gagal!' }}
            </div>
            <div style="font-size: 11px; margin-top: 2px; opacity: 0.9;">
              {{ finishedStatus === 'completed' ? 'Seluruh detail produk berhasil diperbarui.' : scraperJobStatus.error_message || 'Terjadi gangguan koneksi.' }}
            </div>
          </div>
        </div>
        <button class="toast-close-btn" @click="showFinishedBanner = false">&times;</button>
      </div>

      <div class="fade-in">
        <DashboardOverview v-if="activeTab === 'dashboard'" />
        <ScraperControl v-else-if="activeTab === 'scraper'" />
        <PriceRecommendations v-else-if="activeTab === 'recommendations'" />
        <UserManagement v-else-if="activeTab === 'users' && canManageUsers" />
      </div>
    </main>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted, watch, provide } from 'vue'
import { usePriceBoost } from './composables/usePriceBoost'
import { useAuth } from './composables/useAuth'
import DashboardOverview from './views/DashboardOverview.vue'
import ScraperControl from './views/ScraperControl.vue'
import PriceRecommendations from './views/PriceRecommendations.vue'
import UserManagement from './views/UserManagement.vue'
import LoginView from './views/LoginView.vue'

const { isAuthenticated, username, role, canManageUsers, logout } = useAuth()

// Computed username char and format helper for user profile card
const currentUsernameChar = computed(() => {
  const name = username.value || 'U'
  return name.charAt(0).toUpperCase()
})

const formatRole = (roleVal) => {
  switch (roleVal) {
    case 'super_admin': return 'Super Admin'
    case 'admin': return 'Admin'
    case 'user': return 'User'
    default: return roleVal || 'Guest'
  }
}

// Collapsible Sidebar & Mobile Menu State
const isSidebarCollapsed = ref(localStorage.getItem('sidebarCollapsed') === 'true')
const isMobileMenuOpen = ref(false)

const toggleSidebar = () => {
  isSidebarCollapsed.value = !isSidebarCollapsed.value
  localStorage.setItem('sidebarCollapsed', isSidebarCollapsed.value)
}

// Tab switcher state with LocalStorage persistence
const activeTab = ref(localStorage.getItem('activeTab') || 'dashboard')
const setTab = (tabName) => {
  activeTab.value = tabName
  localStorage.setItem('activeTab', tabName)
  isMobileMenuOpen.value = false // Auto-close mobile sidebar drawer on click
}

// Light / Dark Theme State with LocalStorage persistence and global provision
const theme = ref(localStorage.getItem('theme') || 'dark')
provide('theme', theme)

const toggleTheme = () => {
  theme.value = theme.value === 'dark' ? 'light' : 'dark'
  localStorage.setItem('theme', theme.value)
  applyTheme()
}
const applyTheme = () => {
  if (theme.value === 'light') {
    document.documentElement.classList.add('light-theme')
  } else {
    document.documentElement.classList.remove('light-theme')
  }
}

const { scraperJobStatus, fetchScraperStatus, fetchProducts, fetchKeywords, fetchPendingProducts } = usePriceBoost()

const isExpanded = ref(false)
const showFinishedBanner = ref(false)
const finishedStatus = ref('')

// Compute progress percentage
const progressPercentage = computed(() => {
  const total = scraperJobStatus.value.total
  if (total === 0) return 0
  return (scraperJobStatus.value.current / total) * 100
})

// Dynamic Adaptive Polling logic
let pollInterval = null
const currentPollingSpeed = ref(0) // 0 = no polling, 1500 = fast, 15000 = slow

const runPollingCycle = async () => {
  const oldStatus = scraperJobStatus.value.status
  await fetchScraperStatus()
  const newStatus = scraperJobStatus.value.status

  // Trigger toast notification when transition from running -> completed or failed
  if (oldStatus === 'running' && (newStatus === 'completed' || newStatus === 'failed')) {
    finishedStatus.value = newStatus
    showFinishedBanner.value = true
    isExpanded.value = false
    
    // Re-fetch products, keywords, and pending products locally
    fetchProducts()
    fetchKeywords()
    fetchPendingProducts()
    
    // Auto hide banner after 6 seconds
    setTimeout(() => {
      showFinishedBanner.value = false
    }, 6000)
  }
}

const adjustPollingSpeed = () => {
  const status = scraperJobStatus.value.status
  let targetSpeed = 15000 // default slow polling (15s) when idle
  
  if (status === 'running') {
    targetSpeed = 1500 // fast polling (1.5s) when scraper is working
  }
  
  if (currentPollingSpeed.value !== targetSpeed) {
    stopPolling()
    startPolling(targetSpeed)
  }
}

const startPolling = (speedMs) => {
  currentPollingSpeed.value = speedMs
  pollInterval = setInterval(runPollingCycle, speedMs)
}

const stopPolling = () => {
  if (pollInterval) {
    clearInterval(pollInterval)
    pollInterval = null
  }
  currentPollingSpeed.value = 0
}

// Watch scraper status to dynamically speed up/slow down polling
watch(() => scraperJobStatus.value.status, () => {
  adjustPollingSpeed()
})

// Watch login status to start/stop polling cycle reactively
watch(isAuthenticated, async (newVal) => {
  if (newVal) {
    await fetchScraperStatus()
    const initialSpeed = scraperJobStatus.value.status === 'running' ? 1500 : 15000
    startPolling(initialSpeed)
  } else {
    stopPolling()
    activeTab.value = 'dashboard'
  }
}, { immediate: true })

const handleLogout = () => {
  logout()
}

onMounted(() => {
  // Initialize theme layout class
  applyTheme()
})

onUnmounted(() => {
  stopPolling()
})
</script>

<style>
/* Smooth fade-in animation for tab transitions */
.fade-in {
  animation: fadeIn 0.3s ease-out;
}

@keyframes fadeIn {
  from {
    opacity: 0;
    transform: translateY(6px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

/* Floating Scraper Progress Drawer */
.floating-scraper-banner {
  position: fixed;
  top: 20px;
  right: 40px;
  width: 420px;
  background-color: var(--bg-card);
  border: 1px solid var(--border-color);
  border-radius: 8px;
  box-shadow: 0 10px 30px rgba(0, 0, 0, 0.4);
  z-index: 1000;
  overflow: hidden;
  transition: all 0.2s cubic-bezier(0.4, 0, 0.2, 1);
}

.floating-scraper-banner:hover {
  border-color: var(--border-color-hover);
}

.banner-header {
  padding: 14px 18px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  cursor: pointer;
  user-select: none;
}

.expand-btn {
  background: transparent;
  border: none;
  color: var(--text-secondary);
  font-size: 11px;
  cursor: pointer;
  font-weight: 600;
  text-transform: uppercase;
}

.expand-btn:hover {
  color: var(--text-primary);
}

/* Progress bar inside banner */
.progress-bar-container {
  width: 100%;
  height: 3px;
  background-color: rgba(255, 255, 255, 0.05);
}

.progress-bar-fill {
  height: 100%;
  background-color: var(--color-accent);
  transition: width 0.3s ease;
}

/* Console logs terminal style */
.console-logs-terminal {
  background-color: #0c0c0e;
  border-top: 1px solid var(--border-color);
  padding: 14px 18px;
  max-height: 160px;
  overflow-y: auto;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 10px;
  line-height: 1.5;
  color: #a1a1aa;
}

.log-line {
  border-bottom: 1px solid rgba(255, 255, 255, 0.02);
  padding: 3px 0;
  white-space: pre-wrap;
  word-break: break-all;
}

.log-line:last-child {
  border-bottom: none;
}

/* Floating success/error toast */
.floating-finished-toast {
  position: fixed;
  top: 20px;
  right: 40px;
  width: 420px;
  padding: 14px 18px;
  border-radius: 8px;
  box-shadow: 0 10px 30px rgba(0, 0, 0, 0.4);
  z-index: 1000;
  display: flex;
  justify-content: space-between;
  align-items: center;
  animation: slideInFromRight 0.3s cubic-bezier(0.4, 0, 0.2, 1);
}

.floating-finished-toast.completed {
  background-color: #064e3b;
  border: 1px solid #10b981;
  color: #e6f4ea;
}

.floating-finished-toast.failed {
  background-color: #7f1d1d;
  border: 1px solid #ef4444;
  color: #fce8e6;
}

.toast-close-btn {
  background: transparent;
  border: none;
  color: inherit;
  font-size: 20px;
  cursor: pointer;
  opacity: 0.8;
}

.toast-close-btn:hover {
  opacity: 1;
}

@keyframes slideInFromRight {
  from {
    opacity: 0;
    transform: translateX(40px);
  }
  to {
    opacity: 1;
    transform: translateX(0);
  }
}
</style>
