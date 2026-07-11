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
    * Mensimulasikan request `POST` HTTP ke endpoint API GraphQL resmi Tokopedia (`https://gql.tokopedia.com/graphql/SearchProductV5Query`).
    * Mengirimkan payload query `SearchProductV5Query` dengan variabel kata kunci pencarian.
    * Metode ini mengembalikan data produk berformat JSON terstruktur secara instan tanpa melakukan rendering layout halaman web, menjadikannya **sangat cepat dan hemat bandwidth**.
2. **DOM Parsing & CSS Selector Extraction (Tahap Detail PDP)**:
   * Mengunduh dokumen HTML halaman detail produk (*Product Detail Page* / PDP) secara asinkron menggunakan library **Colly** (Go).
   * Membedah struktur *Document Object Model* (DOM) dan mengekstrak data spesifik (stok, wishlist, ulasan bintang 1-5, dan varian) menggunakan **CSS Selector** penunjuk kelas atau ID HTML.
3. **Anti-Bot Bypass**:
   * **Session Cookie Browser**: Memanfaatkan session cookies aktif (termasuk token otentikasi) yang disalin dari browser pengguna nyata dan diunggah melalui antarmuka web.
   * **Dynamic Delay**: Menambahkan waktu jeda acak (*sleep*) antara $0.5$ hingga $1.5$ detik setelah setiap request untuk menghindari pemblokiran (*rate limiting*) oleh sistem keamanan Tokopedia (Cloudflare).

#### Deskripsi Alur Aktivitas Scraping (Scraping Activity Flow)
Proses scraping terbagi secara terstruktur ke dalam 4 kelompok tahapan utama dengan urutan aktivitas sebagai berikut:

##### 1. Tahap Inisialisasi & Validasi Sesi (Aktor: User & Backend API)
1. **Pemicuan Aktivitas**: Pengguna menekan tombol "Detail" atau "Tarik Sisa" pada halaman antarmuka web (Frontend).
2. **Pengiriman Request**: Frontend mengirimkan request POST ke backend Go (`/api/scrape/detail/keyword` atau `/api/scrape/search`).
3. **Pemeriksaan Cookie**: Backend memeriksa keberadaan dan keaktifan session cookie Tokopedia di tabel `sessions`.
   * **Kondisi A (Cookie Kosong/Tidak Valid)**: Sistem menghentikan proses, mencatat error, dan mengirimkan pesan balik ke Frontend: *"Session Cookie Diperlukan"*.
   * **Kondisi B (Cookie Aktif)**: Sistem melanjutkan ke Tahap Pencarian.

##### 2. Tahap 1: Pencarian Produk (Aktor: Scraper Engine (Go) & Database)
4. **Query GraphQL**: Scraper mengirimkan request POST ke API resmi Tokopedia GraphQL (`SearchProductV5Query`) menggunakan session cookie yang valid.
5. **Penerimaan JSON**: Sistem menerima payload respon berupa dokumen JSON terstruktur.
6. **Ekstraksi Awal**: Parser mengekstrak informasi dasar produk (ID, Nama, URL, Harga Asli, Harga Coret, Diskon, Rating Rata-rata, Nama Toko).
7. **Penyimpanan Awal**: Sistem menyimpan data dasar produk tersebut ke tabel `products` di database dengan status `has_detail = false`.

##### 3. Tahap 2: Pengambilan Detail Produk (Aktor: Colly Engine & Parser Backend)
8. **Looping Antrean**: Sistem mengambil daftar produk yang memiliki flag `has_detail = false` dalam kata kunci terkait.
9. **Jeda Waktu Acak (Dynamic Delay)**: Sebelum mengirimkan request ke setiap produk, sistem menerapkan waktu jeda acak (0.5 s/d 1.5 detik) untuk menyamarkan aktivitas bot (Anti-Bot Bypass).
10. **Unduh DOM HTML**: Library Colly Go mengirimkan request GET HTTP ke URL detail produk (*Product Detail Page* / PDP).
11. **Pengecekan Respon (HTTP 200)**:
    * **Kondisi A (Gagal/Error)**: Jika respon bukan 200, sistem mencatat pesan kegagalan pada kolom `failure_reason` di tabel `products`, lalu lanjut ke produk berikutnya.
    * **Kondisi B (Sukses 200)**: Sistem memproses dokumen HTML menggunakan CSS Selector.
12. **Ekstraksi Data Mendalam**: Pengekstrakan data stok gudang (`total_stock`), jumlah favorit (`wishlist_count`), ulasan terperinci bintang 1-5, dan daftar varian produk.
13. **Penyaringan Varian (Variant Price Thresholding)**:
    * Mencari harga varian tertinggi ($P_{\text{max}}$).
    * Menyaring varian dengan harga di bawah 40% dari $P_{\text{max}}$ (membuang harga umpan aksesoris).
    * Mengambil nilai minimum dari varian yang valid sebagai harga jual representatif produk.
14. **Anonimisasi Merchant**: Mengamankan data toko secara instan (mengubah nama asli toko menjadi kode CRC32 unik, mengaburkan subdomain URL, dan membuang avatar gambar toko).

##### 4. Tahap Finalisasi & Persistensi (Aktor: Database & Frontend)
15. **Pencatatan Snapshot**: Sistem menyimpan statistik dinamis produk ke tabel `product_snapshots` dan memperbarui flag produk menjadi `has_detail = true`.
16. **Penyelesaian Batch**: Jika seluruh antrean selesai, sistem memperbarui status pada tabel `scrape_batches` menjadi `'completed'`.
17. **Pembaruan UI**: Backend mengirimkan log status terakhir ke browser klien, dan halaman antarmuka memperbarui diagram serta indikator progres data menjadi Hijau (Clean).

#### C. Etika Penelitian & Anonimisasi Data Merchant
Untuk memenuhi kepatuhan etika penelitian ilmiah dan menjaga privasi pihak ketiga (Tokopedia & merchant/penjual), sistem PriceBoost mematuhi prinsip anonimisasi data sensitif:
1. **Anonimisasi Nama Toko (Shop Name)**: Nama asli toko tidak pernah ditampilkan di antarmuka pengguna dan tidak disimpan dalam database. Pada tingkat hulu parser scraper, nama toko riil langsung disamarkan secara algoritmis menjadi kode pengenal unik (seperti `Merchant_shop_gql_xxxx` atau `Merchant_1a2b3c4d` menggunakan checksum CRC32).
2. **Anonimisasi Domain Toko (Shop Domain)**: Subdomain domain toko riil diubah menjadi format generik (`merchant-xxxx`).
3. **Pembersihan Visual Identity (Shop Avatar)**: Sistem tidak mengambil link gambar avatar toko (`avatar_url` diset menjadi string kosong `""`) untuk memastikan tidak ada branding toko riil yang terekam di sistem.
4. **Pembersihan Startup Otomatis**: Aplikasi dilengkapi dengan startup query yang membersihkan data lama secara berkala saat inisialisasi awal database PostgreSQL, memastikan tidak ada kebocoran nama toko riil di database.

### D. Penanganan Proteksi Gambar Tokopedia CDN (Image Proxy Server-Side)
Untuk menghindari kegagalan pemuatan gambar produk akibat proteksi keamanan CDN Tokopedia (`p16-images-sign-sg.tokopedia-static.net` / `tos-alisg-...`) berupa tanda tangan URL kedaluwarsa (*Signed URLs expiration*), pembatasan CORS lintas-domain, serta error *OpaqueResponseBlocking (ORB)* dan *NS_BINDING_ABORTED* di browser klien, PriceBoost menerapkan mekanisme **Image Proxy Server-to-Server**:
1. **Backend Proxy Endpoint**: Menyediakan endpoint `/api/proxy-image?url=...` di backend Go. Backend bertindak sebagai proxy perantara yang menarik gambar dari CDN Tokopedia menggunakan HTTP client dengan header browser otentik (`User-Agent` resmi dan `Referer: https://www.tokopedia.com/`).
2. **Streaming & Caching**: Gambar dialirkan (*stream*) kembali ke browser klien dengan header `Content-Type: image/jpeg` dan cache control selama 7 hari (`Cache-Control: public, max-age=604800`) untuk efisiensi transfer data.
3. **Frontend Integration**: Seluruh gambar produk di render via URL proxy lokal secara dinamis, sehingga bypass 100% masalah pemblokiran keamanan e-commerce level klien.

### E. Variabel Penelitian: Variabel Independen (X) & Dependen (Y)
* **Variabel Dependen ($Y$)** / Target Regresi:
  * **$Y$**: `price_shown` (Harga tertera produk di pasar dalam satuan Rupiah).
* **Variabel Independen ($X$)** / Fitur Prediktor Aktif (11 Fitur):
  1. **$X_1$ (`condition_val`)**: Kondisi barang (Skala Biner: 1 = Baru, 0 = Bekas).
  2. **$X_2$ (`min_order`)**: Batas minimum pemesanan unit (Unit).
  3. **$X_3$ (`total_stock`)**: Jumlah stok produk yang tersedia (Unit).
  4. **$X_4$ (`rating`)**: Rata-rata nilai rating produk (Skala 0 - 5.0).
  5. **$X_5$ (`rating_star_5`)**: Jumlah ulasan produk bintang 5.
  6. **$X_6$ (`rating_star_4`)**: Jumlah ulasan produk bintang 4.
  7. **$X_7$ (`rating_star_3`)**: Jumlah ulasan produk bintang 3.
  8. **$X_8$ (`rating_star_2`)**: Jumlah ulasan produk bintang 2.
  9. **$X_9$ (`rating_star_1`)**: Jumlah ulasan produk bintang 1.
  10. **$X_{10}$ (`total_rating_count`)**: Akumulasi total ulasan lengkap bintang 1-5 (Indikator volume transaksi penjualan).
  11. **$X_{11}$ (`total_variants`)**: Jumlah variasi produk yang ditawarkan (Pilihan model/warna/ukuran).

> [!NOTE]
> **Catatan Pengecualian Variabel (Academic Note)**:
> Variabel jumlah wishlist (`wishlist_count`), rata-rata rating toko (`shop_rating`), dan ulasan toko (`shop_reviews`) dikumpulkan di database untuk keperluan kelengkapan data primer. Namun, **ketiganya dikecualikan dari fitur prediktor model XGBoost** karena alasan berikut:
> 1. **`wishlist_count`**: Ketersediaan data di halaman Tokopedia sangat tidak konsisten (banyak disembunyikan oleh Tokopedia untuk produk tertentu), sehingga berisiko tinggi merusak data latih dengan banyak nilai kosong (*sparse data*).
> 2. **`shop_rating`**: Memiliki tingkat variansi (*variance*) yang terlalu rendah (hampir seluruh merchant aktif Tokopedia terkonsentrasi di nilai 4.7 s/d 4.9), sehingga kurang memberikan nilai bobot informasi yang berarti bagi model XGBoost dalam memproyeksikan harga pasar produk.
> 3. **`shop_reviews`**: Nilai ulasan toko secara keseluruhan (`total_reviews`) tidak dapat diperoleh secara konsisten melalui parser DOM PDP e-commerce pada sampel aktif, menghasilkan nilai konstan 0 pada database (variansi nol). Memasukkan variabel konstan tanpa variabilitas ke dalam model regresi tidak memberikan kontribusi bobot informasi bagi algoritma *gradient boosting*.



### F. Matriks Korelasi Pearson Global
Untuk memverifikasi arah dan kekuatan hubungan linear antar variabel numerik utama (sebagai landasan analisis multikolinieritas dalam pengujian regresi skripsi), sistem menyediakan fungsi kalkulasi **Matriks Korelasi Pearson** secara terpadu.
* **Rumus Koefisien Korelasi ($r$)**:
  $$r_{xy} = \frac{\sum (x_i - \bar{x})(y_i - \bar{y})}{\sqrt{\sum (x_i - \bar{x})^2 \sum (y_i - \bar{y})^2}}$$
* **6 Variabel yang Dianalisis**: Harga Jual (`price_shown`), Batas Order (`min_order`), Stok (`total_stock`), Rating Produk (`rating`), Volume Ulasan (`total_rating_count`), dan Jumlah Varian (`total_variants`).
* **Metode Penggabungan Multi-Kategori**: Pengguna dapat memilih kata kunci kategori mana saja untuk disatukan dalam analisis. Sebelum digabungkan, sistem backend akan **menyaring outlier harga secara sinkron per kata kunci terlebih dahulu** (menggunakan batas IQR + P5 masing-masing kata kunci) untuk menghindari bias skala harga antar kategori produk yang berbeda, sehingga menjamin hasil korelasi yang valid secara statistik.

### G. Feature Importance (Tingkat Kepentingan Fitur) XGBoost
Untuk memberikan penjelasan interpretasi model (*model explainability*) yang kuat pada sidang skripsi, sistem mengukur kontribusi relatif masing-masing variabel prediktor melalui nilai **Feature Importance** bawaan dari algoritma XGBoost Regressor.
* **Metode Pengukuran (Gain/Weight)**: Skor pentingnya fitur didasarkan pada kontribusi rata-rata setiap fitur dalam mengurangi ketidakmurnian (*impurity*) di seluruh pohon keputusan yang dibangun (*split weight*).
* **Skor Normalisasi**: Total kontribusi seluruh fitur dijumlahkan dan dinormalisasikan ke rentang $0.0$ s/d $1.0$ (atau $0\%$ s/d $100\%$).
* **Fungsi Akademis**: Memungkinkan peneliti membuktikan secara empiris variabel mana yang paling memengaruhi (sensitif terhadap) penentuan harga jual pasar e-commerce.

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
* **CSS Custom Design System**: Desain antarmuka premium dengan sistem dual-tema (Tema Gelap/Dark Mode & Tema Terang/White Mode) berbasis variabel CSS dengan grid fleksibel.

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
│   │   │   ├── handlers.go      # Handlers API (Scraper, Proxy, & Delete Keyword)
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
│   │   ├── generate_heatmap.py  # Generator Grafik Korelasi Heatmap Skripsi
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
│   │   │   ├── useAuth.js       # Manajemen sesi JWT, autentikasi, dan peran pengguna (RBAC)
│   │   │   └── usePriceBoost.js # Shared State API & Actions (Scraper, Produk, & Statistik)
│   │   ├── views/
│   │   │   ├── DashboardOverview.vue  # Statistik Global & Overview Grafik
│   │   │   ├── LoginView.vue          # Halaman Login Akun Pengguna
│   │   │   ├── PriceRecommendations.vue # AI Console Terminal & Recommender
│   │   │   ├── ScraperControl.vue     # Kontrol Scraping & Live Cookie Editor
│   │   │   └── UserManagement.vue     # Manajemen Akun & Hak Akses Pengguna (RBAC)
│   │   ├── App.vue              # Main Layout & Sidebar Navigation
│   │   ├── main.js
│   │   └── style.css            # Desain System, Variable CSS, Tema Terang & Gelap
│   ├── package.json
│   └── vite.config.js
│
└── db/
    └── schema.sql               # File inisialisasi skema tabel SQL mentah
```

---

## 6. SKEMA DATABASE & HUBUNGAN RELASI (POSTGRESQL SCHEMA)

PriceBoost menggunakan database relasional PostgreSQL dengan 8 tabel utama yang dikelola oleh GORM:

```mermaid
erDiagram
    USERS {
        integer id PK
        varchar username UK
        varchar password_hash
        varchar role
        timestamp created_at
        timestamp updated_at
    }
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
* `feature_importances` (JSONB): Bobot tingkat kepentingan fitur XGBoost yang dinormalisasikan (0% - 100%).
* `log_output` (TEXT): Log jejak konsol keluaran evaluasi ML Python.

### F. Tabel `search_keywords`
Menyimpan daftar kata kunci pencarian Tokopedia yang telah didaftarkan dalam sistem.
* `id` (SERIAL, PK): Identifikasi unik kata kunci.
* `keyword` (VARCHAR, UK): Kata/frasa kunci pencarian (misal: `'kemeja denim pria'`).
* `created_at` (TIMESTAMP): Waktu kata kunci didaftarkan ke sistem.

### G. Tabel `product_keywords`
Tabel relasi jembatan (*junction table*) untuk memetakan hubungan *many-to-many* antara produk dengan kata kunci.
* `product_id` (VARCHAR, PK, FK): Referensi ke tabel `products`.
* `keyword_id` (INTEGER, PK, FK): Referensi ke tabel `search_keywords`.

### H. Tabel `scrape_batches`
Menyimpan batch log historis proses scraping yang berjalan di sistem.
* `id` (SERIAL, PK): Identifikasi unik batch.
* `batch_type` (VARCHAR): Tipe aktivitas scraping (`'search'` atau `'detail'`).
* `target_keyword` (VARCHAR): Kata kunci target yang sedang diproses.
* `start_at` (TIMESTAMP): Waktu batch scraping dimulai.
* `end_at` (TIMESTAMP): Waktu batch scraping selesai.
* `total_items` (INTEGER): Jumlah target produk dalam batch.
* `processed_items` (INTEGER): Jumlah produk yang sukses diproses.
* `status` (VARCHAR): Status proses batch (`'running'`, `'completed'`, atau `'failed'`).
* `error_message` (TEXT): Pesan kesalahan jika batch gagal diselesaikan.

### I. Tabel `users`
Menyimpan data akun pengguna sistem untuk mekanisme autentikasi dan otorisasi hak akses (RBAC).
* `id` (SERIAL, PK): Identitas pengguna unik.
* `username` (VARCHAR, UK): Nama pengguna unik untuk kredensial login.
* `password_hash` (VARCHAR): Hash password terenkripsi menggunakan algoritma bcrypt.
* `role` (VARCHAR): Peran pengguna dalam sistem (`'super_admin'`, `'admin'`, atau `'user'`).
* `created_at` (TIMESTAMP): Waktu akun pertama kali didaftarkan.
* `updated_at` (TIMESTAMP): Waktu data akun terakhir kali diperbarui.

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
   * **Deteksi Outlier Harga (Capped IQR + P5 Floor)**:
     Untuk menyaring produk anomali ekstrim secara akademis, digunakan batas deteksi pencilan *Interquartile Range* (IQR) yang dibatasi oleh batas bawah Persentil ke-5 ($P_5$) agar tidak memotong harga barang termurah yang valid. Persamaan matematis penentuan batas atas dan batas bawah didefinisikan sebagai:
     $$IQR = Q_3 - Q_1$$
     $$UpperBound = Q_3 + 1.5 \times IQR$$
     $$LowerBound_{capped} = \max\left( Q_1 - 1.5 \times IQR, P_5 \right)$$
     Di mana $Q_1$ adalah Kuartil Bawah (Persentil ke-25) dan $Q_3$ adalah Kuartil Atas (Persentil ke-75). Pembatasan batas bawah oleh $P_5$ sangat krusial di e-commerce karena jika harga berdistribusi menceng kanan (*right-skewed*), batas bawah IQR standar sering kali bernilai negatif, yang secara logis tidak valid untuk harga produk dan membuang terlalu banyak sampel harga murah. Seluruh perhitungan batas kuartil ($Q_1, Q_3, P_5$) ini dihitung secara sinkron pada sampel dataset asli yang utuh (sebelum penyaringan stok) baik di Go backend maupun Python ML untuk menghindari bias seleksi (*pre-filtering bias*).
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

### D. Deskripsi Alur Aktivitas Pelatihan Model (Training Activity Flow)
Proses pelatihan model XGBoost (XGBoost Training Flow) dirancang terstruktur menjadi 4 tahapan utama, mulai dari pemicuan oleh pengguna hingga penyimpanan hasil prediksi.

#### 1. Tahap Inisialisasi & Orkestrasi (Aktor: User & Backend API)
1. **Pemicuan Aktivitas**: Pengguna mengklik tombol "Retrain Model AI" pada Halaman Rekomendasi Harga AI (Frontend Vue 3).
2. **Request API**: Frontend mengirimkan HTTP POST Request ke endpoint backend `/api/ml/optimize` beserta ID kata kunci.
3. **Eksekusi Subprocess**: Backend server Go mengeksekusi script CLI Python `recommend.py` sebagai *background subprocess* menggunakan library `os/exec`.
4. **Aliran Log Waktu Nyata**: Output standar (`stdout`) dari proses Python secara langsung ditangkap oleh backend Go untuk disalurkan atau disimpan.

#### 2. Tahap Pengumpulan & Prapemrosesan Data (Aktor: ML Engine Python & PostgreSQL)
5. **Penarikan Dataset (Fetching)**: Script `recommend.py` membuka koneksi ke PostgreSQL dan menarik kumpulan snapshot produk tabular spesifik untuk ID kata kunci target.
6. **Validasi Jumlah Sampel**:
   * **Kondisi A (Sampel < 3)**: Sistem membatalkan training XGBoost karena data kurang, beralih menghitung persentil statistik sederhana, dan melompat ke Tahap Finalisasi.
   * **Kondisi B (Sampel >= 3)**: Data dimuat ke dalam Pandas DataFrame, dan proses Machine Learning dilanjutkan.
7. **Pembersihan Outlier (Pre-processing)**: Modul `preprocess.py` membersihkan nilai kosong dan membuang produk anomali menggunakan metode *Capped IQR (Interquartile Range)* yang dibatasi *Persentil ke-5*, serta membuang batas stok tidak wajar (> 100.000).
8. **Transformasi Fitur (Feature Engineering)**: Modul `features.py` mengubah tipe data kategorikal menjadi numerik dan menskalakan fitur angka menggunakan metode *MinMaxScaler* (Skala 0 s/d 1).

#### 3. Tahap Pelatihan Algoritma (Aktor: XGBoost & Modul ML)
9. **Cabang Strategi Berdasarkan Ukuran Data**:
   * **Kondisi A (Sampel >= 20)**: Modul `train.py` memecah dataset (80% Train, 20% Test) dan melakukan penyetelan otomatis (Hyperparameter Tuning) menggunakan **GridSearchCV** dengan *3-fold Cross Validation*. Model terbaik kemudian dipilih.
   * **Kondisi B (Sampel < 20)**: Modul menggunakan parameter model bawaan (default) dan mengevaluasi seluruh data tanpa pemisahan (*resubstitution*) untuk mengatasi keterbatasan sampel.
10. **Pelatihan Utama & Evaluasi**: Model dievaluasi, sistem menghitung metrik eror regresi seperti *Mean Absolute Error (MAE)*, *RMSE*, *MAPE*, dan *R² (Koefisien Determinasi)*.
11. **Pelatihan Ulang Final (Final Fit)**: Model dilatih ulang menggunakan 100% sampel data untuk mencapai generalisasi paling optimal pada rekomendasi.
12. **Kalkulasi Harga Rekomendasi**: Model meramalkan (predict) target harga, lalu sistem mencari titik temu persentil prediksi: Persentil 25 (Harga Ekonomis), Persentil 50 (Harga Optimal), dan Persentil 75 (Harga Premium).

#### 4. Tahap Finalisasi & Pembaruan Antarmuka (Aktor: PostgreSQL & Frontend)
13. **Penyimpanan Prediksi**: Sistem menyimpan nilai-nilai harga tier P25, P50, P75, skor keyakinan prediksi (R² sebagai Confidence Score), beserta teks log terminal ke tabel `price_recommendations`.
14. **Resolusi Endpoint**: Script Python berakhir secara sukses (Exit Code 0), dan Backend Go membalas respon HTTP 200 OK ke Frontend.
15. **Visualisasi Dinamis UI**: Frontend memberikan notifikasi "Pelatihan Selesai", mengambil ulang (re-fetch) data rekomendasi terbaru, dan *Regex Parser Client-side* menguraikan log string untuk disajikan ke tabel indikator *Monospace Dasbor* (MAE, RMSE, MAPE, Parameter Terbaik).

---

## 8. DAFTAR API ROUTE (BACKEND ENDPOINTS)

Berikut adalah daftar endpoints REST API yang diekspos oleh server backend Go:

| HTTP Method | Endpoint | Fungsi Deskripsi | Auth Required |
| :--- | :--- | :--- | :---: |
| `POST` | `/api/auth/login` | Autentikasi kredensial pengguna & pemberian token JWT. | Tidak |
| `GET` | `/api/proxy-image` | Proxy gambar server-side untuk bypass proteksi hotlinking CDN Tokopedia & ORB. | Tidak |
| `GET` | `/api/stats` | Mengambil statistik global (total produk, ulasan, dll). | Ya |
| `GET` | `/api/session` | Mengecek status dan mengambil cookie Tokopedia aktif. | Ya |
| `POST` | `/api/session` | Mengunggah session cookie baru dari browser. | Ya |
| `POST` | `/api/scrape/search` | Memicu scraping halaman pencarian Tokopedia (GraphQL). | Ya |
| `POST` | `/api/scrape/detail` | Memicu background scraper ulasan detail PDP secara global. | Ya |
| `POST` | `/api/scrape/detail/keyword` | Memicu background scraper ulasan detail PDP per keyword (bisa force-refresh). | Ya |
| `GET` | `/api/scrape/status` | Mengecek status proses background scraping yang sedang berjalan. | Ya |
| `GET` | `/api/scrape/keywords` | Mengambil list keyword terdaftar beserta progress detail PDP. | Ya |
| `DELETE` | `/api/scrape/keywords/:id` | Menghapus transaksional kata kunci, data produk yatim, log batch, dan hasil AI. | Ya |
| `GET` | `/api/scrape/batches` | Mengambil daftar riwayat seluruh batch log scraping. | Ya |
| `GET` | `/api/products` | Mengambil daftar produk (mendukung filter `keyword_id`). | Ya |
| `GET` | `/api/products/history` | Mengambil log riwayat perubahan harga produk (snapshots). | Ya |
| `POST` | `/api/products/:id/re-fetch` | Menarik ulang detail produk & gambar tunggal secara instan untuk refresh token CDN. | Ya |
| `POST` | `/api/ml/optimize` | Memicu proses training AI XGBoost per keyword. | Ya |
| `GET` | `/api/ml/recommendations` | Mengambil rekomendasi harga yang dihasilkan oleh model XGBoost. | Ya |
| `GET` | `/api/ml/dataset/download` | Mengunduh dataset produk format CSV untuk SPSS/Excel. | Ya |
| `GET` | `/api/ml/correlation` | Menghitung matriks korelasi Pearson antarvariabel produk ter-filter dari kata kunci terpilih. | Ya |
| `GET` | `/api/users` | Mengambil daftar seluruh akun terdaftar (Khusus Admin/Super Admin). | Ya (RBAC) |
| `POST` | `/api/users` | Mendaftarkan akun pengguna baru (Khusus Admin/Super Admin). | Ya (RBAC) |
| `PUT` | `/api/users/:id` | Mengubah username, password, atau role pengguna (Khusus Admin/Super Admin). | Ya (RBAC) |
| `DELETE` | `/api/users/:id` | Menghapus akun pengguna dari database (Khusus Admin/Super Admin). | Ya (RBAC) |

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
3. Masukkan variabel volume ulasan (`total_rating_count`), jumlah varian (`total_variants`), dan stok (`total_stock`) ke kotak *Independent(s)*.
4. Klik **OK**. SPSS akan menghitung tabel koefisien, nilai R-Square (R²), serta tingkat signifikansi pengaruh fitur prediktor terhadap harga jual.

### Langkah 4: Analisis Matriks Korelasi (Pearson)
Untuk membuat matriks korelasi bivariate guna menguji korelasi antar variabel independen (deteksi multikolinieritas) di SPSS:
1. Klik menu **Analyze** $\rightarrow$ **Correlate** $\rightarrow$ **Bivariate**.
2. Pindahkan seluruh variabel numerik yang ingin diuji (`price_shown`, `total_rating_count`, `total_variants`, `total_stock`, `min_order`, `rating`, `shop_reviews`) ke kotak **Variables**.
3. Di bagian *Correlation Coefficients*, centang pilihan **Pearson**.
4. Di bagian *Test of Significance*, pilih **Two-tailed** dan centang **Flag significant correlations**.
5. Klik **OK**. SPSS akan memproyeksikan tabel matriks korelasi Pearson beserta nilai signifikansi (Sig. 2-tailed) dari masing-masing pasangan variabel.

---

## 10. SISTEM KEAMANAN: AUTENTIKASI JWT & OTORISASI PERAN (RBAC)

Sistem PriceBoost dilengkapi dengan infrastruktur keamanan yang kokoh menggunakan **Stateless JWT (JSON Web Token)** untuk otentikasi sesi dan **Otorisasi Berbasis Peran (RBAC - Role-Based Access Control)** untuk mengatur batas wewenang pengguna.

### A. Alur Otentikasi Sesi (JWT)
1. **Hashing Password**: Sistem tidak pernah menyimpan password dalam bentuk teks mentah. Enkripsi satu arah dilakukan menggunakan algoritma **bcrypt** dengan cost default saat pembuatan akun.
2. **Login & Signature**: Endpoint `/api/auth/login` memvalidasi username dan mencocokkan password hash. Jika cocok, backend akan menandatangani (*sign*) sebuah JWT token menggunakan algoritma **HMAC-SHA256** dengan secret key yang diatur melalui variabel lingkungan `JWT_SECRET`.
3. **Payload Token**: Token JWT menyimpan klaim pengguna berisi:
   * `user_id`: Identitas unik basis data pengguna.
   * `username`: Nama pengguna aktif.
   * `role`: Hak akses peran pengguna.
   * `exp`: Masa kedaluwarsa sesi (ditetapkan selama 24 jam).

### B. Cara Kerja Middleware Keamanan Backend
Setiap request ke endpoint API yang terproteksi disaring oleh Gin Middleware:
1. **AuthMiddleware**:
   * Membaca header `Authorization: Bearer <token>`.
   * Melakukan verifikasi tanda tangan (*signature check*) JWT.
   * **Verifikasi Database Konsisten (Instant Revocation)**: Middleware melakukan query pencarian cepat (`Indexed Primary Key Lookup`) ke tabel `users` berdasarkan `user_id`. Jika pengguna telah dihapus atau diblokir oleh admin, request langsung dibatalkan (*abort*) dengan kode status HTTP `401 Unauthorized`. Langkah ini memastikan akun yang telah dinonaktifkan tidak dapat menyalahgunakan token lama mereka.
   * **Sinkronisasi Peran Dinamis**: Peran pengguna diambil langsung dari database terupdate pada setiap request. Jika peran diturunkan/dinaikkan, perubahan hak akses langsung berlaku instan tanpa perlu memaksa pengguna melakukan login ulang.
2. **RequireRole**:
   * Melakukan validasi apakah peran (`role`) pengguna yang melekat pada konteks request diizinkan untuk memicu endpoint tersebut. Jika tidak diizinkan, backend mengembalikan status HTTP `403 Forbidden`.

### C. Matriks Otorisasi (RBAC Matrix)
Sistem membedakan batasan operasional menjadi tiga peran pengguna:
* **Super Admin**: Hak akses mutlak. Satu-satunya peran yang berwenang melakukan CRUD akun pengguna bertipe peran `admin` dan `user`. Akun Super Admin default (`superadmin`) dilindungi oleh sistem agar tidak dapat dihapus secara tidak sengaja oleh siapa pun.
* **Admin**: Hak akses parsial. Diperbolehkan mengelola akun pengguna bertipe peran `user` biasa saja. Form dan kontrol API dibatasi sehingga Admin tidak dapat membuat Admin baru atau memodifikasi data Super Admin.
* **User Biasa**: Hak akses baca-operasional. Diizinkan melihat dashboard statistik, memicu scraper crawler, melatih ML XGBoost, dan mengekspor dataset CSV. Namun, menu **Manajemen User** disembunyikan sepenuhnya dari antarmuka mereka, dan request API CRUD User akan langsung ditolak oleh middleware backend.

---

## 11. DESAIN RESPONSIF & INTERAKSI PREMIUM SIDEBAR

Antarmuka frontend PriceBoost dirancang mengikuti standar estetika modern (minimalis glassmorphism) dengan dukungan penuh untuk berbagai ukuran layar perangkat, mulai dari Desktop, Tablet, hingga Mobile Phone.

### A. Sidebar Collapsible & Tooltip Melayang (Desktop / Tablet)
* **Logika Ciut (Collapse)**: Pengguna dapat menciutkan sidebar dari lebar penuh `250px` menjadi `72px` dengan mengklik tombol chevron di kiri bawah. Transisi lebar menggunakan kurva akselerasi `cubic-bezier(0.4, 0, 0.2, 1)` untuk menghasilkan pergerakan visual yang halus.
* **Persistensi Pilihan**: Status sidebar disimpan di dalam `localStorage`. Saat halaman di-refresh, antarmuka tetap konsisten pada mode collapsible yang dipilih sebelumnya.
* **Balon Tooltip Reaktif**: Karena teks label menu disembunyikan pada mode ciut, ditambahkan pseudo-element CSS `[title]:hover::after` yang secara dinamis memproyeksikan balon tooltip melayang di sisi kanan ikon menu saat di-hover.
* **Auto-Collapse Tablet (Lebar Layar 769px - 1024px)**: Melalui media query `@media`, tata letak sidebar otomatis menciut ke `72px` pada tablet agar visualisasi diagram statistik di layar utama tidak terpotong.

### B. Mobile Drawer Menu & Perbaikan Layout Overflow (Lebar Layar <= 768px)
* **Mobile Top Header Fixed**: Di layar HP, sidebar ditiadakan dari tata letak grid samping dan diganti dengan `.mobile-header` (tinggi `60px`) yang menempel tetap di atas layar, berisi tombol menu Hamburger dan logo brand.
* **Sliding Drawer & Overlay**: Mengklik tombol Hamburger akan meluncurkan menu sidebar dari sisi kiri (`left: -250px` ke `transform: translateX(250px)`). Lapisan overlay semi-transparan gelap kabur (`backdrop-filter: blur(4px)`) ditampilkan di belakang drawer. Mengklik area overlay ini akan langsung menutup laci menu.
* **Auto-Close on Click**: Ketika item menu diklik di HP, laci menu otomatis menutup seketika sesaat sebelum tab halaman dimuat ulang.
* **Penanganan Masalah Konten Terpotong (Layout Overflow Fix)**:
  * *Masalah*: Elemen flex-item (seperti grafik charts atau tabel detail PDP yang memiliki lebar absolut 1500px) secara default tidak dapat menciut di bawah lebar intrinsiknya (`min-width: auto`), menyebabkan halaman melebar secara horizontal melewati batas layar HP.
  * *Solusi*: Menambahkan `min-width: 0` pada kontainer utama `.main-content` dan mengubah `.app-container` di mobile menjadi `display: block !important`. Hal ini membatasi kontainer utama tepat 100% dari lebar layar HP.
  * *Scroll Tabel Lokal*: Tabel lebar tidak akan mendorong kontainer keluar dari layar; melainkan tabel tersebut mengaktifkan fitur geser lokal (`overflow-x: auto`) di dalam kontainer kartu tabelnya sendiri, menjaga layout halaman utama tetap kokoh dan pas di tengah.
  * *Relokasi Banner Scraper*: Progress drawer scraping diubah posisinya melayang di bagian bawah layar HP agar mudah dijangkau oleh jempol pengguna.

### C. Sistem Dual-Tema Premium (Dark Mode & White Mode)
* **Toggle Sesi**: Pengguna dapat berpindah secara instan antara **Tema Gelap (Dark Mode)** dan **Tema Terang (White Mode)** melalui tombol sakelar khusus di bagian bawah sidebar.
* **Transisi CSS Mulus**: Seluruh variabel warna desain (`--bg-main`, `--bg-card`, `--border-color`, `--text-primary`, dll.) beralih secara mulus menggunakan transisi CSS `transition: background-color 0.3s ease, color 0.3s ease` untuk mencegah efek kilatan cahaya tajam (*flashbang effect*) yang tidak nyaman bagi mata.
* **Reaktivitas Grafik ApexCharts**: Desain grafik diagram secara dinamis merespons tema yang aktif. Pilihan palet warna, garis kisi (*grid lines*), label sumbu X/Y, legenda, dan tooltip visual pada grafik otomatis berganti warna agar kontras keterbacaan grafik tetap optimal di kedua mode tema.
* **Persistensi Variabel**: Pilihan tema disimpan secara lokal di `localStorage`. Sistem akan memuat preferensi tema yang dipilih secara otomatis pada kunjungan berikutnya.

### D. Visualisasi Dinamis Metrik & Hyperparameter Optimal
* **Ekstraksi String Log Dinamis**: Halaman Rekomendasi Harga AI (`PriceRecommendations.vue`) dilengkapi dengan parser Regex di sisi klien untuk membedah *log output* training dari basis data. Pemecahan ini secara dinamis mengekstrak metrik evaluasi regresi (MAE, MAPE, RMSE) serta parameter optimal hasil GridSearchCV (`max_depth`, `learning_rate`, `n_estimators`, `subsample`).
* **Penyajian Grid Dasbor Monospace**: Metrik evaluasi model (MAE, MAPE, RMSE, R²) dan hyperparameter optimal disajikan dalam struktur tabel grid dasbor 5-kolom yang presisi, di mana setiap parameter memiliki label kecil di bagian atas dan nilai tebal di bawahnya, lengkap dengan media query responsif yang beralih ke 2-kolom pada perangkat mobile. Hal ini mempermudah pembacaan audit dan pelaporan data latih untuk kepentingan akademis skripsi tanpa perlu membuka log mentah.

---

## 12. FITUR DAN DESKRIPSI HALAMAN ANTARMUKA (FRONTEND PAGES)

Aplikasi frontend PriceBoost terdiri dari 5 halaman utama (views) yang diintegrasikan dalam struktur Single Page Application (SPA). Berikut adalah rincian fungsionalitas dan konten setiap halaman secara faktual:

### A. Halaman Login (`LoginView.vue`)
* **Tujuan**: Membatasi akses sistem hanya untuk pengguna terdaftar melalui protokol keamanan stateless JWT.
* **Konten & Komponen**:
  - Formulir input kredensial (Username dan Password).
  - Tombol toggle tema (Gelap/Terang) di pojok halaman.
* **Proses Sistem**:
  - Mengirimkan request POST ke `/api/auth/login`. Jika sukses, menyimpan token JWT di `localStorage` dan mereset status aplikasi menjadi terautentikasi.

### B. Dashboard Overview (`DashboardOverview.vue`)
* **Tujuan**: Menyajikan ikhtisar data hasil scraping secara global dalam bentuk visual.
* **Konten & Komponen**:
  - **5 Kartu Metrik Global**: Menampilkan total produk ter-scrape, jumlah merchant/toko unik yang terdeteksi, total snapshot historis harga, total kata kunci aktif, serta rasio kesehatan dataset siap latih.
  - **Grafik Tren Harga (ApexCharts)**: Menampilkan visualisasi rata-rata harga produk di pasar dari waktu ke waktu.
  - **Distribusi Kategori Produk & Asal Kota**: Visualisasi diagram lingkaran sebaran kategori kata kunci dan diagram batang sebaran kota merchant teraktif.
  - **Matriks Korelasi Pearson (Heatmap)**: Tabel korelasi visual dinamis bergaya Seaborn yang memadukan data dari kategori kata kunci pilihan melalui filter dropdown checkbox (floating popover) yang kompak, lengkap dengan fitur pembersihan outlier otomatis di sisi backend sebelum menghitung koefisien korelasi.


### C. Kontrol Scraper (`ScraperControl.vue`)
* **Tujuan**: Mengelola parameter input scraping dan mengontrol proses background crawler.
* **Konten & Komponen**:
  - **Pengaturan Kata Kunci**: Input teks untuk menambahkan kata kunci pencarian baru dan tombol untuk menghapus kata kunci beserta seluruh relasi produknya.
  - **Live Cookie Editor**: Kolom konfigurasi cookie Tokopedia (`_gcl_au`, `_SID_Tokopedia`, dll.) untuk otentikasi pencarian GraphQL.
  - **Tabel Daftar Kata Kunci & Progres Data**: Menampilkan bar progres segmentasi PDP dinamis (Hijau untuk Layak/Clean, Oranye untuk Pencilan/Outlier, dan Merah untuk Pending/Belum detail) lengkap dengan jumlah angka riil di bawahnya.
  - **Kontrol Batch**: Tombol "Detail" untuk membuka rincian, "Tarik Sisa" untuk melanjutkan scraping data pending, dan "Hapus" untuk menghapus data.

### D. Rekomendasi Harga AI (`PriceRecommendations.vue`)
* **Tujuan**: Menyediakan antarmuka interaktif untuk melatih model regresi XGBoost dan menganalisis sebaran harga pasar.
* **Konten & Komponen**:
  - **Kartu Hasil AI**: Menampilkan batas harga rekomendasi (Ekonomis/P25, Optimal/P50, Premium/P75).
  - **Dashboard Grid Evaluasi (5-Kolom)**: Menampilkan skor koefisien determinasi ($R^2$), metrik kesalahan regresi (MAE, MAPE, RMSE), serta 4 lencana parameter optimal XGBoost (`n_estimators`, `max_depth`, `learning_rate`, `subsample`) hasil GridSearchCV.
  - **Statistik Deskriptif Dataset**: Menyajikan tabel parameter statistik harga, stok, dan rating produk (Min, Max, Rata-rata, Standar Deviasi) dari dataset yang telah dibersihkan dari outlier.
  - **Grafik Feature Importance (ApexCharts)**: Diagram batang horizontal interaktif yang memetakan persentase tingkat pengaruh masing-masing variabel prediktor numerik terhadap model regresi XGBoost.
  - **Log Konsol Terminal**: Terminal teks reaktif yang menampilkan output *stdout* proses training Python ML secara langsung.
  - **Tombol Aksi**: Tombol *Retrain Model AI* untuk melatih ulang model, dan tombol *Download Dataset (SPSS)* untuk mengekspor data ke file CSV terstruktur.

### E. Manajemen User (`UserManagement.vue`)
* **Tujuan**: Mengelola kredensial akun pengguna sistem berbasis kontrol akses RBAC.
* **Konten & Komponen**:
  - **Form Pembuatan Pengguna**: Pendaftaran username, password, dan penentuan peran (`Super Admin`, `Admin`, atau `User`).
  - **Tabel Daftar Akun**: Daftar seluruh akun pengguna terdaftar beserta tanggal pembuatan.
  - **Aksi Akun**: Tombol edit peran/password dan tombol hapus akun (dengan proteksi protektif di mana pengguna aktif tidak dapat menghapus akunnya sendiri).
  - **Otorisasi Tampilan**: Menu ini hanya dirender dan dapat diakses jika peran pengguna adalah `Super Admin` atau `Admin`.

---
*Dokumen ini merupakan panduan resmi struktur sistem aplikasi PriceBoost dan diperbarui secara berkala sesuai dengan versi rilis kode program terbaru.*
