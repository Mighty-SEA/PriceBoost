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
            <div class="dashboard-badge-grid">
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
        <!-- Right: Correlation Matrix Heatmap -->
        <UiCard title="Matriks Korelasi Pearson (Hubungan Variabel)">
          <template #header-icon>📊</template>
          <div style="font-size: 12px; color: var(--text-secondary); line-height: 1.5; display: flex; flex-direction: column; gap: 12px;">
            <!-- Correlation Matrix Section inside Card -->
            <div>
              <p style="font-size: 11px; color: var(--text-muted); margin: 0 0 12px 0;">
                Mengukur hubungan linear (Pearson $r$) antarvariabel numerik dataset. Outlier harga disaring otomatis per kata kunci.
              </p>

              <!-- Dropdown Selection Controls (More Compact) -->
              <div style="position: relative; margin-bottom: 15px; display: flex; align-items: center; justify-content: space-between; gap: 10px; flex-wrap: wrap;">
                <div style="font-weight: 600; font-size: 11px; color: var(--text-primary);">Pilih Kata Kunci:</div>
                <div style="display: flex; align-items: center; gap: 10px; position: relative;">
                  <button 
                    type="button" 
                    @click="showKeywordDropdown = !showKeywordDropdown"
                    style="background: var(--bg-card); color: var(--text-primary); border: 1px solid var(--border-color); padding: 6px 12px; border-radius: 6px; font-size: 11px; font-weight: 600; cursor: pointer; display: flex; align-items: center; gap: 8px; min-width: 160px; justify-content: space-between;"
                  >
                    <span>{{ selectedKeywordsForCorr.length }} Kategori Terpilih</span>
                    <span>{{ showKeywordDropdown ? '▲' : '▼' }}</span>
                  </button>
                  
                  <!-- Floating Checkbox List Dropdown -->
                  <div 
                    v-if="showKeywordDropdown" 
                    style="position: absolute; right: 0; top: 32px; z-index: 100; width: 220px; background: var(--bg-card); border: 1px solid var(--border-color); border-radius: 8px; box-shadow: 0 10px 15px -3px rgba(0,0,0,0.3); padding: 12px; display: flex; flex-direction: column; gap: 8px;"
                  >
                    <div style="display: flex; justify-content: space-between; border-bottom: 1px solid var(--border-color); padding-bottom: 6px;">
                      <button type="button" @click="selectAllKeywords" style="background: none; border: none; color: var(--color-accent); font-size: 10px; cursor: pointer; font-weight: 700; padding: 0;">Semua</button>
                      <button type="button" @click="deselectAllKeywords" style="background: none; border: none; color: var(--text-muted); font-size: 10px; cursor: pointer; font-weight: 700; padding: 0;">Batal</button>
                    </div>
                    
                    <div style="max-height: 120px; overflow-y: auto; display: flex; flex-direction: column; gap: 6px; padding-top: 4px; text-align: left;">
                      <div v-for="kw in keywords" :key="kw.id" style="display: flex; align-items: center; gap: 8px; font-size: 11px; color: var(--text-secondary);">
                        <input 
                          type="checkbox" 
                          :id="'kw-checkbox-' + kw.id" 
                          :value="kw.id" 
                          v-model="selectedKeywordsForCorr"
                          style="cursor: pointer; accent-color: var(--color-accent);"
                        />
                        <label :for="'kw-checkbox-' + kw.id" style="cursor: pointer; text-overflow: ellipsis; overflow: hidden; white-space: nowrap; flex: 1;">
                          {{ kw.keyword }}
                        </label>
                      </div>
                    </div>
                  </div>
                </div>

                <div style="display: flex; align-items: center; gap: 10px;">
                  <span v-if="selectedKeywordsForCorr.length === 0" style="font-size: 10px; color: var(--color-danger);">
                    ⚠️ Pilih minimal 1 kata kunci!
                  </span>
                  <button 
                    type="button" 
                    class="theme-toggle-btn"
                    style="width: auto; padding: 6px 12px; background-color: var(--color-accent); color: white; font-size: 11px; font-weight: 600; border-radius: 6px; cursor: pointer; border: none;"
                    :disabled="selectedKeywordsForCorr.length === 0 || loadingCorr"
                    @click="generateCorrelation"
                  >
                    <span v-if="loadingCorr">⏳ Menghitung...</span>
                    <span v-else>⚡ Generate Heatmap</span>
                  </button>
                </div>
              </div>

              <!-- Correlation Heatmap Results -->
              <div v-if="corrMatrixData" style="overflow-x: auto; background: rgba(0,0,0,0.05); padding: 16px; border-radius: 8px; border: 1px solid var(--border-color);">
                <div style="font-size: 11px; color: var(--text-muted); margin-bottom: 12px; display: flex; justify-content: space-between; align-items: center; flex-wrap: wrap; gap: 5px;">
                  <span>Sampel: <strong>{{ corrMatrixData.total_samples }} produk</strong></span>
                  <button 
                    v-if="corrMatrixData.total_samples >= 2"
                    type="button" 
                    @click="downloadHeatmap" 
                    style="background-color: var(--color-success); color: white; border: none; padding: 5px 10px; border-radius: 6px; font-size: 10px; font-weight: 600; cursor: pointer; display: flex; align-items: center; gap: 5px; font-family: inherit;"
                  >
                    📥 Unduh PNG
                  </button>
                </div>

                <div v-if="corrMatrixData.total_samples < 2" style="text-align: center; color: var(--color-danger); font-size: 11px; padding: 10px 0;">
                  {{ corrMatrixData.message || "Data bersih terlalu sedikit." }}
                </div>

                <!-- Heatmap Table & Vertical Colorbar side-by-side -->
                <div v-else style="display: flex; align-items: center; justify-content: center; gap: 20px; margin-top: 10px; flex-wrap: wrap; padding: 10px;">
                  <!-- Heatmap Table -->
                  <div style="overflow-x: auto; display: flex; justify-content: center;">
                    <table style="border-collapse: collapse; text-align: center; background: transparent;">
                      <tbody>
                        <tr v-for="(vRow, idx) in corrMatrixData.variables" :key="vRow">
                          <!-- Y Axis Labels (Transparent Theme-based) -->
                          <td style="padding: 0 15px 0 5px; font-size: 11px; font-weight: 700; color: var(--text-primary); text-align: right; width: 110px; border: none; height: 52px; background: transparent; white-space: nowrap; text-overflow: ellipsis; overflow: hidden; max-width: 110px;">
                            {{ vRow }}
                          </td>
                          <!-- Cells -->
                          <td 
                            v-for="(rVal, jIdx) in corrMatrixData.matrix[idx]" 
                            :key="jIdx"
                            :style="getHeatmapStyle(rVal)"
                            style="width: 52px; height: 52px; font-size: 11px; font-weight: 700; font-family: 'Consolas', monospace; border: 1px solid var(--border-color); transition: all 0.2s;"
                            :title="`Korelasi ${vRow} - ${corrMatrixData.variables[jIdx]}: ${rVal.toFixed(4)}`"
                          >
                            {{ Math.abs(rVal) >= 0.999 ? (rVal > 0 ? '1' : '-1') : rVal.toFixed(2) }}
                          </td>
                        </tr>
                        <!-- X Axis Labels at the Bottom -->
                        <tr>
                          <td style="background: transparent; border: none; width: 110px;"></td>
                          <td 
                            v-for="v in corrMatrixData.variables" 
                            :key="v" 
                            style="padding-top: 10px; font-size: 10px; font-weight: 700; color: var(--text-primary); text-align: center; border: none; width: 52px; word-break: break-word; background: transparent; line-height: 1.2;"
                          >
                            {{ getShortName(v) }}
                          </td>
                        </tr>
                      </tbody>
                    </table>
                  </div>

                  <!-- Vertical Colorbar (Compact & responsive to theme) -->
                  <div style="display: flex; align-items: center; gap: 8px; height: 312px; padding-bottom: 20px;">
                    <div 
                      style="background: linear-gradient(to top, rgb(59, 76, 192), rgb(241, 245, 249) 50%, rgb(180, 4, 38)); width: 15px; height: 100%; border-radius: 2px; border: 1px solid var(--border-color);"
                    ></div>
                    <div style="display: flex; flex-direction: column; justify-content: space-between; height: 100%; font-size: 10px; font-weight: 700; color: var(--text-secondary); font-family: 'Consolas', monospace; line-height: 1; padding: 2px 0;">
                      <span>1.0</span>
                      <span>0.5</span>
                      <span>0.0</span>
                      <span>-0.5</span>
                      <span>-1.0</span>
                    </div>
                  </div>
                </div>
              </div>

              <div v-else style="text-align: center; padding: 25px 10px; border: 1px dashed var(--border-color); border-radius: 6px; font-size: 11px; color: var(--text-muted); margin-top: 10px;">
                Pilih kata kunci dan klik **Generate Heatmap** untuk melihat matriks korelasi.
              </div>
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
import { computed, onMounted, inject, ref, watch } from 'vue'
import axios from 'axios'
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
  fetchKeywords,
  API_BASE
} = usePriceBoost()

// Correlation Matrix States
const selectedKeywordsForCorr = ref([])
const loadingCorr = ref(false)
const corrMatrixData = ref(null)
const showKeywordDropdown = ref(false)

// Auto select all keywords by default once loaded
watch(keywords, (newKws) => {
  if (newKws && newKws.length > 0 && selectedKeywordsForCorr.value.length === 0) {
    selectedKeywordsForCorr.value = newKws.map(k => k.id)
  }
}, { immediate: true })

const selectAllKeywords = () => {
  selectedKeywordsForCorr.value = keywords.value.map(k => k.id)
}

const deselectAllKeywords = () => {
  selectedKeywordsForCorr.value = []
}

const generateCorrelation = async () => {
  if (selectedKeywordsForCorr.value.length === 0) return
  loadingCorr.value = true
  try {
    const token = localStorage.getItem('token')
    const res = await axios.get(`${API_BASE}/ml/correlation`, {
      params: {
        keyword_ids: selectedKeywordsForCorr.value.join(',')
      },
      headers: {
        Authorization: `Bearer ${token}`
      }
    })
    if (res.data && res.data.status === 'success') {
      corrMatrixData.value = res.data
    }
  } catch (err) {
    console.error("Gagal generate correlation matrix", err)
  } finally {
    loadingCorr.value = false
  }
}

const getHeatmapStyle = (rVal) => {
  const absVal = Math.abs(rVal);
  if (rVal > 0) {
    // Positive correlation: Red (coolwarm red)
    return {
      backgroundColor: `rgba(180, 4, 38, ${absVal})`,
      color: absVal > 0.45 ? '#ffffff' : '#1e293b',
      border: '1px solid #ffffff'
    }
  } else if (rVal < 0) {
    // Negative correlation: Blue (coolwarm blue)
    return {
      backgroundColor: `rgba(59, 76, 192, ${absVal})`,
      color: absVal > 0.45 ? '#ffffff' : '#1e293b',
      border: '1px solid #ffffff'
    }
  } else {
    // No correlation (0)
    return {
      backgroundColor: '#ffffff',
      color: '#1e293b',
      border: '1px solid #ffffff'
    }
  }
}

const downloadHeatmap = () => {
  if (!corrMatrixData.value || !corrMatrixData.value.matrix) return
  
  const matrix = corrMatrixData.value.matrix
  const variables = corrMatrixData.value.variables
  const n = variables.length
  
  // Dimensions for Drawing (Seaborn standard layout)
  const leftPadding = 120
  const topPadding = 50
  const rightPadding = 80 // Space for vertical colorbar
  const bottomPadding = 80 // Space for bottom X labels
  
  const cellSize = 55
  
  const width = leftPadding + (n * cellSize) + rightPadding
  const height = topPadding + (n * cellSize) + bottomPadding
  
  const canvas = document.createElement('canvas')
  const dpr = window.devicePixelRatio || 1
  canvas.width = width * dpr
  canvas.height = height * dpr
  
  const ctx = canvas.getContext('2d')
  ctx.scale(dpr, dpr)
  
  // Clean white background
  ctx.fillStyle = '#ffffff'
  ctx.fillRect(0, 0, width, height)
  
  // Title
  ctx.font = 'bold 14px sans-serif'
  ctx.fillStyle = '#0f172a'
  ctx.textAlign = 'center'
  ctx.fillText('Correlation Matrix Heatmap', leftPadding + (n * cellSize) / 2, 28)
  
  const gridTop = topPadding
  const gridLeft = leftPadding
  
  // Draw cells
  for (let i = 0; i < n; i++) {
    const y = gridTop + (i * cellSize)
    
    // Y-Axis Labels (Left)
    ctx.font = 'bold 11px sans-serif'
    ctx.fillStyle = '#1e293b'
    ctx.textAlign = 'right'
    ctx.textBaseline = 'middle'
    ctx.fillText(variables[i], gridLeft - 15, y + (cellSize / 2))
    
    for (let j = 0; j < n; j++) {
      const x = gridLeft + (j * cellSize)
      const rVal = matrix[i][j]
      const absVal = Math.abs(rVal)
      
      // Seaborn coolwarm style colors
      let cellBg = '#ffffff'
      let cellText = '#1e293b'
      
      if (rVal > 0) {
        cellBg = `rgba(180, 4, 38, ${absVal})`
        cellText = absVal > 0.45 ? '#ffffff' : '#1e293b'
      } else if (rVal < 0) {
        cellBg = `rgba(59, 76, 192, ${absVal})`
        cellText = absVal > 0.45 ? '#ffffff' : '#1e293b'
      }
      
      // Draw background cell
      ctx.fillStyle = cellBg
      ctx.fillRect(x, y, cellSize, cellSize)
      
      // Draw cell border (White border like Seaborn)
      ctx.strokeStyle = '#ffffff'
      ctx.lineWidth = 1.5
      ctx.strokeRect(x, y, cellSize, cellSize)
      
      // Draw text value
      ctx.font = '11px monospace'
      ctx.fillStyle = cellText
      ctx.textAlign = 'center'
      ctx.textBaseline = 'middle'
      
      const valStr = absVal >= 0.999 ? (rVal > 0 ? '1' : '-1') : rVal.toFixed(2)
      ctx.fillText(valStr, x + (cellSize / 2), y + (cellSize / 2))
    }
  }
  
  // X-Axis Labels (Bottom)
  for (let j = 0; j < n; j++) {
    const x = gridLeft + (j * cellSize)
    ctx.font = 'bold 11px sans-serif'
    ctx.fillStyle = '#1e293b'
    ctx.textAlign = 'center'
    ctx.textBaseline = 'top'
    
    // Draw distinct abbreviations to match screen HTML layout
    ctx.fillText(getShortName(variables[j]), x + (cellSize / 2), gridTop + (n * cellSize) + 12)
  }
  
  // Vertical Colorbar (Right side)
  const barWidth = 18
  const barHeight = n * cellSize
  const barX = gridLeft + (n * cellSize) + 25
  const barY = gridTop
  
  const gradient = ctx.createLinearGradient(0, barY + barHeight, 0, barY)
  gradient.addColorStop(0, 'rgb(59, 76, 192)')
  gradient.addColorStop(0.5, 'rgb(241, 245, 249)')
  gradient.addColorStop(1, 'rgb(180, 4, 38)')
  
  ctx.fillStyle = gradient
  ctx.fillRect(barX, barY, barWidth, barHeight)
  
  // Colorbar Border
  ctx.strokeStyle = '#cbd5e1'
  ctx.lineWidth = 1
  ctx.strokeRect(barX, barY, barWidth, barHeight)
  
  // Colorbar Tick Labels (1.00 down to -1.00)
  const ticks = ['1.00', '0.75', '0.50', '0.25', '0.00', '-0.25', '-0.50', '-0.75', '-1.00']
  ctx.font = '10px monospace'
  ctx.fillStyle = '#64748b'
  ctx.textAlign = 'left'
  ctx.textBaseline = 'middle'
  
  ticks.forEach((tick, idx) => {
    const yPos = barY + (idx * (barHeight / (ticks.length - 1)))
    ctx.fillText(tick, barX + barWidth + 8, yPos)
  })
  
  // Trigger export download
  const link = document.createElement('a')
  link.download = `correlation_matrix_${new Date().toISOString().slice(0, 10)}.png`
  link.href = canvas.toDataURL('image/png')
  link.click()
}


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

const getShortName = (name) => {
  switch (name) {
    case 'Harga Jual': return 'Harga'
    case 'Min Order': return 'Order'
    case 'Stok': return 'Stok'
    case 'Rating Produk': return 'Rating'
    case 'Jml Ulasan': return 'Ulasan'
    case 'Jml Varian': return 'Varian'
    default: return name
  }
}
</script>
