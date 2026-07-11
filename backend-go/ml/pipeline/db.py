# db.py - Koneksi Database PostgreSQL & Operasi I/O

import os
import sys
import psycopg2
from dotenv import load_dotenv

# Muat file .env dari folder root backend-go
load_dotenv()

def get_connection():
    """Membuka koneksi baru ke database PostgreSQL"""
    try:
        conn = psycopg2.connect(
            host=os.getenv("DB_HOST", "localhost"),
            port=os.getenv("DB_PORT", "5432"),
            database=os.getenv("DB_NAME", "priceboost"),
            user=os.getenv("DB_USER", "postgres"),
            password=os.getenv("DB_PASSWORD", "postgres")
        )
        return conn
    except Exception as e:
        print(f"ERROR: Gagal terhubung ke database PostgreSQL. Detail: {str(e)}")
        sys.exit(1)

def get_keyword_name(conn, keyword_id):
    """Mengambil nama kata kunci berdasarkan ID"""
    cur = conn.cursor()
    cur.execute("SELECT keyword FROM search_keywords WHERE id = %s", (keyword_id,))
    row = cur.fetchone()
    cur.close()
    if not row:
        print(f"ERROR: Keyword ID {keyword_id} tidak ditemukan.")
        sys.exit(1)
    return row[0]

def fetch_product_data(conn, keyword_id):
    """Mengambil dataset produk beserta snapshot terupdate dari database"""
    cur = conn.cursor()
    query = """
    SELECT 
        p.id, 
        p.condition, 
        p.min_order,
        s.price_shown, 
        s.price_original, 
        s.total_stock, 
        s.rating, 
        s.rating_star_5,
        s.rating_star_4,
        s.rating_star_3,
        s.rating_star_2,
        s.rating_star_1,
        s.total_variants,
        COALESCE(sh.total_reviews, 0) as shop_reviews
    FROM products p
    JOIN product_keywords pk ON pk.product_id = p.id
    JOIN (
        SELECT DISTINCT ON (product_id) *
        FROM product_snapshots
        ORDER BY product_id, scraped_at DESC
    ) s ON s.product_id = p.id
    LEFT JOIN shops sh ON sh.id = p.shop_id
    WHERE pk.keyword_id = %s AND s.price_shown > 0 AND p.has_detail = true
    """
    cur.execute(query, (keyword_id,))
    rows = cur.fetchall()
    cur.close()
    return rows

def save_price_recommendation(conn, keyword_id, keyword_name, low_price, optimal_price, high_price, confidence_score, feature_importances):
    """Menyimpan hasil perhitungan harga wajar AI ke database"""
    import json
    from datetime import datetime
    cur = conn.cursor()
    
    now = datetime.now()
    importances_json = json.dumps(feature_importances)
    
    upsert_query = """
    INSERT INTO price_recommendations (keyword_id, keyword_name, low_price, optimal_price, high_price, confidence_score, feature_importances, updated_at)
    VALUES (%s, %s, %s, %s, %s, %s, %s, %s)
    ON CONFLICT (keyword_id) 
    DO UPDATE SET 
        keyword_name = EXCLUDED.keyword_name,
        low_price = EXCLUDED.low_price,
        optimal_price = EXCLUDED.optimal_price,
        high_price = EXCLUDED.high_price,
        confidence_score = EXCLUDED.confidence_score,
        feature_importances = EXCLUDED.feature_importances,
        updated_at = EXCLUDED.updated_at
    """
    try:
        cur.execute(upsert_query, (
            keyword_id, 
            keyword_name, 
            float(low_price), 
            float(optimal_price), 
            float(high_price), 
            float(confidence_score), 
            importances_json,
            now
        ))
        conn.commit()
    except Exception as e:
        print(f"ERROR: Gagal menyimpan hasil rekomendasi ke database. Detail: {str(e)}")
        conn.rollback()
        sys.exit(1)
    finally:
        cur.close()
