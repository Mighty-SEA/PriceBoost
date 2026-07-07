-- Schema untuk PriceBoost PostgreSQL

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
    scraped_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Indeks untuk mempercepat pencarian & join
CREATE INDEX IF NOT EXISTS idx_products_shop_id ON products(shop_id);
CREATE INDEX IF NOT EXISTS idx_snapshots_product_id ON product_snapshots(product_id);
CREATE INDEX IF NOT EXISTS idx_snapshots_scraped_at ON product_snapshots(scraped_at);
