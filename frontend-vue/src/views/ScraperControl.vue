<template>
  <div>
    <!-- Page Header -->
    <div class="page-header">
      <h1 class="page-title">Kontrol Scraper</h1>
      <p class="page-subtitle">Pusat kendali scraping data Tokopedia dan manajemen session cookie.</p>
    </div>

    <!-- 1. Top Section: Compact Session status -->
    <UiCard style="margin-bottom: 24px; padding: 16px 24px;">
      <div style="display: flex; justify-content: space-between; align-items: center; flex-wrap: wrap; gap: 15px;">
        <div style="display: flex; align-items: center; gap: 12px;">
          <div>
            <div style="font-weight: 600; font-size: 14px;">Status Session Cookie Tokopedia</div>
            <div style="font-size: 11px; color: var(--text-muted);">
              {{ sessionActive ? `Aktif (Diperbarui: ${formatDate(lastSessionUpdated)})` : 'Session kosong / kedaluwarsa' }}
            </div>
          </div>
        </div>
        
        <div style="display: flex; align-items: center; gap: 12px;">
          <UiBadge :type="sessionActive ? 'cheap' : 'expensive'">
            {{ sessionActive ? 'Aktif' : 'Tidak Aktif' }}
          </UiBadge>
          <UiButton variant="secondary" @click="toggleCookieInput" style="padding: 6px 12px; font-size: 12px;">
            {{ showCookieInput ? 'Tutup Pengaturan' : 'Update Cookies' }}
          </UiButton>
        </div>
      </div>

      <!-- Collapse Cookie Form -->
      <div v-if="showCookieInput" style="margin-top: 15px; border-top: 1px solid var(--border-color); padding-top: 15px;">
        <form @submit.prevent="saveSession">
          <div style="font-size: 11px; color: var(--text-secondary); font-weight: 600; margin-bottom: 6px; text-align: left;">
            ✍️ Edit / Tempel JSON Cookie (Live Formatting & Colors):
          </div>
          
          <div class="live-json-editor-container">
            <textarea 
              v-model="sessionInput.cookies" 
              @scroll="syncScroll"
              class="live-json-textarea"
              placeholder='Paste JSON cookie di sini. Contoh: [{"name": "_SID_Tokopedia_", "value": "..."}]'
              required
            ></textarea>
            <pre 
              v-html="liveHighlightedCookies" 
              class="live-json-highlight-pre"
            ></pre>
          </div>

          <div style="display: flex; justify-content: flex-end; gap: 10px; margin-top: 10px;">
            <UiButton 
              type="button" 
              variant="secondary" 
              @click="formatEditorJSON" 
              style="padding: 8px 16px; font-size: 13px;"
            >
              🎨 Format JSON
            </UiButton>
            <UiButton 
              type="submit" 
              variant="primary" 
              :loading="sessionLoading" 
              style="padding: 8px 16px; font-size: 13px;"
            >
              Simpan Cookies
            </UiButton>
          </div>
        </form>
        <UiAlert v-if="sessionMessage" :type="sessionSuccess ? 'success' : 'error'" style="margin-top: 10px;">
          <p>{{ sessionMessage }}</p>
        </UiAlert>
      </div>
    </UiCard>

    <!-- 2. Grid for the two scraping cards -->
    <div class="grid-2" style="margin-bottom: 24px;">
      <!-- Card 1: Scrap Search Produk -->
      <UiCard title="Scrap Search Produk" style="display: flex; flex-direction: column; height: 100%;">
        <p style="font-size: 12px; color: var(--text-secondary); margin-bottom: 20px; line-height: 1.5;">
          Tahap 1: Masukkan kata kunci untuk mencari dan mendaftarkan list produk dasar ke database.
        </p>

        <form @submit.prevent="startSearchScraping" style="display: flex; flex-direction: column; justify-content: space-between; flex: 1;">
          <div>
            <div style="display: grid; grid-template-columns: 2fr 1fr; gap: 16px; margin-bottom: 16px;">
              <UiInput 
                id="keyword"
                v-model="scraperInput.keyword"
                label="Kata Kunci"
                placeholder="Contoh: sepatu bola, rtx 4060..."
                required
              />
              <UiInput 
                id="pages"
                v-model.number="scraperInput.pages"
                type="number" 
                label="Halaman"
                min="1" 
                max="100"
                required
              />
            </div>

            <!-- Estimasi hasil scraping (Plain Text) -->
            <div style="font-size: 12px; color: var(--text-secondary); margin-bottom: 16px;">
              Estimasi jumlah hasil: <strong style="color: var(--color-accent);">~{{ (scraperInput.pages || 1) * 60 }} produk</strong> (asumsi ~60 produk/halaman)
            </div>

            <UiAlert v-if="scraperMessage" :type="scraperSuccess ? 'success' : 'error'" style="margin-bottom: 15px;">
              <p>{{ scraperMessage }}</p>
            </UiAlert>
          </div>

          <UiButton 
            type="submit" 
            variant="primary" 
            :loading="scrapingLoading"
            :disabled="!sessionActive"
            style="width: 100%; margin-top: 20px;"
          >
            Cari & Daftar Produk
          </UiButton>
        </form>
      </UiCard>

      <!-- Card 2: Scrap Detail Produk -->
      <UiCard title="Scrap Detail Produk" style="display: flex; flex-direction: column; height: 100%;">
        
        <p style="font-size: 12px; color: var(--text-secondary); margin-bottom: 20px; line-height: 1.5;">
          Tahap 2: Pilih kata kunci kategori, masukkan jumlah batas limit produk, lalu tarik detail PDP HTML (spesifikasi, ulasan, toko) secara asinkron.
        </p>

        <form @submit.prevent="triggerDetailScrapingByLimit" style="display: flex; flex-direction: column; justify-content: space-between; flex: 1;">
          <div>
            <!-- Dropdown Filter Keyword Category for Card 2 -->
            <UiSelect 
              id="selectedKeywordFilter" 
              v-model="selectedKeywordFilter" 
              label="Pilih Kata Kunci Kategori"
              required
            >
              <option value="" disabled>-- Pilih Kata Kunci --</option>
              <option v-for="kw in keywords" :key="kw.id" :value="kw.id">
                {{ kw.keyword }} (Pending: {{ kw.total_products - kw.detailed_products }})
              </option>
            </UiSelect>

            <!-- Limit Input -->
            <UiInput 
              id="detailScrapeLimit"
              v-model.number="detailScrapeLimit"
              type="number"
              label="Jumlah Produk yang Akan Ditarik"
              min="1"
              required
              style="margin-top: 16px;"
            />

            <UiAlert v-if="detailMessage" :type="detailSuccess ? 'success' : 'error'" style="margin-top: 15px; margin-bottom: 15px;">
              <p>{{ detailMessage }}</p>
            </UiAlert>
          </div>

          <UiButton 
            type="submit" 
            variant="primary" 
            style="width: 100%; margin-top: 20px;"
            :loading="detailLoading"
            :disabled="!selectedKeywordFilter || (selectedKeywordStats && selectedKeywordStats.detailed_products === selectedKeywordStats.total_products)"
          >
            Mulai Scraping Detail
          </UiButton>
        </form>
      </UiCard>
    </div>

    <!-- 3. Bottom Section: Search Keywords & Progress Tracker Table (Dynamic Inline Card) -->
    <UiCard 
      :title="viewState === 'list' ? 'Daftar Kata Kunci & Progres Data' : 'Detail Produk Kategori: ' + (selectedKeyword?.keyword || '')"
    >
      <template #header-action>
        <UiButton 
          v-if="viewState === 'details'" 
          variant="secondary" 
          @click="closeDetails"
          style="padding: 6px 12px; font-size: 12px;"
        >
          Kembali ke Daftar
        </UiButton>
      </template>

      <!-- VIEW A: List of keywords -->
      <div v-if="viewState === 'list'">
        <p style="font-size: 12px; color: var(--text-secondary); margin-bottom: 20px; line-height: 1.5;">
          Daftar kata kunci pencarian yang tersimpan di database beserta progres kelengkapan penarikan detail PDP.
        </p>

        <UiSpinner v-if="keywordsLoading" label="Memuat progres kata kunci..." />

        <div v-else-if="keywords.length === 0" style="text-align: center; padding: 40px 20px; border: 1px dashed var(--border-color); border-radius: 8px;">
          <p style="font-size: 12px; color: var(--text-secondary); margin: 0;">Belum ada riwayat kata kunci pencarian.</p>
        </div>

        <div v-else class="table-container" style="margin-top: 0; background: transparent; border: none;">
          <table class="custom-table">
            <thead>
              <tr>
                <th>Kata Kunci</th>
                <th>Terakhir Pencarian</th>
                <th style="width: 300px;">Progres Detail PDP</th>
                <th style="text-align: center; width: 260px;">Aksi Kategori</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="kw in keywords" :key="kw.id">
                <td>
                  <div style="font-weight: 600; font-size: 14px; color: var(--text-primary);">
                    {{ kw.keyword }}
                  </div>
                  <div style="font-size: 11px; color: var(--text-muted); margin-top: 2px;">
                    Database ID: #{{ kw.id }}
                  </div>
                </td>
                <td class="font-mono" style="font-size: 12px; color: var(--text-secondary);">
                  {{ formatDate(kw.created_at) }}
                </td>
                <td>
                  <div style="display: flex; justify-content: space-between; align-items: center; font-size: 12px; margin-bottom: 6px;">
                    <span class="font-mono" style="font-weight: 600; color: var(--text-primary);">
                      {{ kw.detailed_products }} / {{ kw.total_products }}
                    </span>
                    <span style="font-size: 11px; color: var(--text-muted);">
                      {{ kw.total_products > 0 ? Math.round((kw.detailed_products / kw.total_products) * 100) : 0 }}%
                    </span>
                  </div>
                  <div style="width: 100%; height: 6px; background: rgba(255, 255, 255, 0.05); border-radius: 3px; overflow: hidden; display: flex;">
                    <!-- Segmen Layak (Clean) - Hijau -->
                    <div 
                      :style="{ width: (kw.total_products > 0 ? ((kw.valid_products || 0) / kw.total_products) * 100 : 0) + '%' }"
                      style="height: 100%; background-color: #10b981; transition: width 0.3s ease;"
                      title="Layak (Clean)"
                    ></div>
                    <!-- Segmen Pencilan (Outlier) - Oranye -->
                    <div 
                      :style="{ width: (kw.total_products > 0 ? ((kw.outlier_products || 0) / kw.total_products) * 100 : 0) + '%' }"
                      style="height: 100%; background-color: #f59e0b; transition: width 0.3s ease;"
                      title="Pencilan (Outlier)"
                    ></div>
                    <!-- Segmen Pending - Merah -->
                    <div 
                      :style="{ width: (kw.total_products > 0 ? (((kw.pending_products !== undefined ? kw.pending_products : (kw.total_products - kw.detailed_products)) || 0) / kw.total_products) * 100 : 0) + '%' }"
                      style="height: 100%; background-color: #ef4444; transition: width 0.3s ease;"
                      title="Pending"
                    ></div>
                  </div>
                  <!-- Sub-label kelayakan data untuk kepatuhan skripsi -->
                  <div style="display: flex; gap: 8px; font-size: 10px; color: var(--text-muted); margin-top: 6px;">
                    <span>Layak (Clean): <strong style="color: #10b981;">{{ kw.valid_products || 0 }}</strong></span>
                    <span style="color: rgba(255,255,255,0.1);">|</span>
                    <span>Pencilan (Outlier): <strong style="color: #f59e0b;">{{ kw.outlier_products || 0 }}</strong></span>
                    <span style="color: rgba(255,255,255,0.1);">|</span>
                    <span>Pending: <strong style="color: #ef4444;">{{ kw.pending_products || 0 }}</strong></span>
                  </div>
                </td>
                <td style="text-align: center;">
                  <div style="display: flex; gap: 8px; justify-content: center;">
                    <UiButton 
                      variant="secondary" 
                      @click="openKeywordDetails(kw)"
                      style="padding: 5px 10px; font-size: 11px;"
                    >
                      Detail
                    </UiButton>
                    <a 
                      v-if="kw.total_products > 0"
                      :href="`${API_BASE}/ml/dataset/download?keyword_id=${kw.id}&clean=false&token=${getToken()}`"
                      download
                      style="display: inline-flex; align-items: center; justify-content: center; gap: 4px; padding: 5px 10px; font-size: 11px; font-weight: 600; text-decoration: none; border-radius: 6px; background-color: var(--color-success); color: white; border: none; cursor: pointer; transition: all 0.2s ease;"
                      title="Download Dataset Mentah (CSV)"
                      @click.stop
                    >
                      📥 CSV
                    </a>
                    <UiButton 
                      variant="primary" 
                      :disabled="kw.detailed_products === kw.total_products || detailLoading"
                      @click="triggerScrapeByKeyword(kw.id)"
                      style="padding: 5px 10px; font-size: 11px;"
                    >
                      Tarik Sisa
                    </UiButton>
                    <UiButton 
                      variant="danger" 
                      :disabled="deletingKeywords[kw.id] || detailLoading"
                      @click="deleteKeyword(kw)"
                      style="padding: 5px 10px; font-size: 11px;"
                    >
                      <span v-if="deletingKeywords[kw.id]">⏳ Hapus...</span>
                      <span v-else>Hapus</span>
                    </UiButton>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <!-- VIEW B: Detailed products table under selected keyword -->
      <div v-else-if="viewState === 'details'">
        <UiSpinner v-if="modalLoading" label="Memuat list produk..." />
        <div v-else-if="modalProducts.length === 0" style="text-align: center; padding: 30px;">
          <p style="font-size: 13px; color: var(--text-secondary);">Belum ada produk yang terdaftar untuk kata kunci ini.</p>
        </div>
        <div v-else>
          <!-- Alert status pemrosesan tarik ulang kategori -->
          <UiAlert v-if="detailMessage" :type="detailSuccess ? 'success' : 'error'" style="margin-bottom: 15px;">
            {{ detailMessage }}
          </UiAlert>

          <!-- Tampilan Ringkasan Statistik Deskriptif Kategori -->
          <UiCard :title="'Statistik Deskriptif Kategori: ' + (selectedKeyword?.keyword || '')" style="margin-bottom: 20px; background: rgba(255, 255, 255, 0.015);">
            <!-- Informasi Progress Data Kategori -->
            <div style="display: flex; align-items: center; gap: 20px; margin-bottom: 16px; font-size: 12px; border-bottom: 1px solid var(--border-color); padding-bottom: 12px; color: var(--text-secondary);">
              <div>Total Produk: <strong style="color: var(--text-primary);">{{ selectedKeyword?.total_products }}</strong></div>
              <div>PDP Ready (Terunduh): <strong style="color: #10b981;">{{ selectedKeyword?.detailed_products }}</strong> <span style="font-size: 10px; color: var(--text-muted);">({{ selectedKeyword?.total_products > 0 ? Math.round((selectedKeyword?.detailed_products / selectedKeyword?.total_products) * 100) : 0 }}%)</span></div>
              <div>PDP Pending: <strong style="color: var(--color-danger);">{{ selectedKeyword?.total_products - selectedKeyword?.detailed_products }}</strong></div>
              
              <UiButton 
                variant="secondary"
                :disabled="detailLoading"
                @click="triggerScrapeByKeyword(selectedKeyword?.id, true)"
                style="margin-left: auto; padding: 4px 10px; font-size: 11px; display: flex; align-items: center; gap: 4px; border-color: rgba(245, 158, 11, 0.4); color: #f59e0b;"
              >
                ↻ Tarik Ulang Seluruh Detail & Gambar Kategori
              </UiButton>
            </div>
            <div class="table-container" style="margin-top: 0; border: none; background: transparent; overflow-x: auto;">
              <table class="custom-table" style="font-size: 11px; text-align: left; min-width: 600px;">
                <thead>
                  <tr>
                    <th>Variabel Parameter</th>
                    <th>Sampel (N)</th>
                    <th>Minimum</th>
                    <th>Maksimum</th>
                    <th>Rata-rata (Mean)</th>
                    <th>Standar Deviasi (σ)</th>
                  </tr>
                </thead>
                <tbody>
                  <tr>
                    <td style="font-weight: 700; color: var(--text-primary);">Harga Tertera (Public Price)</td>
                    <td class="font-mono">{{ categoryStats.price.n }}</td>
                    <td class="font-mono">Rp{{ formatPrice(categoryStats.price.min) }}</td>
                    <td class="font-mono">Rp{{ formatPrice(categoryStats.price.max) }}</td>
                    <td class="font-mono">Rp{{ formatPrice(categoryStats.price.mean) }}</td>
                    <td class="font-mono">Rp{{ formatPrice(categoryStats.price.stdDev) }}</td>
                  </tr>
                  <tr>
                    <td style="font-weight: 700; color: var(--text-primary);">Jumlah Stok Produk</td>
                    <td class="font-mono">{{ categoryStats.stock.n }}</td>
                    <td class="font-mono">{{ categoryStats.stock.min }} Pcs</td>
                    <td class="font-mono">{{ categoryStats.stock.max }} Pcs</td>
                    <td class="font-mono">{{ categoryStats.stock.mean.toFixed(2) }} Pcs</td>
                    <td class="font-mono">{{ categoryStats.stock.stdDev.toFixed(2) }} Pcs</td>
                  </tr>
                  <tr>
                    <td style="font-weight: 700; color: var(--text-primary);">Rating Ulasan Produk</td>
                    <td class="font-mono">{{ categoryStats.productRating.n }}</td>
                    <td class="font-mono">{{ categoryStats.productRating.min.toFixed(1) }} ⭐</td>
                    <td class="font-mono">{{ categoryStats.productRating.max.toFixed(1) }} ⭐</td>
                    <td class="font-mono">{{ categoryStats.productRating.mean.toFixed(2) }} ⭐</td>
                    <td class="font-mono">{{ categoryStats.productRating.stdDev.toFixed(2) }} ⭐</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </UiCard>

          <div style="font-size: 12px; color: var(--text-muted); margin-bottom: 12px;">
            <span>Menampilkan {{ modalProducts.length }} produk terdaftar di database untuk kategori ini.</span>
          </div>
          <div class="table-container" style="max-height: 600px; overflow-y: auto; margin-top: 0; background: rgba(0, 0, 0, 0.2);">
            <table class="custom-table" style="font-size: 11px; min-width: 1500px;">
              <thead>
                <tr>
                  <th style="width: 120px;">ID Produk</th>
                  <th style="width: 45px;">Gambar</th>
                  <th>Nama Produk</th>
                  <th>Merchant Toko</th>
                  <th style="width: 110px;">Harga Tertera</th>
                  <th style="width: 120px;">Harga Asli & Diskon</th>
                  <th style="width: 110px;">Promo</th>
                  <th style="width: 60px;">Stok</th>
                  <th style="width: 70px;">Wishlist</th>
                  <th style="width: 60px;">Rating Avg</th>
                  <th style="width: 120px;">Ulasan (5 s/d 1 Star)</th>
                  <th style="width: 180px;">Varian (Jumlah & Harga)</th>
                  <th style="width: 80px;">Detail PDP</th>
                  <th style="width: 135px;">Waktu Scrape</th>
                  <th style="width: 80px;">Tautan</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="p in modalProducts" :key="p.id">
                  <td class="font-mono" style="color: var(--text-secondary); font-size: 10px;">{{ p.id }}</td>
                  <td>
                    <div style="display: flex; align-items: center; gap: 6px;">
                      <img :src="getProxyImageUrl(p.image_url)" style="width: 32px; height: 32px; border-radius: 4px; object-fit: cover;" />
                      <button 
                        @click="reFetchImage(p.id)"
                        :disabled="refreshingProducts[p.id]"
                        :title="refreshingProducts[p.id] ? 'Sedang memperbarui...' : 'Tarik Ulang Gambar & Detail'"
                        style="background: transparent; border: none; color: var(--text-muted); cursor: pointer; padding: 4px; font-size: 14px; display: flex; align-items: center; justify-content: center; transition: color 0.2s; min-width: 20px;"
                        onmouseover="this.style.color='var(--color-accent)'"
                        onmouseout="this.style.color='var(--text-muted)'"
                      >
                        <span v-if="refreshingProducts[p.id]" style="display: inline-block; font-size: 11px;">⏳</span>
                        <span v-else style="display: inline-block; font-weight: bold; transform: scale(1.1);">↻</span>
                      </button>
                    </div>
                  </td>
                  <td>
                    <div style="font-weight: 600; color: var(--text-primary); text-overflow: ellipsis; overflow: hidden; white-space: nowrap; max-width: 200px;" :title="p.name">
                      {{ p.name }}
                    </div>
                  </td>
                  <td>
                    <div style="font-weight: 500;">{{ p.shop_name || '-' }}</div>
                    <div style="font-size: 9px; color: var(--text-muted);">{{ p.shop_city || '-' }}</div>
                  </td>
                  <td class="font-mono" style="font-weight: 700; color: var(--color-accent);">
                    Rp{{ formatPrice(p.price_shown) }}
                  </td>
                  <td class="font-mono">
                    <div v-if="p.price_original && p.price_original !== p.price_shown" style="font-size: 10px; text-decoration: line-through; color: var(--text-muted);">
                      Rp{{ formatPrice(p.price_original) }}
                    </div>
                    <UiBadge v-if="p.discount_label" type="expensive" style="font-size: 9px; padding: 2px 4px; margin-top: 2px; display: inline-block;">
                      {{ p.discount_label }}
                    </UiBadge>
                    <span v-else-if="!p.price_original || p.price_original === p.price_shown">-</span>
                  </td>
                  <td>
                    <span style="font-size: 10px; color: var(--color-accent); font-weight: 600;">{{ p.promo_label || '-' }}</span>
                  </td>
                  <td class="font-mono">{{ p.has_detail ? (p.total_stock || 0) : '-' }}</td>
                  <td class="font-mono">{{ p.has_detail ? (p.wishlist_count || 0) : '-' }}</td>
                  <td>
                    <span v-if="p.has_detail && p.rating" style="color: #fbbf24; font-weight: 600;">{{ p.rating.toFixed(1) }}</span>
                    <span v-else-if="p.has_detail" style="color: #fbbf24; font-weight: 600;">0.0</span>
                    <span v-else style="color: var(--text-muted);">-</span>
                  </td>
                  <td>
                    <div v-if="p.has_detail" style="font-size: 9px; line-height: 1.3; color: var(--text-secondary); white-space: nowrap;">
                      5 Star: <strong>{{ p.rating_star_5 }}</strong> | 4 Star: <strong>{{ p.rating_star_4 }}</strong><br/>
                      3 Star: <strong>{{ p.rating_star_3 }}</strong> | 2 Star: <strong>{{ p.rating_star_2 }}</strong><br/>
                      1 Star: <strong>{{ p.rating_star_1 }}</strong>
                    </div>
                    <span v-else style="color: var(--text-muted);">-</span>
                  </td>
                  <td>
                    <div v-if="p.total_variants > 0">
                      <span style="font-weight: 600; color: var(--text-primary);">{{ p.total_variants }} Varian</span>
                      <div style="font-size: 9px; color: var(--text-muted); margin-top: 2px;" class="font-mono">
                        Rp{{ formatPrice(p.min_variant_price) }} - Rp{{ formatPrice(p.max_variant_price) }}
                      </div>
                    </div>
                    <span v-else style="color: var(--text-muted);">-</span>
                  </td>
                  <td>
                    <UiBadge :type="p.has_detail ? 'cheap' : 'expensive'" style="margin-bottom: 4px; display: inline-block;">
                      {{ p.has_detail ? 'Ready' : 'Pending' }}
                    </UiBadge>
                    <div v-if="!p.has_detail && p.failure_reason" style="font-size: 9px; color: var(--color-danger); margin-top: 2px; max-width: 130px; white-space: normal;" :title="p.failure_reason">
                      {{ p.failure_reason }}
                    </div>
                    
                    <!-- Lencana Kualitas Data -->
                    <div v-if="p.quality_flags && p.quality_flags.length > 0" style="display: flex; flex-direction: column; gap: 4px; margin-top: 4px; align-items: flex-start;">
                      <template v-for="flag in p.quality_flags" :key="flag">
                        <UiBadge v-if="flag !== 'pending'" :type="getBadgeType(flag)" style="font-size: 9px; padding: 2px 5px; white-space: nowrap; display: inline-block; width: max-content;">
                          {{ getBadgeText(flag) }}
                        </UiBadge>
                      </template>
                    </div>
                    <div v-else-if="p.has_detail" style="margin-top: 4px; display: flex; flex-direction: column; align-items: flex-start;">
                      <UiBadge type="cheap" style="font-size: 9px; padding: 2px 5px; background: rgba(16, 185, 129, 0.15); color: #10b981; white-space: nowrap; display: inline-block; width: max-content;">
                        Ideal
                      </UiBadge>
                    </div>
                  </td>
                  <td class="font-mono" style="color: var(--text-secondary); font-size: 10px;">
                    {{ formatDate(p.scraped_at) }}
                  </td>
                  <td>
                    <a :href="p.url" target="_blank" style="color: var(--color-accent); text-decoration: none; font-weight: 600;">Tokopedia</a>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </UiCard>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onBeforeUnmount, watch } from 'vue'
import axios from 'axios'
import { usePriceBoost } from '../composables/usePriceBoost'
import UiCard from '../components/UiCard.vue'
import UiButton from '../components/UiButton.vue'
import UiBadge from '../components/UiBadge.vue'
import UiAlert from '../components/UiAlert.vue'
import UiInput from '../components/UiInput.vue'
import UiSpinner from '../components/UiSpinner.vue'
import UiModal from '../components/UiModal.vue'
import UiSelect from '../components/UiSelect.vue'

const {
  products,
  fetchProducts,
  sessionActive,
  lastSessionUpdated,
  sessionCookies,
  checkSessionStatus,
  keywords,
  keywordsLoading,
  fetchKeywords,
  pendingProducts,
  selectedKeywordFilter,
  fetchPendingProducts,
  scraperJobStatus,
  fetchScraperStatus,
  formatPrice,
  formatDate,
  API_BASE
} = usePriceBoost()

const getToken = () => {
  return localStorage.getItem('token') || ''
}

// Cookies Input collapse state
const showCookieInput = ref(false)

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

const getProxyImageUrl = (originalUrl) => {
  if (!originalUrl) return ''
  if (originalUrl.startsWith('data:')) return originalUrl
  return `${API_BASE}/proxy-image?url=${encodeURIComponent(originalUrl)}`
}

const refreshingProducts = ref({})

const reFetchImage = async (productId) => {
  if (refreshingProducts.value[productId]) return
  
  refreshingProducts.value[productId] = true
  try {
    const token = localStorage.getItem('token')
    const headers = token ? { Authorization: `Bearer ${token}` } : {}
    const response = await axios.post(`${API_BASE}/products/${productId}/re-fetch`, {}, { headers })
    
    if (response.data?.status === 'success') {
      const newUrl = response.data.data.image_url
      // Update the product's image url inside modalProducts reactive array
      const idx = modalProducts.value.findIndex(p => p.id === productId)
      if (idx !== -1) {
        modalProducts.value[idx].image_url = newUrl
      }
      alert('Berhasil menarik ulang dan memperbarui gambar produk!')
    }
  } catch (err) {
    console.error('Failed to refetch image:', err)
    alert('Gagal menarik ulang gambar: ' + (err.response?.data?.error || err.message))
  } finally {
    refreshingProducts.value[productId] = false
  }
}

const deletingKeywords = ref({})

const deleteKeyword = async (kw) => {
  const isConfirmed = confirm(`Apakah Anda yakin ingin menghapus kata kunci "${kw.keyword}"?\nTindakan ini akan menghapus seluruh data produk, snapshot harga, log batch scraping, serta rekomendasi AI terkait secara permanen dan bersih.`)
  if (!isConfirmed) return
  
  deletingKeywords.value[kw.id] = true
  detailMessage.value = ''
  
  try {
    const token = localStorage.getItem('token')
    const headers = token ? { Authorization: `Bearer ${token}` } : {}
    const response = await axios.delete(`${API_BASE}/scrape/keywords/${kw.id}`, { headers })
    
    if (response.data?.status === 'success') {
      detailSuccess.value = true
      detailMessage.value = response.data.message
      // Reload keywords table list
      fetchKeywords()
    }
  } catch (err) {
    console.error('Failed to delete keyword:', err)
    detailSuccess.value = false
    detailMessage.value = err.response?.data?.error || 'Gagal menghapus data kata kunci.'
  } finally {
    deletingKeywords.value[kw.id] = false
  }
}

const categoryStats = computed(() => {
  const detailedProducts = modalProducts.value.filter(p => p.has_detail)
  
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
    price: calc(detailedProducts, p => p.price_shown),
    stock: calc(detailedProducts, p => p.total_stock),
    productRating: calc(detailedProducts, p => p.rating),
    shopRating: calc(detailedProducts, p => p.shop_rating)
  }
})

const syntaxHighlight = (json) => {
  if (!json) return ''
  json = json.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
  return json.replace(/("(\\u[a-zA-Z0-9]{4}|\\[^u]|[^\\"])*"(\s*:)?|\b(true|false|null)\b|-?\d+(?:\.\d*)?(?:[eE][+-]?\d+)?)/g, function (match) {
    let cls = 'json-number'
    if (/^"/.test(match)) {
      if (/:$/.test(match)) {
        cls = 'json-key'
      } else {
        cls = 'json-string'
      }
    } else if (/true|false/.test(match)) {
      cls = 'json-boolean'
    } else if (/null/.test(match)) {
      cls = 'json-null'
    }
    return '<span class="' + cls + '">' + match + '</span>'
  })
}

const liveHighlightedCookies = computed(() => {
  return syntaxHighlight(sessionInput.value.cookies)
})

const syncScroll = (e) => {
  const container = e.target.parentElement
  const pre = container.querySelector('.live-json-highlight-pre')
  if (pre) {
    pre.scrollTop = e.target.scrollTop
    pre.scrollLeft = e.target.scrollLeft
  }
}

const formatEditorJSON = () => {
  if (!sessionInput.value.cookies) return
  try {
    const parsed = JSON.parse(sessionInput.value.cookies)
    sessionInput.value.cookies = JSON.stringify(parsed, null, 2)
    sessionMessage.value = ''
  } catch (e) {
    sessionMessage.value = 'Format JSON tidak valid, tidak dapat memformat.'
    sessionSuccess.value = false
  }
}

const toggleCookieInput = () => {
  showCookieInput.value = !showCookieInput.value
  if (showCookieInput.value) {
    if (sessionCookies.value) {
      try {
        const parsed = JSON.parse(sessionCookies.value)
        sessionInput.value.cookies = JSON.stringify(parsed, null, 2)
      } catch (e) {
        sessionInput.value.cookies = sessionCookies.value
      }
    } else {
      sessionInput.value.cookies = ''
    }
  }
}

// Scraper State
const scraperInput = ref({
  keyword: '',
  pages: 1
})
const scrapingLoading = ref(false)
const scraperSuccess = ref(false)
const scraperMessage = ref('')

// Search Results State
const searchResults = ref([])

// Selection State for Detail Scrape
const detailScrapeLimit = ref(30)
const detailLoading = ref(false)
const detailSuccess = ref(false)
const detailMessage = ref('')

// Session State
const sessionInput = ref({
  cookies: ''
})
const sessionLoading = ref(false)
const sessionSuccess = ref(false)
const sessionMessage = ref('')

// Polling State for list updates (keywords, pending products, modal products)
// Instead of polling the /scrape/status endpoint redundantly, we watch the global status managed by App.vue
let listRefreshInterval = null

const startListRefreshing = () => {
  if (listRefreshInterval) return
  listRefreshInterval = setInterval(async () => {
    fetchKeywords()
    fetchPendingProducts()
    
    if (viewState.value === 'details' && selectedKeyword.value) {
      axios.get(`${API_BASE}/products?keyword_id=${selectedKeyword.value.id}`)
        .then(res => {
          modalProducts.value = res.data.data || []
        })
        .catch(err => console.error('Failed to poll category products:', err))
    }
  }, 4000) // 4 seconds is plenty fast for UI lists refresh
}

const stopListRefreshing = () => {
  if (listRefreshInterval) {
    clearInterval(listRefreshInterval)
    listRefreshInterval = null
  }
}

// Watch global scraper status to start/stop local list updates
watch(() => scraperJobStatus.value.status, (newStatus) => {
  if (newStatus === 'running') {
    startListRefreshing()
  } else {
    stopListRefreshing()
    fetchKeywords()
    fetchProducts()
    fetchPendingProducts()
  }
}, { immediate: true })

// Detail View State
const viewState = ref('list')
const selectedKeyword = ref(null)
const modalProducts = ref([])
const modalLoading = ref(false)

const openKeywordDetails = async (kw) => {
  selectedKeyword.value = kw
  viewState.value = 'details'
  modalLoading.value = true
  modalProducts.value = []
  try {
    const res = await axios.get(`${API_BASE}/products?keyword_id=${kw.id}`)
    modalProducts.value = res.data.data || []
  } catch (err) {
    console.error('Failed to fetch products for keyword:', err)
  } finally {
    modalLoading.value = false
  }
}

const closeDetails = () => {
  viewState.value = 'list'
  selectedKeyword.value = null
  modalProducts.value = []
}

// Start Search Scraper (Synchronous GQL search)
const startSearchScraping = async () => {
  scrapingLoading.value = true
  scraperMessage.value = ''
  searchResults.value = []
  detailMessage.value = ''
  
  try {
    const res = await axios.post(`${API_BASE}/scrape/search`, scraperInput.value)
    scraperSuccess.value = true
    scraperMessage.value = `Sukses! Menemukan & mendaftarkan ${res.data.count} produk.`
    searchResults.value = res.data.data || []
    
    // Refresh listing and keywords progress
    await fetchProducts()
    await fetchKeywords()
    await fetchPendingProducts()
  } catch (err) {
    scraperSuccess.value = false
    scraperMessage.value = err.response?.data?.error || 'Pencarian produk gagal.'
  } finally {
    scrapingLoading.value = false
  }
}

// Computed stats of selected keyword
const selectedKeywordStats = computed(() => {
  if (!selectedKeywordFilter.value) return null
  return keywords.value.find(k => k.id === parseInt(selectedKeywordFilter.value)) || null
})

// Trigger Detail Scraper by Category Limit
const triggerDetailScrapingByLimit = async () => {
  if (!selectedKeywordFilter.value) return
  
  detailLoading.value = true
  detailMessage.value = ''
  
  try {
    const res = await axios.post(`${API_BASE}/scrape/detail/keyword`, {
      keyword_id: parseInt(selectedKeywordFilter.value),
      limit: detailScrapeLimit.value
    })
    detailSuccess.value = true
    detailMessage.value = res.data.message
    
    // Fetch global scraper status immediately to trigger watcher
    fetchScraperStatus()
  } catch (err) {
    detailSuccess.value = false
    detailMessage.value = err.response?.data?.error || 'Gagal memicu detail scraping per kategori.'
  } finally {
    detailLoading.value = false
  }
}

// Quick action: Retrigger GQL Search search with a keyword
const retriggerSearch = (keywordText) => {
  scraperInput.value.keyword = keywordText
  scraperInput.value.pages = 1
  startSearchScraping()
  window.scrollTo({ top: 0, behavior: 'smooth' })
}

// Quick action: Trigger bulk scraping by keyword ID
const triggerScrapeByKeyword = async (keywordId, force = false) => {
  detailLoading.value = true
  detailMessage.value = ''
  
  try {
    const res = await axios.post(`${API_BASE}/scrape/detail/keyword`, {
      keyword_id: keywordId,
      limit: 0,
      force: force
    })
    detailSuccess.value = true
    detailMessage.value = res.data.message
    
    // Fetch global scraper status immediately to trigger watcher
    fetchScraperStatus()
  } catch (err) {
    detailSuccess.value = false
    detailMessage.value = err.response?.data?.error || 'Gagal memicu detail scraping per kategori.'
  } finally {
    detailLoading.value = false
  }
}

// Save Session Cookie
const saveSession = async () => {
  sessionLoading.value = true
  sessionMessage.value = ''
  
  try {
    let parsedCookies
    try {
      parsedCookies = JSON.parse(sessionInput.value.cookies)
    } catch (e) {
      throw new Error('Format JSON tidak valid. Pastikan format sesuai standar.')
    }

    const res = await axios.post(`${API_BASE}/session`, parsedCookies)
    sessionSuccess.value = true
    sessionMessage.value = res.data.message
    sessionActive.value = true
    lastSessionUpdated.value = res.data.updated_at
    sessionInput.value.cookies = ''
    showCookieInput.value = false
  } catch (err) {
    sessionSuccess.value = false
    sessionMessage.value = err.message || err.response?.data?.error || 'Gagal menyimpan session.'
  } finally {
    sessionLoading.value = false
  }
}

onMounted(async () => {
  checkSessionStatus()
  fetchProducts()
  await fetchKeywords()
  fetchPendingProducts()
})

onBeforeUnmount(() => {
  stopListRefreshing()
})
</script>

<style scoped>
.table-container {
  border-radius: 8px;
  border: 1px solid var(--border-color);
}
.custom-table th {
  padding: 10px 12px;
  font-size: 9px;
}
.custom-table td {
  border-bottom: 1px solid rgba(255, 255, 255, 0.03);
}

:deep(.json-key) {
  color: #38bdf8;
  font-weight: 600;
}
:deep(.json-string) {
  color: #34d399;
}
:deep(.json-number) {
  color: #fbbf24;
}
:deep(.json-boolean) {
  color: #f472b6;
}
:deep(.json-null) {
  color: #a78bfa;
}

.live-json-editor-container {
  position: relative;
  width: 100%;
  height: 200px;
  border-radius: 6px;
  border: 1px solid var(--border-color);
  overflow: hidden;
  background: #060913;
}

.live-json-textarea, .live-json-highlight-pre {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  margin: 0;
  padding: 12px;
  font-family: 'Consolas', 'Monaco', 'Courier New', monospace;
  font-size: 11px;
  line-height: 1.5;
  white-space: pre-wrap;
  word-wrap: break-word;
  box-sizing: border-box;
}

.live-json-textarea {
  background: transparent !important;
  color: transparent !important;
  caret-color: var(--text-primary) !important;
  border: none;
  outline: none;
  resize: none;
  z-index: 2;
  overflow-y: auto;
}

.live-json-highlight-pre {
  color: #a3b8cc;
  z-index: 1;
  pointer-events: none;
  overflow-y: hidden;
}
</style>
