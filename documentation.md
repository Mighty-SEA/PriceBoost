# DOKUMENTASI SISTEM PRICEBOOST
## Pemantauan Harga Pasar Dinamis & Sistem Rekomendasi Harga AI XGBoost

Dokumen ini menyajikan spesifikasi arsitektur, struktur database, pipeline machine learning, metodologi pengumpulan data, serta panduan teknis operasional untuk aplikasi **PriceBoost**. Dokumen ini dirancang dengan standar formal akademis agar memudahkan penyusunan metodologi penelitian, implementasi sistem, dan pembahasan dalam skripsi atau jurnal ilmiah.

---

## 1. PENDAHULUAN & DESKRIPSI APLIKASI
**PriceBoost** adalah platform perangkat lunak terintegrasi yang dirancang untuk memantau dinamika harga produk di marketplace (Tokopedia) secara dinamis, mengumpulkan metrik performa toko dan ulasan produk, serta menghasilkan rekomendasi harga jual optimal menggunakan algoritma pembelajaran mesin **XGBoost (Extreme Gradient Boosting)**.

Sistem ini membantu merchant menganalisis posisi produk mereka di pasar dengan membagi rekomendasi harga ke dalam tiga tier:
1. **Harga Ekonomis (P25)**: Persentil 25 dari proyeksi harga pasar (cocok untuk penetrasi cepat).
2. **Harga Optimal (P50)**: Persentil 50 / Median proyeksi pasar (keseimbangan profit dan volume penjualan).
3. **Harga Premium (P75)**: Persentil 75 dari proyeksi pasar (untuk produk dengan reputasi toko/layanan prima).

---

## 2. ARSITEKTUR SISTEM (SYSTEM ARCHITECTURE)

Aplikasi PriceBoost menggunakan pola **Monorepo** dengan pemisahan fungsionalitas menjadi tiga komponen utama:

```mermaid
graph TD
    subgraph Frontend Client (Vue.js 3 + Vite)
        A[Dashboard UI] -->|HTTP Request| B[REST API Router]
        F[Live JSON Cookie Editor] -->|Simpan Cookie| B
    end

    subgraph Backend Server (Golang + Gin)
        B -->|GORM ORM| C[(PostgreSQL Database)]
        D[Scraper Engine Colly] -->|Simpan Data & Batch| C
        B -->|Mulai Optimasi| E[ML Orchestrator recommend.py]
    end

    subgraph Machine Learning (Python 3.10+)
        E -->|Impor Modul| G[pipeline/db.py]
        E -->|Data Cleaning| H[pipeline/preprocess.py]
        E -->|Scaling| I[pipeline/features.py]
        E -->|GridSearchCV & Train| J[pipeline/train.py]
        G -->|Baca Dataset| C
        J -->|Simpan Prediksi| C
    end
```

### Mekanisme Integrasi Komponen:
1. **REST API (Go)**: Berperan sebagai pintu gerbang utama (*orchestrator* backend) menggunakan web framework **Gin Gonic**.
2. **Scraper Engine (Go)**: Menggunakan library **Colly** untuk penarikan data halaman pencarian Tokopedia (GraphQL API) dan detail halaman produk (PDP) secara aman dan asinkron.
3. **ML Engine (Python)**: Tidak berjalan sebagai API server terpisah (untuk menghemat RAM dan mencegah *idle overhead*). Backend Go mengeksekusi script Python (`recommend.py`) menggunakan mekanisme **OS Subprocess CLI**. Output konsol dialirkan secara *real-time* ke backend Go untuk disimpan langsung ke database PostgreSQL sebagai log riwayat.
4. **Shared Database (PostgreSQL)**: Ketiga komponen mengakses database yang sama untuk menjamin konsistensi data.

---

## 3. METODOLOGI PENELITIAN & PENGUMPULAN DATA

### A. Jenis Data: Data Primer (Primary Data)
Data yang digunakan dalam penelitian ini adalah **data primer**. Data dikumpulkan secara langsung dan *real-time* dari marketplace Tokopedia melalui mesin scraper PriceBoost yang dibangun khusus untuk penelitian ini. Data ini mewakili kondisi riil dinamika pasar produk untuk kata kunci pencarian (keyword) tertentu pada periode pengambilan sampel.

### B. Metode / Teknik Scraping
Proses ekstraksi data dilakukan menggunakan dua metode pendekatan:
1. **GraphQL API Query Simulation (Tahap Search)**:
   * Mensimulasikan request `POST` HTTP ke endpoint API GraphQL resmi Tokopedia (`https://gql.tokopedia.com/graphql`).
   * Mengirimkan payload query `SearchProductQueryV4` dengan variabel kata kunci pencarian.
   * Metode ini mengembalikan data produk berformat JSON terstruktur secara instan tanpa melakukan rendering layout halaman web, menjadikannya **sangat cepat dan hemat bandwidth**.
2. **DOM Parsing & CSS Selector Extraction (Tahap Detail PDP)**:
   * Mengunduh dokumen HTML halaman detail produk (*Product Detail Page* / PDP) secara asinkron menggunakan library **Colly** (Go).
   * Membedah struktur *Document Object Model* (DOM) dan mengekstrak data spesifik (stok, wishlist, ulasan bintang 1-5, dan varian) menggunakan **CSS Selector** penunjuk kelas atau ID HTML.
3. **Anti-Bot Bypass**:
   * **Session Cookie Browser**: Memanfaatkan session cookies aktif (termasuk token otentikasi) yang disalin dari browser pengguna nyata dan diunggah melalui antarmuka web.
   * **Dynamic Delay**: Menambahkan waktu jeda acak (*sleep*) antara $0.5$ hingga $1.5$ detik setelah setiap request untuk menghindari pemblokiran (*rate limiting*) oleh sistem keamanan Tokopedia (Cloudflare).

### C. Variabel Penelitian: Variabel Independen (X) & Dependen (Y)
* **Variabel Dependen ($Y$)** / Target Regresi:
  * **$Y$**: `price_shown` (Harga tertera produk di pasar dalam satuan Rupiah).
* **Variabel Independen ($X$)** / Fitur Prediktor:
  1. **$X_1$ (`condition_val`)**: Kondisi barang (Skala Biner: 1 = Baru, 0 = Bekas).
  2. **$X_2$ (`min_order`)**: Batas minimum pemesanan unit (Unit).
  3. **$X_3$ (`total_stock`)**: Jumlah stok produk yang tersedia (Unit).
  4. **$X_4$ (`wishlist_count`)**: Jumlah pengguna yang memfavoritkan produk (Jumlah User).
  5. **$X_5$ (`rating`)**: Rata-rata nilai rating produk (Skala 0 - 5.0).
  6. **$X_6$ (`rating_star_5`)**: Jumlah ulasan produk bintang 5.
  7. **$X_7$ (`rating_star_4`)**: Jumlah ulasan produk bintang 4.
  8. **$X_8$ (`rating_star_3`)**: Jumlah ulasan produk bintang 3.
  9. **$X_9$ (`rating_star_2`)**: Jumlah ulasan produk bintang 2.
  10. **$X_{10}$ (`rating_star_1`)**: Jumlah ulasan produk bintang 1.
  11. **$X_{11}$ (`total_rating_count`)**: Akumulasi total ulasan lengkap bintang 1-5 (Indikator volume transaksi penjualan).
  12. **$X_{12}$ (`total_variants`)**: Jumlah variasi produk yang ditawarkan (Pilihan model/warna/ukuran).
  13. **$X_{13}$ (`shop_rating`)**: Kredibilitas toko / rata-rata bintang seller (Skala 0 - 5.0).
  14. **$X_{14}$ (`shop_reviews`)**: Reputasi toko / total ulasan toko secara keseluruhan.

---

## 4. INSTALASI & SPESIFIKASI DEPENDENSI (TECH STACK)

### A. Backend (Golang)
* **Gin Gonic (`github.com/gin-gonic/gin`)**: Penanganan routing REST API.
* **GORM ORM (`gorm.io/gorm` & `driver/postgres`)**: Object Relational Mapping untuk interaksi database PostgreSQL.
* **Colly (`github.com/gocolly/colly/v2`)**: Framework scraping performa tinggi.
* **Godotenv (`github.com/joho/godotenv`)**: Membaca variabel lingkungan dari file `.env`.

### B. Frontend (Vue.js)
* **Vue.js 3 & Vite**: Framework SPA (Single Page Application) dan build tool cepat.
* **Axios**: HTTP Client untuk melakukan request ke API backend Go.
* **ApexCharts**: Visualisasi grafik distribusi data harga pasar.
* **CSS Custom Design System**: Desain antarmuka premium bertema gelap (*dark mode*) dengan grid fleksibel.

### C. Machine Learning Engine (Python)
* **pandas & numpy**: Manipulasi struktur data matriks dan kalkulasi statistik.
* **xgboost**: Algoritma ensembling regresi pohon keputusan untuk melatih data.
* **scikit-learn**: Modul `MinMaxScaler` untuk normalisasi fitur dan `GridSearchCV` untuk optimasi hyperparameter otomatis.
* **psycopg2-binary**: Database adapter PostgreSQL untuk Python.

---

## 5. STRUKTUR DIREKTORI PROYEK (DIRECTORY TREE)

```text
PriceBoost/
├── backend-go/                  # Backend utama, API & Scraper (Golang)
│   ├── cmd/
│   │   └── api/
│   │       └── main.go          # Entrypoint server REST API Go
│   ├── internal/
│   │   ├── api/
│   │   │   ├── handlers.go      # Handlers API (Scraper & Session)
│   │   │   ├── handlers_dataset.go # Handler Ekspor Dataset CSV SPSS
│   │   │   ├── handlers_ml.go   # Handler Trigger & Log XGBoost
│   │   │   └── routes.go        # Definisi Rute API Endpoints
│   │   ├── db/
│   │   │   ├── connection.go    # Inisialisasi pool koneksi GORM
│   │   │   └── models.go        # Definisi struct tabel (GORM Models)
│   │   └── scraper/
│   │       └── client.go        # Mesin crawler & parser Tokopedia
│   ├── ml/                      # Modul Machine Learning (Python)
│   │   ├── recommend.py         # Orchestrator utama ML CLI
│   │   └── pipeline/            # Sub-modul modular ML
│   │       ├── __init__.py
│   │       ├── config.py        # Konfigurasi fitur & Grid Search
│   │       ├── db.py            # Koneksi DB Python & CRUD Prediksi
│   │       ├── preprocess.py    # Mengisi missing values & deteksi IQR
│   │       ├── features.py      # MinMaxScaler & condition encoding
│   │       └── train.py         # Split data, tuning model & hitung metrik
│   ├── go.mod
│   └── go.sum
│
├── frontend-vue/                # Frontend SPA Dashboard (Vue 3 + Vite)
│   ├── src/
│   │   ├── components/          # Komponen UI Reusable (Card, Button, Input)
│   │   ├── composables/
│   │   │   └── usePriceBoost.js # Shared State API & Actions
│   │   ├── views/
│   │   │   ├── DashboardOverview.vue  # Statistik Global & Overview
│   │   │   ├── PriceRecommendations.vue # AI Console Terminal & Recommender
│   │   │   └── ScraperControl.vue     # Kontrol Scraping & Live Cookie Editor
│   │   ├── App.vue              # Main Layout & Sidebar Navigation
│   │   ├── main.js
│   │   └── style.css            # Desain System, Variable CSS & Tema Gelap
│   ├── package.json
│   └── vite.config.js
│
└── db/
    └── schema.sql               # File inisialisasi skema tabel SQL mentah
```

---

## 6. SKEMA DATABASE & HUBUNGAN RELASI (POSTGRESQL SCHEMA)

PriceBoost menggunakan database relasional PostgreSQL dengan 7 tabel utama yang dikelola oleh GORM:

```mermaid
erDiagram
    SESSIONS {
        varchar key PK
        jsonb cookies
        timestamp updated_at
    }
    SHOPS {
        varchar id PK
        varchar name
        varchar domain
        varchar city
        date opened_since
        text avatar_url
        numeric rating
        integer total_reviews
        timestamp created_at
        timestamp updated_at
    }
    PRODUCTS {
        varchar id PK
        varchar shop_id FK
        varchar name
        text url
        text description
        varchar condition
        integer min_order
        varchar category
        varchar etalase
        text image_url
        boolean has_detail
        varchar failure_reason
        numeric price_shown
        numeric price_original
        varchar discount_label
        varchar promo_label
        numeric rating
        timestamp created_at
        timestamp updated_at
    }
    PRODUCT_SNAPSHOTS {
        integer id PK
        varchar product_id FK
        numeric price_shown
        numeric price_original
        varchar discount_label
        varchar promo_label
        integer total_stock
        integer wishlist_count
        numeric rating
        integer rating_star_5
        integer rating_star_4
        integer rating_star_3
        integer rating_star_2
        integer rating_star_1
        integer total_variants
        numeric min_variant_price
        numeric max_variant_price
        text variants_list
        integer batch_id
        timestamp scraped_start_at
        timestamp scraped_end_at
        timestamp scraped_at
    }
    SEARCH_KEYWORDS {
        integer id PK
        varchar keyword
        timestamp created_at
    }
    PRODUCT_KEYWORDS {
        varchar product_id PK,FK
        integer keyword_id PK,FK
    }
    SCRAPE_BATCHES {
        integer id PK
        varchar batch_type
        varchar target_keyword
        timestamp start_at
        timestamp end_at
        integer total_items
        integer processed_items
        varchar status
        text error_message
    }
    PRICE_RECOMMENDATIONS {
        integer id PK
        integer keyword_id FK
        varchar keyword_name
        numeric low_price
        numeric optimal_price
        numeric high_price
        numeric confidence_score
        text log_output
        timestamp updated_at
    }

    SHOPS ||--o{ PRODUCTS : owns
    PRODUCTS ||--o{ PRODUCT_SNAPSHOTS : captures
    PRODUCTS ||--o{ PRODUCT_KEYWORDS : maps
    SEARCH_KEYWORDS ||--o{ PRODUCT_KEYWORDS : maps
    SEARCH_KEYWORDS ||--o{ PRICE_RECOMMENDATIONS : generates
```

### A. Tabel `sessions`
Menyimpan data cookie session browser untuk otentikasi request scraping ke Tokopedia.
* `key` (VARCHAR, PK): Kunci pengenal (default: `'tokopedia'`).
* `cookies` (JSONB): Array objek JSON berisi daftar cookie aktif.
* `updated_at` (TIMESTAMP): Waktu terakhir kali cookies diperbarui.

### B. Tabel `shops`
Menyimpan profil detail toko penjual (merchant).
* `id` (VARCHAR, PK): ID toko unik Tokopedia.
* `name` (VARCHAR): Nama toko.
* `domain` (VARCHAR): Subdomain URL toko.
* `city` (VARCHAR): Lokasi kota toko fisik.
* `rating` (NUMERIC): Rating performa toko skala 0 - 5.0.
* `total_reviews` (INTEGER): Akumulasi jumlah ulasan yang diterima toko.

### C. Tabel `products`
Menyimpan data statis/identitas dasar suatu produk.
* `id` (VARCHAR, PK): ID produk Tokopedia.
* `shop_id` (VARCHAR, FK): Referensi ke tabel `shops`.
* `name` (VARCHAR): Nama produk.
* `url` (TEXT): Tautan langsung halaman produk.
* `condition` (VARCHAR): Kondisi barang (`'Baru'` / `'Bekas'`).
* `min_order` (INTEGER): Batas minimum pemesanan unit.
* `has_detail` (BOOLEAN): Status apakah scraping detail (PDP) telah berhasil diselesaikan.

### D. Tabel `product_snapshots`
Menyimpan log riwayat (*time-series*) dinamis produk. Setiap aktivitas scraping detail baru akan membuat baris baru di tabel ini untuk melacak fluktuasi harga/stok dari waktu ke waktu.
* `id` (SERIAL, PK): Identifikasi snapshot.
* `product_id` (VARCHAR, FK): Referensi ke tabel `products`.
* `price_shown` (NUMERIC): Harga saat ini yang ditunjukkan ke publik.
* `price_original` (NUMERIC): Harga coret awal sebelum diskon.
* `total_stock` (INTEGER): Jumlah stok produk siap beli.
* `wishlist_count` (INTEGER): Akumulasi jumlah user yang memfavoritkan produk.
* `rating_star_5` s/d `rating_star_1` (INTEGER): Jumlah rinci masing-masing bintang ulasan.
* `total_variants` (INTEGER): Banyaknya variasi produk (warna, ukuran, dll).
* `scraped_at` (TIMESTAMP): Waktu snapshot diambil.

### E. Tabel `price_recommendations`
Menyimpan hasil perhitungan optimasi harga AI per kata kunci pencarian.
* `keyword_id` (INTEGER, FK): Referensi ke tabel `search_keywords`.
* `low_price` (NUMERIC): Proyeksi harga wajar bawah (Tier Ekonomis).
* `optimal_price` (NUMERIC): Proyeksi harga wajar tengah (Tier Optimal).
* `high_price` (NUMERIC): Proyeksi harga wajar atas (Tier Premium).
* `confidence_score` (NUMERIC): Koefisien determinasi R² dalam persentase (10% - 99%).
* `log_output` (TEXT): Log jejak konsol keluaran evaluasi ML Python.

---

## 7. PIPELINE MACHINE LEARNING MODULAR & TEORI XGBOOST

### A. Teori Dasar XGBoost (Gradient Boosting)
XGBoost (*Extreme Gradient Boosting*) adalah algoritma *ensemble learning* berbasis pohon keputusan (*decision tree*) yang mengoptimalkan fungsi kerugian (*loss function*) menggunakan gradien *boosting*. Formula fungsi objektif yang dioptimalkan pada setiap iterasi $t$ didefinisikan sebagai:
$$\mathcal{L}^{(t)} = \sum_{i=1}^{n} l\left(y_i, \hat{y}_i^{(t-1)} + f_t(x_i)\right) + \Omega(f_t)$$

Di mana $\Omega(f_t)$ adalah fungsi regularisasi untuk mengendalikan kompleksitas pohon guna mencegah terjadinya *overfitting*:
$$\Omega(f) = \gamma T + \frac{1}{2} \lambda \sum_{j=1}^{T} w_j^2$$
* $T$: Jumlah daun (*leaves*) pada pohon keputusan.
* $w_j$: Bobot skor pada setiap daun.
* $\gamma, \lambda$: Parameter penalti regularisasi.

### B. Penjelasan Modul ML Modular
1. **`config.py`**: Mengelola konfigurasi fitur prediktor XGBoost dan grid parameter GridSearchCV.
2. **`db.py`**: Mengelola operasi I/O database PostgreSQL (koneksi, data fetching, dan penyimpanan hasil prediksi).
3. **`preprocess.py`**: Melakukan pembersihan data, penanganan missing values, dan deteksi anomali harga & stok menggunakan metode terpadu:
   * **Batas Bawah Harga (P5 Floor)**: Membatasi batas bawah IQR agar tidak pernah lebih rendah dari **Persentil ke-5 (P5)** harga produk. Hal ini berfungsi untuk menyaring produk non-utama (aksesoris seperti insole/tali sepatu) yang sering menyusup ke hasil pencarian kata kunci utama.
   * **Batas Atas Stok (Stock Outlier Threshold)**: Membatasi jumlah stok produk maksimal yang dimasukkan ke model sebesar **100.000 Pcs**.
     > [!IMPORTANT]
     > **Justifikasi Akademis Batas Stok 100.000 Pcs**: Banyak toko retail e-commerce nyata di marketplace sengaja mengatur stok mereka secara asal ke angka pengaman default **`9.999` atau `10.000`** agar produk mereka tidak berstatus habis (out of stock) dan mereka tidak perlu memperbarui stok fisik setiap saat. Dengan menetapkan batas longgar 100.000 Pcs, sistem berhasil mempertahankan toko retail valid ini agar tidak terbuang dari analisis, namun tetap efektif menyaring data rusak hasil parser scraper (stok jutaan unit) serta pabrikan grosir massal raksasa.
4. **`features.py`**: Melakukan transformasi fitur kategorikal ke numerik dan penskalaan data numerik menggunakan **MinMaxScaler** (skala 0 s/d 1) untuk menyeimbangkan disparitas satuan antar variabel.
5. **`train.py`**: Mengelola pemisahan dataset (Train-Test Split), tuning model secara dinamis menggunakan **GridSearchCV** dengan cross-validation 3-fold (bila sampel $\ge 20$), serta evaluasi akurasi model regresi (MAE, RMSE, MAPE, R^2).

### C. Pembersihan Umpan Harga Varian (Variant Price Thresholding)
Untuk mencegah distorsi data akibat trik penjual (*bait pricing*) yang mendaftarkan harga varian aksesoris murah (seperti tali sepatu seharga Rp10.000) pada halaman produk utama sepatu (seharga Rp150.000), sistem menerapkan **Variant Price Thresholding** di parser backend Go (`parser.go`):

#### 1. Rumus Matematis Ambang Batas
Misalkan sebuah produk memiliki sekumpulan varian dengan harga $\{p_1, p_2, ..., p_k\}$. Langkah perhitungan untuk menentukan harga representatif produk ($P_{\text{representatif}}$) adalah:
1. Tentukan harga varian maksimal ($P_{\text{max}}$) dari produk:
   $$P_{\text{max}} = \max(p_1, p_2, ..., p_k)$$
2. Hitung nilai ambang batas minimum ($T$) sebesar 40% dari harga maksimal:
   $$T = P_{\text{max}} \times 0.40$$
3. Saring varian untuk menyisihkan varian umpan yang bernilai di bawah ambang batas ($p_i < T$). Himpunan harga varian baru yang lolos saringan adalah:
   $$P_{\text{valid}} = \{p_i \mid p_i \ge T\}$$
4. Tentukan harga representatif produk ($P_{\text{representatif}}$) sebagai nilai minimum dari himpunan harga valid:
   $$P_{\text{representatif}} = \min(P_{\text{valid}})$$

#### 2. Contoh Simulasi Kasus
Sebuah halaman produk sepatu memiliki 3 varian di Tokopedia:
* Varian A (Tali Sepatu): $p_A = \text{Rp10.000}$
* Varian B (Ukuran 40): $p_B = \text{Rp100.000}$
* Varian C (Ukuran 42): $p_C = \text{Rp200.000}$

**Kalkulasi Sistem**:
1. Mencari harga maksimal: $P_{\text{max}} = \text{Rp200.000}$ (Varian C).
2. Menghitung ambang batas filter: $T = \text{Rp200.000} \times 0.40 = \text{Rp80.000}$.
3. Membandingkan setiap varian terhadap ambang batas $T$:
   * Varian A ($\text{Rp10.000} < \text{Rp80.000}$) $\rightarrow$ **Tidak valid (dibuang dari perhitungan harga)**.
   * Varian B ($\text{Rp100.000} \ge \text{Rp80.000}$) $\rightarrow$ **Valid (dipertahankan)**.
   * Varian C ($\text{Rp200.000} \ge \text{Rp80.000}$) $\rightarrow$ **Valid (dipertahankan)**.
4. Himpunan harga valid yang tersisa: $P_{\text{valid}} = \{\text{100.000}, \text{200.000}\}$.
5. Mengambil harga terendah dari himpunan valid sebagai harga produk:
   $$P_{\text{representatif}} = \min(100.000, 200.000) = \text{Rp100.000}$$

> [!NOTE]
> **Catatan Penting**: Sistem **tidak menghapus baris produk** tersebut dari database. Halaman produk tetap dipertahankan utuh beserta data ulasan dan ratingnya, namun nilai harga pasar produk tersebut diperbarui secara logis dari **Rp10.000** menjadi **Rp100.000** (harga sepatu riil termurah). Tindakan ini menyelamatkan data produk dari penghapusan massal sekaligus membuang bias umpan harga aksesoris.

---

## 8. DAFTAR API ROUTE (BACKEND ENDPOINTS)

Berikut adalah daftar endpoints REST API yang diekspos oleh server backend Go:

| HTTP Method | Endpoint | Fungsi Deskripsi |
| :--- | :--- | :--- |
| `GET` | `/api/stats` | Mengambil statistik global (total produk, ulasan, dll). |
| `GET` | `/api/session` | Mengecek status dan mengambil cookie Tokopedia aktif. |
| `POST` | `/api/session` | Mengunggah session cookie baru dari browser. |
| `POST` | `/api/scrape/search` | Memicu scraping halaman pencarian Tokopedia (Simulasi GraphQL). |
| `POST` | `/api/scrape/detail/keyword` | Memicu background scraper ulasan produk detail per keyword. |
| `GET` | `/api/scrape/status` | Mengecek status proses background scraping yang sedang berjalan. |
| `GET` | `/api/scrape/keywords` | Mengambil list keyword terdaftar beserta progress detail PDP. |
| `GET` | `/api/products` | Mengambil daftar produk (mendukung query filter `keyword_id`). |
| `POST` | `/api/ml/optimize` | Memicu proses training AI XGBoost per keyword. |
| `GET` | `/api/ml/dataset/download` | Mengunduh dataset produk format CSV yang siap diimpor ke SPSS. |

---

## 9. PANDUAN PRAKTIS ANALISIS MANUAL DI SPSS

Rekomendasi harga dihitung secara otomatis oleh XGBoost. Namun, untuk validasi metodologi skripsi, Anda dapat melakukan analisis manual menggunakan program IBM SPSS:

### Langkah 1: Impor Dataset CSV ke SPSS
1. Unduh berkas dataset melalui tombol **Download Dataset (SPSS)** di aplikasi web PriceBoost.
2. Buka program IBM SPSS.
3. Klik **File** $\rightarrow$ **Import Data** $\rightarrow$ **CSV Data**.
4. Pilih file `.csv` yang diunduh, klik **Open**.
5. Centang *First line contains variable names*, atur tipe data masing-masing kolom, lalu klik **Finish**.

### Langkah 2: Analisis Deskriptif Harga (Persentil)
Untuk memverifikasi tier harga ekonomis (P25), optimal (P50), dan premium (P75):
1. Klik menu **Analyze** $\rightarrow$ **Descriptive Statistics** $\rightarrow$ **Frequencies**.
2. Masukkan variabel `price_shown` ke kolom *Variable(s)*.
3. Klik tombol **Statistics**.
4. Pada bagian *Percentile Values*, centang **Percentile(s)** dan masukkan angka `25`, `50`, dan `75` satu per satu.
5. Klik **Continue**, lalu **OK**. Hasil tabel frekuensi persentil harga pasar akan langsung ditampilkan.

### Langkah 3: Uji Regresi Linear Variabel Independen
1. Klik menu **Analyze** $\rightarrow$ **Regression** $\rightarrow$ **Linear**.
2. Masukkan variabel `price_shown` ke kotak *Dependent*.
3. Masukkan variabel ulasan (`total_rating_count`), wishlist (`wishlist_count`), dan stok (`total_stock`) ke kotak *Independent(s)*.
4. Klik **OK**. SPSS akan menghitung tabel koefisien, nilai R-Square (R²), serta tingkat signifikansi pengaruh fitur prediktor terhadap harga jual.

---
*Dokumen ini merupakan panduan resmi struktur sistem aplikasi PriceBoost dan diperbarui secara berkala sesuai dengan versi rilis kode program terbaru.*
