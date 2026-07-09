-- Schema untuk PriceBoost PostgreSQL (9 Tabel Relasional)

-- 1. Tabel Sessions
CREATE TABLE IF NOT EXISTS sessions (
    key VARCHAR(50) PRIMARY KEY,
    cookies JSONB NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 2. Tabel Shops
CREATE TABLE IF NOT EXISTS shops (
    id VARCHAR(50) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    domain VARCHAR(255) NOT NULL,
    city VARCHAR(255),
    opened_since DATE,
    avatar_url TEXT,
    rating NUMERIC(3, 2) DEFAULT 0.0,
    total_reviews INTEGER DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 3. Tabel Products
CREATE TABLE IF NOT EXISTS products (
    id VARCHAR(50) PRIMARY KEY,
    shop_id VARCHAR(50) REFERENCES shops(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    url TEXT NOT NULL,
    description TEXT,
    condition VARCHAR(50) DEFAULT 'Baru',
    min_order INTEGER DEFAULT 1,
    category VARCHAR(255),
    etalase VARCHAR(255),
    image_url TEXT,
    has_detail BOOLEAN DEFAULT FALSE,
    failure_reason VARCHAR(255),
    price_shown NUMERIC(12, 2) DEFAULT 0.0,
    price_original NUMERIC(12, 2) DEFAULT 0.0,
    discount_label VARCHAR(50),
    promo_label VARCHAR(255),
    rating NUMERIC(3, 2) DEFAULT 0.0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 4. Tabel Product Snapshots (Dinamis / Historis)
CREATE TABLE IF NOT EXISTS product_snapshots (
    id SERIAL PRIMARY KEY,
    product_id VARCHAR(50) REFERENCES products(id) ON DELETE CASCADE,
    price_shown NUMERIC(12, 2) NOT NULL,
    price_original NUMERIC(12, 2),
    discount_label VARCHAR(50),
    promo_label VARCHAR(255),
    total_stock INTEGER DEFAULT 0,
    wishlist_count INTEGER DEFAULT 0,
    rating NUMERIC(3, 2) DEFAULT 0.0,
    rating_star_5 INTEGER DEFAULT 0,
    rating_star_4 INTEGER DEFAULT 0,
    rating_star_3 INTEGER DEFAULT 0,
    rating_star_2 INTEGER DEFAULT 0,
    rating_star_1 INTEGER DEFAULT 0,
    total_variants INTEGER DEFAULT 0,
    min_variant_price NUMERIC(12, 2),
    max_variant_price NUMERIC(12, 2),
    variants_list TEXT,
    batch_id INTEGER,
    scraped_start_at TIMESTAMP WITH TIME ZONE,
    scraped_end_at TIMESTAMP WITH TIME ZONE,
    scraped_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 5. Tabel Search Keywords
CREATE TABLE IF NOT EXISTS search_keywords (
    id SERIAL PRIMARY KEY,
    keyword VARCHAR(255) UNIQUE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 6. Tabel Product Keywords (Junction Table Many-to-Many)
CREATE TABLE IF NOT EXISTS product_keywords (
    product_id VARCHAR(50) REFERENCES products(id) ON DELETE CASCADE,
    keyword_id INTEGER REFERENCES search_keywords(id) ON DELETE CASCADE,
    PRIMARY KEY (product_id, keyword_id)
);

-- 7. Tabel Scrape Batches
CREATE TABLE IF NOT EXISTS scrape_batches (
    id SERIAL PRIMARY KEY,
    batch_type VARCHAR(50) NOT NULL,
    target_keyword VARCHAR(255),
    start_at TIMESTAMP WITH TIME ZONE NOT NULL,
    end_at TIMESTAMP WITH TIME ZONE,
    total_items INTEGER DEFAULT 0,
    processed_items INTEGER DEFAULT 0,
    status VARCHAR(20) DEFAULT 'running',
    error_message TEXT
);

-- 8. Tabel Price Recommendations (AI XGBoost Output)
CREATE TABLE IF NOT EXISTS price_recommendations (
    id SERIAL PRIMARY KEY,
    keyword_id INTEGER UNIQUE REFERENCES search_keywords(id) ON DELETE CASCADE,
    keyword_name VARCHAR(255) NOT NULL,
    low_price NUMERIC(12, 2) NOT NULL,
    optimal_price NUMERIC(12, 2) NOT NULL,
    high_price NUMERIC(12, 2) NOT NULL,
    confidence_score NUMERIC(5, 2) DEFAULT 0.0,
    log_output TEXT,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 9. Tabel Users (RBAC Security)
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    role VARCHAR(50) NOT NULL DEFAULT 'user',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Indeks Kinerja Query
CREATE INDEX IF NOT EXISTS idx_products_shop_id ON products(shop_id);
CREATE INDEX IF NOT EXISTS idx_snapshots_product_id ON product_snapshots(product_id);
CREATE INDEX IF NOT EXISTS idx_snapshots_scraped_at ON product_snapshots(scraped_at);
CREATE INDEX IF NOT EXISTS idx_product_keywords_keyword_id ON product_keywords(keyword_id);
CREATE INDEX IF NOT EXISTS idx_recommendations_keyword_id ON price_recommendations(keyword_id);
CREATE INDEX IF NOT EXISTS idx_users_username ON users(username);
