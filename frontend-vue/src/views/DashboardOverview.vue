<template>
  <div>
    <!-- Page Header -->
    <div class="page-header">
      <h1 class="page-title">Dashboard Overview</h1>
      <p class="page-subtitle">Statistik ringkasan data hasil scraping Tokopedia yang tersimpan di PostgreSQL.</p>
    </div>

    <!-- Key Metrics / Stat Cards -->
    <div class="stat-grid">
      <!-- Card 1: Total Products -->
      <UiCard class="stat-card">
        <span class="stat-label">Total Produk</span>
        <div class="stat-value" style="color: var(--color-accent);">{{ stats.total_products }}</div>
        <span style="font-size: 11px; color: var(--text-muted);">Master data produk unik</span>
      </UiCard>

      <!-- Card 2: Total Shops -->
      <UiCard class="stat-card">
        <span class="stat-label">Total Toko</span>
        <div class="stat-value" style="color: var(--color-warning);">{{ stats.total_shops }}</div>
        <span style="font-size: 11px; color: var(--text-muted);">Toko merchant terdaftar</span>
      </UiCard>

      <!-- Card 3: Total Snapshots -->
      <UiCard class="stat-card">
        <span class="stat-label">Record Riwayat</span>
        <div class="stat-value" style="color: var(--color-success);">{{ stats.total_snapshots }}</div>
        <span style="font-size: 11px; color: var(--text-muted);">Snapshot harga & stok</span>
      </UiCard>

      <!-- Card 4: Total Keywords -->
      <UiCard class="stat-card">
        <span class="stat-label">Total Kategori</span>
        <div class="stat-value" style="color: #f43f5e;">{{ stats.total_keywords || 0 }}</div>
        <span style="font-size: 11px; color: var(--text-muted);">Kata kunci pencarian aktif</span>
      </UiCard>

      <!-- Card 5: Data Health Score -->
      <UiCard class="stat-card">
        <span class="stat-label">Rasio Data Siap Latih</span>
        <div class="stat-value" style="color: #06b6d4;">{{ healthScore }}%</div>
        <span style="font-size: 11px; color: var(--text-muted);">PDP Ready & Kualitas Sehat</span>
      </UiCard>
    </div>

    <UiSpinner v-if="loading" label="Menganalisis visualisasi data..." />

    <UiCard v-else-if="products.length === 0" style="text-align: center; padding: 40px 20px;">
      <span style="font-size: 32px; display: block; margin-bottom: 12px;">📊</span>
      <p style="font-size: 13px; color: var(--text-secondary); margin: 0;">
        Belum ada data di database. Silakan masuk ke menu Kontrol Scraper untuk melakukan pencarian produk pertama.
      </p>
    </UiCard>

    <div v-else>
      <!-- Charts Row -->
      <div class="grid-2" style="margin-bottom: 32px;">
        <!-- Donut Chart: Categories -->
        <UiCard title="Distribusi Kategori Produk">
          <template #header-icon>🏷️</template>
          <div style="height: 300px; display: flex; align-items: center; justify-content: center;">
            <apexchart 
              :key="theme"
              type="donut" 
              width="380" 
              :options="categoryChartOptions" 
              :series="categoryChartSeries"
            ></apexchart>
          </div>
        </UiCard>

        <!-- Horizontal Bar Chart: Shop Locations -->
        <UiCard title="Distribusi Asal Kota Toko">
          <template #header-icon>📍</template>
          <div style="height: 300px; display: flex; align-items: center; justify-content: center;">
            <apexchart 
              :key="theme"
              type="bar" 
              width="100%"
              height="280" 
              :options="cityChartOptions" 
              :series="cityChartSeries"
            ></apexchart>
          </div>
        </UiCard>
      </div>

      <!-- Data Quality Assessment Row -->
      <div class="grid-2" style="margin-bottom: 32px;">
        <!-- Left: Quality Breakdown -->
        <UiCard title="Analisis Kelayakan Dataset AI">
          <template #header-icon>🛡️</template>
          <div style="display: flex; flex-direction: column; gap: 16px; font-size: 13px;">
            <p style="color: var(--text-secondary); margin: 0; line-height: 1.4;">
              Rincian status validasi kualitas data produk dari halaman detail (PDP) Tokopedia yang telah berhasil ditarik:
            </p>
            <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px;">
              <div style="background: rgba(16, 185, 129, 0.08); border: 1px solid rgba(16, 185, 129, 0.15); border-radius: 8px; padding: 12px; display: flex; flex-direction: column;">
                <span style="font-size: 10px; color: var(--text-muted); text-transform: uppercase; font-weight: 600;">Data Sehat (Ideal)</span>
                <span style="font-size: 18px; font-weight: 700; color: #10b981; margin-top: 4px;">{{ totalIdeal }} / {{ totalDetailed }}</span>
                <span style="font-size: 10px; color: var(--text-muted); margin-top: 2px;">Siap dilatih oleh XGBoost</span>
              </div>
              <div style="background: rgba(239, 68, 68, 0.08); border: 1px solid rgba(239, 68, 68, 0.15); border-radius: 8px; padding: 12px; display: flex; flex-direction: column;">
                <span style="font-size: 10px; color: var(--text-muted); text-transform: uppercase; font-weight: 600;">Outlier Harga (IQR)</span>
                <span style="font-size: 18px; font-weight: 700; color: var(--color-danger); margin-top: 4px;">{{ totalOutliers }} Produk</span>
                <span style="font-size: 10px; color: var(--text-muted); margin-top: 2px;">Harga tidak wajar (pencilan)</span>
              </div>
              <div style="background: rgba(245, 158, 11, 0.08); border: 1px solid rgba(245, 158, 11, 0.15); border-radius: 8px; padding: 12px; display: flex; flex-direction: column;">
                <span style="font-size: 10px; color: var(--text-muted); text-transform: uppercase; font-weight: 600;">Tanpa Ulasan</span>
                <span style="font-size: 18px; font-weight: 700; color: #fbbf24; margin-top: 4px;">{{ totalNoReviews }} Produk</span>
                <span style="font-size: 10px; color: var(--text-muted); margin-top: 2px;">Belum pernah diulas pembeli</span>
              </div>
              <div style="background: rgba(107, 114, 128, 0.08); border: 1px solid rgba(107, 114, 128, 0.15); border-radius: 8px; padding: 12px; display: flex; flex-direction: column;">
                <span style="font-size: 10px; color: var(--text-muted); text-transform: uppercase; font-weight: 600;">Tautan Duplikat</span>
                <span style="font-size: 18px; font-weight: 700; color: #a1a1aa; margin-top: 4px;">{{ totalDuplicates }} Tautan</span>
                <span style="font-size: 10px; color: var(--text-muted); margin-top: 2px;">Duplikasi link di pencarian</span>
              </div>
            </div>
          </div>
        </UiCard>

        <!-- Right: Preprocessing Guidelines -->
        <UiCard title="Pedoman Matematika Pembersihan Data">
          <template #header-icon>🧮</template>
          <div style="font-size: 12px; color: var(--text-secondary); line-height: 1.5; display: flex; flex-direction: column; gap: 10px;">
            <p style="margin: 0; font-size: 13px;">
              Sistem optimasi harga melakukan pembersihan data otomatis secara *real-time* sebelum melatih model XGBoost:
            </p>
            <div style="border-left: 2px solid var(--color-accent); padding-left: 10px; font-style: italic; background: rgba(255, 255, 255, 0.01); padding: 8px; border-radius: 4px;">
              <strong>Metode Outlier IQR:</strong><br/>
              Batas atas harga wajar dihitung berdasarkan: <br/>
              <span class="font-mono" style="font-size: 10px; color: var(--color-accent);">[Q3 + 1.5 * (Q3 - Q1)]</span>.<br/>
              Produk dengan harga ekstrem di luar batas ini disingkirkan agar model terhindar dari distorsi bias.
            </div>
            <div style="border-left: 2px solid #10b981; padding-left: 10px; font-style: italic; background: rgba(255, 255, 255, 0.01); padding: 8px; border-radius: 4px;">
              <strong>Normalisasi MinMaxScaler:</strong><br/>
              Semua fitur numerik (wishlist, rating, stok) diskalakan ulang ke rentang <span class="font-mono" style="font-size: 10px; color: #10b981;">[0, 1]</span> untuk stabilitas konvergensi gradient boosting.
            </div>
          </div>
        </UiCard>
      </div>

      <!-- Recent Keywords List -->
      <UiCard title="Kategori Kata Kunci Terkini">
        <template #header-icon>⏱️</template>
        <div class="table-container" style="margin-top: 0; border: none; background: transparent;">
          <table class="custom-table" style="font-size: 12px;">
            <thead>
              <tr>
                <th>Kata Kunci / Kategori</th>
                <th>Ukuran Dataset</th>
                <th>Progress Scraping (PDP)</th>
                <th>Kesehatan Data Latih AI</th>
                <th>Tanggal Dibuat</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="kw in recentKeywords" :key="kw.id">
                <td>
                  <div style="font-weight: 700; color: var(--text-primary); font-size: 13px;">"{{ kw.keyword }}"</div>
                  <div style="font-size: 10px; color: var(--text-muted); margin-top: 2px;">ID Kategori: {{ kw.id }}</div>
                </td>
                <td>
                  <div style="font-weight: 600; color: var(--text-primary);">{{ kw.total_products }} Produk</div>
                </td>
                <td>
                  <div style="font-weight: 600; display: flex; align-items: center; gap: 8px;">
                    <span>{{ kw.detailed_products }} / {{ kw.total_products }}</span>
                    <span style="font-size: 10px; color: var(--text-muted);">
                      ({{ kw.total_products > 0 ? Math.round((kw.detailed_products / kw.total_products) * 100) : 0 }}%)
                    </span>
                  </div>
                </td>
                <td>
                  <div style="display: flex; gap: 6px; flex-wrap: wrap;">
                    <UiBadge type="cheap" style="font-size: 9px; padding: 2px 4px; display: inline-block;">{{ kw.ideal }} Ideal</UiBadge>
                    <UiBadge v-if="kw.outliers > 0" type="expensive" style="font-size: 9px; padding: 2px 4px; display: inline-block;">{{ kw.outliers }} Outlier</UiBadge>
                    <UiBadge v-if="kw.noReviews > 0" type="fair" style="font-size: 9px; padding: 2px 4px; display: inline-block;">{{ kw.noReviews }} Tanpa Ulasan</UiBadge>
                    <UiBadge v-if="kw.outOfStock > 0" type="used" style="font-size: 9px; padding: 2px 4px; display: inline-block;">{{ kw.outOfStock }} Habis</UiBadge>
                  </div>
                </td>
                <td class="font-mono" style="font-size: 11px; color: var(--text-secondary);">
                  {{ formatDate(kw.created_at) }}
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </UiCard>
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted, inject, ref } from 'vue'
import { usePriceBoost } from '../composables/usePriceBoost'
import UiCard from '../components/UiCard.vue'
import UiSpinner from '../components/UiSpinner.vue'
import UiBadge from '../components/UiBadge.vue'

// Inject global theme to update chart styles reactively
const theme = inject('theme', ref('dark'))

const {
  products,
  loading,
  stats,
  fetchProducts,
  fetchStats,
  formatPrice,
  keywords,
  fetchKeywords
} = usePriceBoost()

// Database quality analysis states computed on client-side
const totalDetailed = computed(() => products.value.filter(p => p.has_detail).length)
const totalIdeal = computed(() => products.value.filter(p => p.has_detail && (!p.quality_flags || p.quality_flags.length === 0)).length)
const totalOutliers = computed(() => products.value.filter(p => p.quality_flags && p.quality_flags.includes('outlier')).length)
const totalNoReviews = computed(() => products.value.filter(p => p.quality_flags && p.quality_flags.includes('no_reviews')).length)
const totalDuplicates = computed(() => products.value.filter(p => p.quality_flags && p.quality_flags.includes('duplicate')).length)
const totalOutOfStock = computed(() => products.value.filter(p => p.quality_flags && p.quality_flags.includes('out_of_stock')).length)

const healthScore = computed(() => {
  if (totalDetailed.value === 0) return 0
  return Math.round((totalIdeal.value / totalDetailed.value) * 100)
})

// Dynamic stats mapping per keyword category
const recentKeywords = computed(() => {
  return [...keywords.value]
    .slice(0, 5)
    .map(kw => {
      const kwProducts = products.value.filter(p => p.keyword_name === kw.keyword)
      const ideal = kwProducts.filter(p => p.has_detail && (!p.quality_flags || p.quality_flags.length === 0)).length
      const outliers = kwProducts.filter(p => p.quality_flags && p.quality_flags.includes('outlier')).length
      const noReviews = kwProducts.filter(p => p.quality_flags && p.quality_flags.includes('no_reviews')).length
      const outOfStock = kwProducts.filter(p => p.quality_flags && p.quality_flags.includes('out_of_stock')).length

      return {
        ...kw,
        ideal,
        outliers,
        noReviews,
        outOfStock
      }
    })
})

const getBadgeType = (flag) => {
  switch (flag) {
    case 'outlier': return 'expensive'
    case 'no_reviews': return 'fair'
    case 'out_of_stock': return 'fair'
    case 'duplicate': return 'used'
    default: return 'new'
  }
}

const getBadgeText = (flag) => {
  switch (flag) {
    case 'outlier': return 'Outlier Harga'
    case 'no_reviews': return 'Tanpa Ulasan'
    case 'out_of_stock': return 'Stok Habis'
    case 'duplicate': return 'Tautan Duplikat'
    default: return flag
  }
}

const formatDate = (dateStr) => {
  if (!dateStr) return '-'
  const d = new Date(dateStr)
  return d.toLocaleDateString('id-ID', { year: 'numeric', month: 'short', day: 'numeric' })
}

// Category distribution donut configuration
const categoryChartSeries = computed(() => {
  const counts = {}
  products.value.forEach(p => {
    const cat = p.category ? p.category.split('>')[0].trim() : 'Lainnya'
    counts[cat] = (counts[cat] || 0) + 1
  })

  const sorted = Object.entries(counts).sort((a, b) => b[1] - a[1])
  const top = sorted.slice(0, 5)
  
  if (sorted.length > 5) {
    const othersCount = sorted.slice(5).reduce((sum, item) => sum + item[1], 0)
    top.push(['Kategori Lain', othersCount])
  }

  return top.map(item => item[1])
})

const categoryChartOptions = computed(() => {
  const counts = {}
  products.value.forEach(p => {
    const cat = p.category ? p.category.split('>')[0].trim() : 'Lainnya'
    counts[cat] = (counts[cat] || 0) + 1
  })

  const sorted = Object.entries(counts).sort((a, b) => b[1] - a[1])
  const top = sorted.slice(0, 5)
  if (sorted.length > 5) {
    top.push(['Kategori Lain', 0])
  }
  const labels = top.map(item => item[0])

  return {
    labels: labels,
    chart: {
      foreColor: theme.value === 'light' ? '#71717a' : '#a1a1aa',
      background: 'transparent'
    },
    colors: ['#6366f1', '#10b981', '#f59e0b', '#ef4444', '#a855f7', '#71717a'],
    stroke: {
      show: true,
      colors: [theme.value === 'light' ? '#ffffff' : '#18181b'],
      width: 2
    },
    legend: {
      position: 'bottom',
      labels: {
        colors: [theme.value === 'light' ? '#09090b' : '#fafafa']
      }
    },
    plotOptions: {
      pie: {
        donut: {
          size: '70%',
          background: 'transparent',
          labels: {
            show: true,
            name: { show: true, color: theme.value === 'light' ? '#71717a' : '#a1a1aa' },
            value: { show: true, color: theme.value === 'light' ? '#09090b' : '#fafafa', formatter: (val) => `${val} Pcs` },
            total: {
              show: true,
              label: 'Total Produk',
              color: theme.value === 'light' ? '#71717a' : '#a1a1aa',
              formatter: () => `${products.value.length}`
            }
          }
        }
      }
    },
    dataLabels: {
      enabled: false
    },
    tooltip: {
      theme: theme.value
    }
  }
})

// City/location distribution bar chart configuration
const cityChartSeries = computed(() => {
  const counts = {}
  products.value.forEach(p => {
    const city = p.shop_city || 'Tanpa Lokasi'
    counts[city] = (counts[city] || 0) + 1
  })

  const sorted = Object.entries(counts).sort((a, b) => b[1] - a[1]).slice(0, 5)
  
  return [
    {
      name: 'Jumlah Merchant',
      data: sorted.map(item => item[1])
    }
  ]
})

const cityChartOptions = computed(() => {
  const counts = {}
  products.value.forEach(p => {
    const city = p.shop_city || 'Tanpa Lokasi'
    counts[city] = (counts[city] || 0) + 1
  })

  const sorted = Object.entries(counts).sort((a, b) => b[1] - a[1]).slice(0, 5)
  const labels = sorted.map(item => item[0])

  return {
    chart: {
      toolbar: { show: false },
      foreColor: theme.value === 'light' ? '#71717a' : '#a1a1aa',
      background: 'transparent'
    },
    colors: ['#6366f1'],
    plotOptions: {
      bar: {
        horizontal: true,
        borderRadius: 4,
        barHeight: '50%'
      }
    },
    grid: {
      borderColor: theme.value === 'light' ? 'rgba(0, 0, 0, 0.08)' : 'rgba(255, 255, 255, 0.05)'
    },
    xaxis: {
      categories: labels,
      labels: {
        style: { colors: [theme.value === 'light' ? '#71717a' : '#a1a1aa'] }
      }
    },
    yaxis: {
      labels: {
        style: { colors: [theme.value === 'light' ? '#71717a' : '#a1a1aa'] }
      }
    },
    dataLabels: {
      enabled: true,
      formatter: (val) => `${val} Toko`
    },
    tooltip: {
      theme: theme.value
    }
  }
})

onMounted(() => {
  fetchStats()
  fetchProducts()
  fetchKeywords()
})
</script>
