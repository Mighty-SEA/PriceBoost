<template>
  <div>
    <!-- Page Header -->
    <div class="page-header">
      <h1 class="page-title">Rekomendasi Harga AI</h1>
      <p class="page-subtitle">Analisis optimasi harga jual berbasis machine learning XGBoost untuk meningkatkan daya saing dan profit margin toko.</p>
    </div>

    <!-- Alert status -->
    <div v-if="globalError" style="margin-bottom: 20px;">
      <UiAlert type="error">{{ globalError }}</UiAlert>
    </div>
    <div v-if="globalSuccess" style="margin-bottom: 20px;">
      <UiAlert type="success">{{ globalSuccess }}</UiAlert>
    </div>

    <UiSpinner v-if="loadingKeywords" label="Memuat daftar kata kunci..." />

    <!-- Empty State -->
    <div v-else-if="keywords.length === 0" style="text-align: center; padding: 60px 20px; background: var(--bg-card); border-radius: 8px; border: 1px solid var(--border-color);">
      <span style="font-size: 48px; display: block; margin-bottom: 16px;">🤖</span>
      <h3 style="font-size: 16px; color: var(--text-primary); margin-bottom: 8px;">Belum Ada Kata Kunci</h3>
      <p style="color: var(--text-secondary); font-size: 13px; max-width: 400px; margin: 0 auto 20px;">
        Silakan lakukan pencarian produk Tokopedia terlebih dahulu pada halaman <strong>Kontrol Scraper</strong> untuk memicu optimasi AI.
      </p>
    </div>

    <!-- Keywords Grid -->
    <div v-else class="grid-2">
      <div 
        v-for="kw in keywords" 
        :key="kw.id" 
        :class="['keyword-opt-card', { 'is-expanded': activeKeywordId === kw.id }]"
        @click="activeKeywordId !== kw.id ? activeKeywordId = kw.id : null"
      >
        <!-- Card Header -->
        <div 
          style="display: flex; justify-content: space-between; align-items: flex-start; border-bottom: 1px solid var(--border-color); padding-bottom: 12px; cursor: pointer;"
          @click.stop="activeKeywordId = activeKeywordId === kw.id ? null : kw.id"
        >
          <div>
            <h3 style="font-size: 16px; color: var(--text-primary); font-weight: 700; margin: 0 0 4px 0; font-family: 'Outfit', sans-serif;">
              🏷️ {{ kw.keyword }}
            </h3>
            <span style="font-size: 11px; color: var(--text-secondary);">
              Total: {{ kw.total_products }} produk | PDP Ready: {{ kw.detailed_products }}
            </span>
            <div style="margin-top: 6px; font-size: 11px; color: var(--color-accent); font-weight: 600;">
              {{ activeKeywordId === kw.id ? '▲ Klik di sini untuk menutup detail' : '▼ Klik di sini untuk analisis detail AI & Retrain' }}
            </div>
          </div>
          <!-- Status Badge -->
          <div>
            <span 
              v-if="optimizingIds.includes(kw.id)" 
              class="badge-opt loading"
            >
              Mengoptimasi...
            </span>
            <span 
              v-else-if="getRecommendation(kw.id)" 
              class="badge-opt success"
            >
              Teroptimasi AI
            </span>
            <span 
              v-else 
              class="badge-opt danger"
            >
              Belum Dioptimasi
            </span>
          </div>
        </div>

        <!-- Compact mode inline prices summary -->
        <div v-if="activeKeywordId !== kw.id && getRecommendation(kw.id) && getRecommendation(kw.id).optimal_price > 0 && !optimizingIds.includes(kw.id)" style="display: flex; gap: 8px; justify-content: space-between; margin-top: 15px; background: rgba(255, 255, 255, 0.02); padding: 10px; border-radius: 6px; font-size: 11px; border: 1px solid rgba(255,255,255,0.03);">
          <div>Eko: <strong style="color: var(--text-primary);">Rp{{ formatPrice(getRecommendation(kw.id).low_price) }}</strong></div>
          <div>Opt: <strong style="color: #10b981; font-weight: 700;">Rp{{ formatPrice(getRecommendation(kw.id).optimal_price) }}</strong></div>
          <div>Prem: <strong style="color: var(--text-primary);">Rp{{ formatPrice(getRecommendation(kw.id).high_price) }}</strong></div>
        </div>
        <div v-else-if="activeKeywordId !== kw.id && !optimizingIds.includes(kw.id)" style="margin-top: 15px; font-size: 11px; color: var(--text-muted); font-style: italic;">
          ⚠️ Model belum dilatih. Klik kartu untuk optimasi AI.
        </div>
        <div v-else-if="activeKeywordId !== kw.id && optimizingIds.includes(kw.id)" style="margin-top: 15px; font-size: 11px; color: var(--color-accent); font-style: italic; display: flex; align-items: center; gap: 8px;">
          <div class="spinner" style="width: 12px; height: 12px; border-width: 2px;"></div>
          <span>Sedang mengoptimasi di latar belakang...</span>
        </div>

        <!-- Card Body (Only displayed in Expanded Mode) -->
        <div v-if="activeKeywordId === kw.id" style="margin-top: 20px;">
          <!-- Case A: Optimized data exists -->
          <div v-if="getRecommendation(kw.id) && !optimizingIds.includes(kw.id)">
            <!-- Sub-case A1: Succeeded (price > 0) -->
            <div v-if="getRecommendation(kw.id).optimal_price > 0">
              <div class="price-rec-columns" style="margin-bottom: 20px;">
                <!-- Low Price (Ekonomis) -->
                <div class="price-col low">
                  <div class="price-col-title">Ekonomis (P25)</div>
                  <div class="price-col-value">Rp{{ formatPrice(getRecommendation(kw.id).low_price) }}</div>
                  <div class="price-col-desc">Cocok untuk penetrasi cepat & pembeli sensitif harga.</div>
                </div>

                <!-- Optimal Price (Rekomendasi AI) -->
                <div class="price-col optimal">
                  <div class="price-col-title">Optimal (P50)</div>
                  <div class="price-col-value">Rp{{ formatPrice(getRecommendation(kw.id).optimal_price) }}</div>
                  <div class="price-col-desc">Titik keseimbangan terbaik profit & volume penjualan.</div>
                </div>

                <!-- High Price (Premium) -->
                <div class="price-col high">
                  <div class="price-col-title">Premium (P75)</div>
                  <div class="price-col-value">Rp{{ formatPrice(getRecommendation(kw.id).high_price) }}</div>
                  <div class="price-col-desc">Harga optimal bagi produk & toko bereputasi prima.</div>
                </div>
              </div>

              <!-- Recommendation Footer Stats (CSS Grid Dashboard) -->
              <div class="metrics-grid">
                <!-- Col 1: R² -->
                <div class="metrics-grid-cell">
                  <span class="metrics-grid-label">Tingkat Keyakinan (R²)</span>
                  <strong style="color: var(--color-success);" class="metrics-grid-value">{{ getRecommendation(kw.id).confidence_score.toFixed(1) }}%</strong>
                </div>
                
                <!-- Col 2: MAE -->
                <div class="metrics-grid-cell">
                  <span class="metrics-grid-label">MAE</span>
                  <strong class="metrics-grid-value">{{ parseMetrics(getRecommendation(kw.id).log_output)?.mae || '-' }}</strong>
                </div>
                
                <!-- Col 3: MAPE -->
                <div class="metrics-grid-cell">
                  <span class="metrics-grid-label">MAPE</span>
                  <strong class="metrics-grid-value">{{ parseMetrics(getRecommendation(kw.id).log_output)?.mape || '-' }}</strong>
                </div>
                
                <!-- Col 4: RMSE -->
                <div class="metrics-grid-cell">
                  <span class="metrics-grid-label">RMSE</span>
                  <strong class="metrics-grid-value">{{ parseMetrics(getRecommendation(kw.id).log_output)?.rmse || '-' }}</strong>
                </div>
                
                <!-- Col 5: Update Timestamp (Spans both rows on desktop) -->
                <div class="metrics-grid-update">
                  <span class="metrics-grid-label">Terakhir Di-update</span>
                  <strong class="metrics-grid-value" style="color: var(--text-secondary);">{{ formatDateTime(getRecommendation(kw.id).updated_at) }}</strong>
                </div>

                <!-- Row 2 Col 1: n_estimators -->
                <div class="metrics-grid-cell row-divider">
                  <span class="metrics-grid-label">n_estimators (Pohon)</span>
                  <strong style="color: #60a5fa;" class="metrics-grid-value font-mono">{{ parseBestParams(getRecommendation(kw.id).log_output)?.n_estimators || '-' }}</strong>
                </div>
                
                <!-- Row 2 Col 2: max_depth -->
                <div class="metrics-grid-cell row-divider">
                  <span class="metrics-grid-label">max_depth (Kedalaman)</span>
                  <strong style="color: #60a5fa;" class="metrics-grid-value font-mono">{{ parseBestParams(getRecommendation(kw.id).log_output)?.max_depth || '-' }}</strong>
                </div>
                
                <!-- Row 2 Col 3: learning_rate -->
                <div class="metrics-grid-cell row-divider">
                  <span class="metrics-grid-label">learning_rate (Laju)</span>
                  <strong style="color: #60a5fa;" class="metrics-grid-value font-mono">{{ parseBestParams(getRecommendation(kw.id).log_output)?.learning_rate || '-' }}</strong>
                </div>
                
                <!-- Row 2 Col 4: subsample -->
                <div class="metrics-grid-cell row-divider">
                  <span class="metrics-grid-label">subsample (Sampel)</span>
                  <strong style="color: #60a5fa;" class="metrics-grid-value font-mono">{{ parseBestParams(getRecommendation(kw.id).log_output)?.subsample || '-' }}</strong>
                </div>
              </div>

              <!-- Normalization & Cleaning Descriptive Stats Panel -->
              <div style="margin-bottom: 20px;">
                <div 
                  @click.stop="toggleNormStats(kw.id)" 
                  style="display: flex; align-items: center; justify-content: space-between; font-size: 11px; color: var(--text-secondary); cursor: pointer; border: 1px solid var(--border-color); padding: 8px 12px; border-radius: 6px; background: rgba(255, 255, 255, 0.01);"
                  class="logs-header-btn"
                >
                  <span style="font-weight: 600; display: flex; align-items: center; gap: 6px;">
                    🧹 Statistik Deskriptif Dataset Bersih (Normalisasi AI)
                  </span>
                  <span style="font-size: 9px; color: var(--text-muted);">
                    {{ expandedNormIds.includes(kw.id) ? 'Sembunyikan Statistik ▲' : 'Tampilkan Statistik ▼' }}
                  </span>
                </div>
                
                <div 
                  v-if="expandedNormIds.includes(kw.id)" 
                  style="background: var(--bg-main); border: 1px solid var(--border-color); border-top: none; border-radius: 0 0 6px 6px; padding: 15px; overflow-x: auto;"
                >
                  <!-- Ringkasan Penyaringan Data -->
                  <div style="display: flex; gap: 15px; font-size: 11px; margin-bottom: 12px; border-bottom: 1px solid var(--border-color); padding-bottom: 10px; color: var(--text-secondary);">
                    <div>Raw Dataset: <strong>{{ getNormalizedStats(kw.keyword).totalRaw }}</strong></div>
                    <div>Clean Dataset (Latih): <strong style="color: #10b981;">{{ getNormalizedStats(kw.keyword).totalClean }}</strong></div>
                    <div>Data Dibuang: <strong style="color: var(--color-danger);">{{ getNormalizedStats(kw.keyword).totalRemoved }} ({{ getNormalizedStats(kw.keyword).removedPercent }}%)</strong></div>
                  </div>
                  
                  <!-- Tabel Statistik Deskriptif Bersih -->
                  <table style="width: 100%; font-size: 10px; text-align: left; border-collapse: collapse; color: var(--text-secondary);">
                    <thead>
                      <tr style="border-bottom: 1px solid var(--border-color); color: var(--text-primary); font-weight: 600;">
                        <th style="padding: 4px 0;">Variabel</th>
                        <th style="padding: 4px 0;">Min</th>
                        <th style="padding: 4px 0;">Max</th>
                        <th style="padding: 4px 0;">Rata-rata</th>
                        <th style="padding: 4px 0;">Std Dev (σ)</th>
                      </tr>
                    </thead>
                    <tbody>
                      <tr style="border-bottom: 1px dashed rgba(255,255,255,0.05);">
                        <td style="padding: 6px 0; font-weight: 600; color: var(--text-primary);">Harga Jual</td>
                        <td>Rp{{ formatPrice(getNormalizedStats(kw.keyword).price.min) }}</td>
                        <td>Rp{{ formatPrice(getNormalizedStats(kw.keyword).price.max) }}</td>
                        <td>Rp{{ formatPrice(getNormalizedStats(kw.keyword).price.mean) }}</td>
                        <td>Rp{{ formatPrice(getNormalizedStats(kw.keyword).price.stdDev) }}</td>
                      </tr>
                      <tr style="border-bottom: 1px dashed rgba(255,255,255,0.05);">
                        <td style="padding: 6px 0; font-weight: 600; color: var(--text-primary);">Stok Unit</td>
                        <td>{{ getNormalizedStats(kw.keyword).stock.min }} Pcs</td>
                        <td>{{ getNormalizedStats(kw.keyword).stock.max }} Pcs</td>
                        <td>{{ getNormalizedStats(kw.keyword).stock.mean.toFixed(1) }} Pcs</td>
                        <td>{{ getNormalizedStats(kw.keyword).stock.stdDev.toFixed(1) }} Pcs</td>
                      </tr>
                      <tr>
                        <td style="padding: 6px 0; font-weight: 600; color: var(--text-primary);">Rating Produk</td>
                        <td>{{ getNormalizedStats(kw.keyword).productRating.min.toFixed(1) }} ⭐</td>
                        <td>{{ getNormalizedStats(kw.keyword).productRating.max.toFixed(1) }} ⭐</td>
                        <td>{{ getNormalizedStats(kw.keyword).productRating.mean.toFixed(2) }} ⭐</td>
                        <td>{{ getNormalizedStats(kw.keyword).productRating.stdDev.toFixed(2) }} ⭐</td>
                      </tr>
                    </tbody>
                  </table>
                </div>
              </div>

              <!-- Feature Importance Horizontal Bar Chart -->
              <div v-if="hasFeatureImportances(kw.id)" style="margin-bottom: 20px;">
                <div style="border: 1px solid var(--border-color); padding: 15px; border-radius: 8px; background: rgba(255, 255, 255, 0.01);">
                  <div style="font-weight: 700; font-size: 12px; color: var(--text-primary); margin-bottom: 12px; display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: 8px;">
                    <div style="display: flex; align-items: center; gap: 6px;">
                      📊 Tingkat Kepentingan Fitur XGBoost (Feature Importance)
                    </div>
                    <button 
                      type="button" 
                      @click.stop="downloadFeatureImportanceChart(kw.id)" 
                      style="background-color: var(--color-success); color: white; border: none; padding: 4px 8px; border-radius: 4px; font-size: 9px; font-weight: 600; cursor: pointer; display: flex; align-items: center; gap: 4px; font-family: inherit;"
                    >
                      📥 Unduh PNG
                    </button>
                  </div>
                  <apexchart 
                    :ref="el => { if (el) chartRefs[kw.id] = el }"
                    :key="theme"
                    type="bar" 
                    height="280" 
                    :options="getChartOptions(kw.id)" 
                    :series="getChartSeries(kw.id)"
                  ></apexchart>
                </div>
              </div>
            </div>
            
            <!-- Sub-case A2: Failed (price == 0) -->
            <div v-else style="background: rgba(239, 68, 68, 0.04); border: 1px dashed rgba(239, 68, 68, 0.3); border-radius: 6px; padding: 15px; text-align: center; margin-bottom: 20px; font-size: 12px; color: var(--text-secondary); line-height: 1.4;">
              <p style="margin: 0 0 8px 0; font-weight: 600; color: var(--color-danger);">❌ Optimasi Model Python Gagal</p>
              <p style="margin: 0; font-size: 11px;">Silakan buka <strong>Console Logs Terminal</strong> di bawah untuk membaca pesan kegagalan dari eksekusi Python.</p>
            </div>
          </div>

          <!-- Case B: Unoptimized Warning -->
          <div v-else-if="!optimizingIds.includes(kw.id)" style="background: rgba(239, 68, 68, 0.05); border: 1px dashed rgba(239, 68, 68, 0.2); border-radius: 6px; padding: 15px; text-align: center; margin-bottom: 20px; font-size: 12px; color: var(--text-secondary); line-height: 1.4;">
            ⚠️ Model XGBoost belum dilatih untuk kata kunci ini. Silakan jalankan analisis optimasi AI agar rentang harga pasar dapat dikalkulasi secara akurat.
          </div>

          <!-- Case C: Running Spinner -->
          <div v-else style="display: flex; flex-direction: column; align-items: center; justify-content: center; height: 160px; margin-bottom: 20px;">
            <div class="spinner" style="margin-bottom: 12px;"></div>
            <span style="font-size: 12px; color: var(--text-secondary);">Mempersiapkan dataset & melatih XGBoost...</span>
          </div>

          <!-- Expandable Console Logs Terminal -->
          <div v-if="getRecommendation(kw.id) && getRecommendation(kw.id).log_output" style="margin-bottom: 20px;">
            <div 
              @click.stop="toggleLogs(kw.id)" 
              style="display: flex; align-items: center; justify-content: space-between; font-size: 11px; color: var(--text-secondary); cursor: pointer; border: 1px solid var(--border-color); padding: 8px 12px; border-radius: 6px; background: rgba(255, 255, 255, 0.01);"
              class="logs-header-btn"
            >
              <span style="font-weight: 600; display: flex; align-items: center; gap: 6px;">
                <span style="font-size: 8px; width: 8px; height: 8px; background: #10b981; border-radius: 50%; display: inline-block;"></span>
                Console Logs Terminal
              </span>
              <span style="font-size: 9px; color: var(--text-muted);">
                {{ expandedLogsIds.includes(kw.id) ? 'Sembunyikan Logs ▲' : 'Tampilkan Logs ▼' }}
              </span>
            </div>
            
            <div 
              v-if="expandedLogsIds.includes(kw.id)" 
              style="background: #070b13; border: 1px solid var(--border-color); border-top: none; border-radius: 0 0 6px 6px; padding: 12px; max-height: 180px; overflow-y: auto; font-family: 'Consolas', 'Monaco', 'Courier New', monospace; font-size: 10px; color: #38bdf8; line-height: 1.5; white-space: pre-wrap; text-align: left;"
            >
              {{ getRecommendation(kw.id).log_output }}
            </div>
          </div>

          <!-- Optimize Button Action -->
          <div style="display: flex; justify-content: space-between; align-items: center; gap: 12px;">
            <!-- Left side: Download CSV Link -->
            <div>
              <a 
                v-if="kw.total_products > 0"
                :href="`${API_BASE}/ml/dataset/download?keyword_id=${kw.id}&clean=true&token=${getToken()}`"
                download
                style="display: inline-flex; align-items: center; gap: 6px; font-size: 12px; color: var(--text-primary); text-decoration: none; font-weight: 600; border: 1px solid var(--border-color); padding: 8px 16px; border-radius: 6px; background: rgba(255,255,255,0.02); transition: all 0.2s ease;"
                class="download-btn-link"
                @click.stop
              >
                📥 Download Dataset (SPSS)
              </a>
            </div>

            <!-- Right side: Retrain / Train Button -->
            <div style="display: flex; gap: 8px;">
              <UiButton 
                variant="secondary" 
                @click.stop="activeKeywordId = null"
                style="font-size: 12px; padding: 8px 16px;"
              >
                Tutup Detail
              </UiButton>
              <UiButton 
                variant="primary" 
                :disabled="kw.total_products < 1 || optimizingIds.includes(kw.id)"
                @click.stop="runOptimization(kw.id, kw.keyword)"
                style="font-size: 12px; padding: 8px 16px;"
              >
                ⚡ {{ getRecommendation(kw.id) ? 'Retrain Model AI' : 'Jalankan Optimasi AI' }}
              </UiButton>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onBeforeUnmount, inject } from 'vue'
import axios from 'axios'
import { usePriceBoost } from '../composables/usePriceBoost'
import UiButton from '../components/UiButton.vue'
import UiAlert from '../components/UiAlert.vue'
import UiSpinner from '../components/UiSpinner.vue'

const theme = inject('theme', ref('dark'))

const {
  products,
  fetchProducts,
  keywords,
  keywordsLoading: loadingKeywords,
  fetchKeywords,
  formatPrice,
  API_BASE
} = usePriceBoost()

const recommendations = ref([])
const chartRefs = ref({})
const optimizingIds = ref([])
const expandedLogsIds = ref([])
const expandedNormIds = ref([])
const activeKeywordId = ref(null)
const globalError = ref('')
const globalSuccess = ref('')

const toggleNormStats = (keywordId) => {
  if (expandedNormIds.value.includes(keywordId)) {
    expandedNormIds.value = expandedNormIds.value.filter(id => id !== keywordId)
  } else {
    expandedNormIds.value.push(keywordId)
  }
}

const getNormalizedStats = (keywordName) => {
  // Fetch detailed products belonging to this keyword
  const kwProducts = products.value.filter(p => p.keyword_name === keywordName && p.has_detail)
  const totalRaw = kwProducts.length
  
  // Clean products exclude outliers to match the actual training dataset used by Python ML and Go backend
  const cleanProducts = kwProducts.filter(p => !p.quality_flags || !p.quality_flags.includes('outlier'))
  const totalClean = cleanProducts.length
  const totalRemoved = totalRaw - totalClean
  const removedPercent = totalRaw > 0 ? Math.round((totalRemoved / totalRaw) * 100) : 0

  const calc = (arr, valGetter) => {
    const values = arr.map(valGetter).filter(v => v !== undefined && v !== null && !isNaN(v))
    const n = values.length
    if (n === 0) {
      return { n: 0, min: 0, max: 0, mean: 0, stdDev: 0 }
    }
    const min = Math.min(...values)
    const max = Math.max(...values)
    const sum = values.reduce((s, v) => s + v, 0)
    const mean = sum / n
    const sqDiffSum = values.reduce((s, v) => s + Math.pow(v - mean, 2), 0)
    const stdDev = Math.sqrt(sqDiffSum / n)
    return { n, min, max, mean, stdDev }
  }

  return {
    totalRaw,
    totalClean,
    totalRemoved,
    removedPercent,
    price: calc(cleanProducts, p => p.price_shown),
    stock: calc(cleanProducts, p => p.total_stock),
    productRating: calc(cleanProducts, p => p.rating),
    shopRating: calc(cleanProducts, p => p.shop_rating)
  }
}

let pollingInterval = null

// Toggle console log terminal visibility
const toggleLogs = (keywordId) => {
  if (expandedLogsIds.value.includes(keywordId)) {
    expandedLogsIds.value = expandedLogsIds.value.filter(id => id !== keywordId)
  } else {
    expandedLogsIds.value.push(keywordId)
  }
}

// Fetch recommendations list from DB
const fetchRecommendations = async () => {
  try {
    const res = await axios.get(`${API_BASE}/ml/recommendations`)
    recommendations.value = res.data.data || []
  } catch (err) {
    console.error('Failed to fetch recommendations:', err)
  }
}

// Find recommendation for specific keyword ID
const getRecommendation = (keywordId) => {
  return recommendations.value.find(r => r.keyword_id === keywordId)
}

// Trigger XGBoost Python training in background
const runOptimization = async (keywordId, keywordName) => {
  globalError.value = ''
  globalSuccess.value = ''
  optimizingIds.value.push(keywordId)
  
  // Auto expand logs container when training starts
  if (!expandedLogsIds.value.includes(keywordId)) {
    expandedLogsIds.value.push(keywordId)
  }
  
  try {
    await axios.post(`${API_BASE}/ml/optimize`, {
      keyword_id: keywordId
    })
    
    // Notify user optimization started
    globalSuccess.value = `Pelatihan model AI XGBoost untuk '${keywordName}' berhasil dijalankan di latar belakang.`
    
    // We will poll database recommendations until this ID has a newer updated_at timestamp
    const initialTime = getRecommendation(keywordId)?.updated_at || ''
    
    let attempts = 0
    const poll = setInterval(async () => {
      attempts++
      await fetchRecommendations()
      
      const current = getRecommendation(keywordId)
      if (current && current.updated_at !== initialTime) {
        // Success: training done!
        clearInterval(poll)
        optimizingIds.value = optimizingIds.value.filter(id => id !== keywordId)
        globalSuccess.value = `Model AI XGBoost untuk '${keywordName}' sukses diperbarui dengan tingkat keyakinan ${current.confidence_score.toFixed(1)}%!`
      }
      
      // Stop polling after 15 attempts (30 seconds) to avoid infinite loops
      if (attempts >= 15) {
        clearInterval(poll)
        optimizingIds.value = optimizingIds.value.filter(id => id !== keywordId)
        globalError.value = `Proses optimasi untuk '${keywordName}' memakan waktu terlalu lama. Silakan periksa log terminal backend Go untuk detail kegagalan.`
      }
    }, 2000)
    
  } catch (err) {
    console.error('Failed to trigger ML optimization:', err)
    optimizingIds.value = optimizingIds.value.filter(id => id !== keywordId)
    globalError.value = err.response?.data?.error || `Gagal menjalankan modul optimasi AI untuk '${keywordName}'.`
  }
}

const formatDateTime = (dateStr) => {
  if (!dateStr) return '-'
  const d = new Date(dateStr)
  return d.toLocaleDateString('id-ID', { month: 'short', day: 'numeric' }) + ' ' + 
         d.toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit', second: '2-digit' })
}

const parseMetrics = (logOutput) => {
  if (!logOutput) return null
  const maeMatch = logOutput.match(/MAE \(Mean Absolute Error\)\s*:\s*(Rp[\d,.]+)/i)
  const rmseMatch = logOutput.match(/RMSE \(Root Mean Sq\. Error\)\s*:\s*(Rp[\d,.]+)/i)
  const mapeMatch = logOutput.match(/MAPE \(Mean Abs\. Pct\. Error\)\s*:\s*([\d.]+%)/i)
  
  if (!maeMatch && !rmseMatch && !mapeMatch) return null

  return {
    mae: maeMatch ? maeMatch[1] : '-',
    rmse: rmseMatch ? rmseMatch[1] : '-',
    mape: mapeMatch ? mapeMatch[1] : '-'
  }
}

const parseBestParams = (logOutput) => {
  if (!logOutput) return null
  
  // Look for GridSearchCV best parameters: Best parameters: {'learning_rate': 0.1, 'max_depth': 3, 'n_estimators': 50, 'subsample': 0.8}
  const match = logOutput.match(/Best parameters:\s*(\{.*\})/i)
  if (match) {
    try {
      // Replace single quotes with double quotes for valid JSON parsing
      const jsonStr = match[1].replace(/'/g, '"')
      const params = JSON.parse(jsonStr)
      return {
        learning_rate: params.learning_rate !== undefined ? params.learning_rate : '-',
        max_depth: params.max_depth !== undefined ? params.max_depth : '-',
        n_estimators: params.n_estimators !== undefined ? params.n_estimators : '-',
        subsample: params.subsample !== undefined ? params.subsample : '-'
      }
    } catch (e) {
      console.error("Failed to parse best parameters JSON:", e)
    }
  }
  
  // Fallback check if it was small dataset (< 20 products)
  if (logOutput.includes("WARNING: Jumlah produk terdaftar") || logOutput.includes("Menggunakan default parameter")) {
    return {
      learning_rate: 0.1,
      max_depth: 3,
      n_estimators: 30,
      subsample: 1.0
    }
  }
  
  return null
}

const hasFeatureImportances = (keywordId) => {
  const rec = getRecommendation(keywordId)
  if (!rec || !rec.feature_importances) return false
  try {
    const parsed = typeof rec.feature_importances === 'string' ? JSON.parse(rec.feature_importances) : rec.feature_importances
    return Object.keys(parsed).length > 0
  } catch (e) {
    return false
  }
}

const getFeatureLabel = (key) => {
  const labels = {
    'total_rating_count': 'Volume Ulasan',
    'total_stock': 'Stok Gudang',
    'total_variants': 'Jumlah Varian',
    'rating': 'Rating Rata-rata',
    'min_order': 'Min Order',
    'condition_val': 'Kondisi Barang',
    'rating_star_5': 'Ulasan Bintang 5',
    'rating_star_4': 'Ulasan Bintang 4',
    'rating_star_3': 'Ulasan Bintang 3',
    'rating_star_2': 'Ulasan Bintang 2',
    'rating_star_1': 'Ulasan Bintang 1'
  }
  return labels[key] || key
}

const getChartSeries = (keywordId) => {
  const rec = getRecommendation(keywordId)
  if (!rec || !rec.feature_importances) return []
  try {
    const parsed = typeof rec.feature_importances === 'string' ? JSON.parse(rec.feature_importances) : rec.feature_importances
    const sorted = Object.entries(parsed)
      .map(([key, val]) => ({ name: getFeatureLabel(key), val: val * 100 }))
      .sort((a, b) => b.val - a.val)
    
    return [{
      name: 'Tingkat Kepentingan (%)',
      data: sorted.map(item => parseFloat(item.val.toFixed(1)))
    }]
  } catch (e) {
    return []
  }
}

const getChartOptions = (keywordId) => {
  const rec = getRecommendation(keywordId)
  if (!rec || !rec.feature_importances) return {}
  try {
    const parsed = typeof rec.feature_importances === 'string' ? JSON.parse(rec.feature_importances) : rec.feature_importances
    const sortedCategories = Object.entries(parsed)
      .map(([key, val]) => ({ name: getFeatureLabel(key), val }))
      .sort((a, b) => b.val - a.val)
      .map(item => item.name)

    const labelColor = theme.value === 'light' ? '#4b5563' : '#a1a1aa'

    return {
      chart: {
        id: 'feature-importance-chart-' + keywordId,
        type: 'bar',
        toolbar: { show: true },
        background: 'transparent',
        foreColor: labelColor
      },
      plotOptions: {
        bar: {
          horizontal: true,
          borderRadius: 4,
          barHeight: '60%',
          distributed: true
        }
      },
      colors: ['#3b82f6', '#10b981', '#f59e0b', '#ec4899', '#8b5cf6', '#6366f1', '#14b8a6', '#f43f5e', '#06b6d4', '#84cc16', '#a855f7'],
      dataLabels: {
        enabled: true,
        formatter: (val) => `${val}%`,
        style: {
          fontSize: '10px',
          fontWeight: 'bold',
          colors: ['#ffffff']
        }
      },
      xaxis: {
        categories: sortedCategories,
        labels: {
          style: { colors: labelColor },
          formatter: (val) => `${val}%`
        }
      },
      yaxis: {
        labels: {
          style: { colors: labelColor, fontSize: '11px', fontWeight: 600 }
        }
      },
      grid: {
        borderColor: theme.value === 'light' ? 'rgba(0, 0, 0, 0.08)' : 'rgba(255, 255, 255, 0.05)',
        xaxis: { lines: { show: true } }
      },
      tooltip: {
        theme: theme.value,
        y: { formatter: (val) => `${val}%` }
      },
      legend: { show: false }
    }
  } catch (e) {
    return {}
  }
}

const downloadFeatureImportanceChart = (keywordId) => {
  const chartId = 'feature-importance-chart-' + keywordId
  console.log(`[PriceRecommendations] Tombol unduh PNG diklik untuk Keyword ID: ${keywordId}`)
  
  const chartComponent = chartRefs.value[keywordId]
  console.log(`[PriceRecommendations] Status Component Ref:`, chartComponent ? 'Ditemukan' : 'Tidak Ditemukan')
  
  if (chartComponent && chartComponent.chart) {
    console.log(`[PriceRecommendations] Status Instance Raw Chart: Ditemukan. Menghasilkan Data URI...`)
    
    chartComponent.chart.dataURI().then(({ imgURI }) => {
      console.log(`[PriceRecommendations] Sukses: Data URI berhasil digenerate. Memulai download...`)
      
      const downloadLink = document.createElement('a')
      downloadLink.href = imgURI
      downloadLink.download = `feature-importance-keyword-${keywordId}.png`
      document.body.appendChild(downloadLink)
      downloadLink.click()
      document.body.removeChild(downloadLink)
      
      console.log(`[PriceRecommendations] Sukses: Download dipicu dengan nama berkas 'feature-importance-keyword-${keywordId}.png'`)
    }).catch(err => {
      console.error(`[PriceRecommendations] ERROR: Gagal generate Data URI dari chart:`, err)
    })
  } else {
    console.error(`[PriceRecommendations] ERROR: Komponen chart untuk ID ${keywordId} atau properti .chart-nya tidak ditemukan.`, chartComponent)
  }
}

const getToken = () => {
  return localStorage.getItem('token') || ''
}

onMounted(async () => {
  await fetchKeywords()
  await fetchProducts()
  await fetchRecommendations()
  
  // Keep recommendations synced in background every 10 seconds
  pollingInterval = setInterval(fetchRecommendations, 10000)
})

onBeforeUnmount(() => {
  if (pollingInterval) clearInterval(pollingInterval)
})
</script>

<style scoped>
.keyword-opt-card {
  background: var(--bg-card);
  border: 1px solid var(--border-color);
  border-radius: 12px;
  padding: 24px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.15);
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  cursor: pointer;
  grid-column: span 1;
}

.keyword-opt-card.is-expanded {
  grid-column: 1 / -1;
  cursor: default;
}

.keyword-opt-card:not(.is-expanded):hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 30px rgba(0, 0, 0, 0.25);
  border-color: var(--color-accent);
}

.badge-opt {
  font-size: 10px;
  font-weight: 700;
  padding: 4px 8px;
  border-radius: 4px;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  display: inline-block;
}

.badge-opt.success {
  background: rgba(16, 185, 129, 0.1);
  color: var(--color-success);
  border: 1px solid rgba(16, 185, 129, 0.2);
}

.badge-opt.danger {
  background: rgba(239, 68, 68, 0.1);
  color: var(--color-danger);
  border: 1px solid rgba(239, 68, 68, 0.2);
}

.badge-opt.loading {
  background: rgba(59, 130, 246, 0.1);
  color: var(--color-accent);
  border: 1px solid rgba(59, 130, 246, 0.2);
}

.price-rec-columns {
  display: flex;
  gap: 12px;
}

.price-col {
  flex: 1;
  border-radius: 8px;
  padding: 14px;
  text-align: center;
  border: 1px solid var(--border-color);
  transition: transform 0.15s ease;
}

.price-col:hover {
  transform: scale(1.02);
}

.price-col.low {
  background: rgba(16, 185, 129, 0.03);
  border-color: rgba(16, 185, 129, 0.15);
}

.price-col.optimal {
  background: rgba(99, 102, 241, 0.04);
  border-color: rgba(99, 102, 241, 0.25);
  box-shadow: inset 0 0 10px rgba(99, 102, 241, 0.05);
}

.price-col.high {
  background: rgba(245, 158, 11, 0.03);
  border-color: rgba(245, 158, 11, 0.15);
}

.price-col-title {
  font-size: 10px;
  font-weight: 700;
  text-transform: uppercase;
  color: var(--text-muted);
  margin-bottom: 6px;
  letter-spacing: 0.05em;
}

.price-col.low .price-col-title {
  color: var(--color-success);
}

.price-col.optimal .price-col-title {
  color: var(--color-accent);
}

.price-col.high .price-col-title {
  color: #f59e0b;
}

.price-col-value {
  font-size: 16px;
  font-weight: 800;
  font-family: 'Outfit', sans-serif;
  color: var(--text-primary);
  margin-bottom: 6px;
}

.price-col-desc {
  font-size: 9px;
  color: var(--text-secondary);
  line-height: 1.3;
}

.download-btn-link:hover {
  background: rgba(255, 255, 255, 0.08) !important;
  border-color: var(--color-primary) !important;
  color: var(--color-primary) !important;
}

.metrics-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr) auto;
  gap: 12px 20px;
  border-top: 1px solid var(--border-color);
  padding-top: 16px;
  margin-bottom: 20px;
  font-size: 11px;
  align-items: center;
}

.metrics-grid-cell {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.metrics-grid-label {
  color: var(--text-muted);
  font-size: 9px;
  text-transform: uppercase;
  letter-spacing: 0.5px;
}

.metrics-grid-value {
  font-size: 12px;
  color: var(--text-primary);
  font-weight: 700;
}

.metrics-grid-update {
  grid-row: span 2;
  justify-self: end;
  text-align: right;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.row-divider {
  border-top: 1px dashed rgba(255, 255, 255, 0.05);
  padding-top: 8px;
}

@media (max-width: 768px) {
  .price-rec-columns {
    flex-direction: column;
    gap: 16px;
  }
  .keyword-opt-card {
    padding: 16px !important;
  }
  .keyword-opt-card.is-expanded {
    grid-column: span 1 !important;
  }
  .metrics-grid {
    grid-template-columns: repeat(2, 1fr) !important;
    gap: 16px !important;
  }
  .metrics-grid-update {
    grid-column: span 2 !important;
    grid-row: auto !important;
    justify-self: start !important;
    text-align: left !important;
  }
  .row-divider {
    border-top: none !important;
    padding-top: 0 !important;
  }
}

:deep(.apexcharts-toolbar) {
  display: none !important;
}
</style>
