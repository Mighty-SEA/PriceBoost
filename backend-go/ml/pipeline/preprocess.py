# preprocess.py - Pembersihan Data & Deteksi Outlier (IQR)

import pandas as pd
import numpy as np

def handle_missing_values(df):
    """Mengisi data kosong (null/NaN) dengan nilai default yang aman"""
    # Konversi kolom-kolom desimal/numerik PostgreSQL ke float standar Python agar dibaca sebagai np.number
    cols_to_float = [
        'price_shown', 'price_original', 'min_order', 'total_stock', 
        'wishlist_count', 'rating', 'rating_star_5', 'rating_star_4', 
        'rating_star_3', 'rating_star_2', 'rating_star_1', 'total_variants',
        'shop_rating', 'shop_reviews'
    ]
    for col in cols_to_float:
        if col in df.columns:
            df[col] = pd.to_numeric(df[col], errors='coerce').fillna(0).astype(float)

    # Kolom numerik diisi dengan 0
    numeric_cols = df.select_dtypes(include=[np.number]).columns
    df[numeric_cols] = df[numeric_cols].fillna(0)
    
    # Kolom kategorikal diisi dengan string kosong
    object_cols = df.select_dtypes(include=['object']).columns
    df[object_cols] = df[object_cols].fillna("")
    
    return df

def remove_price_outliers(df):
    """Mendeteksi dan membuang outlier harga & stok menggunakan metode IQR dan batas logis"""
    if len(df) < 4:
        print("INFO: Data terlalu sedikit (< 4) untuk filter IQR. Outlier filter dilewati.")
        return df

    initial_size = len(df)

    # Hitung batas kuartil harga IQR + P5 pada sampel data asli yang utuh (menghindari pre-filtering bias)
    q25 = df['price_shown'].quantile(0.25)
    q75 = df['price_shown'].quantile(0.75)
    p5 = df['price_shown'].quantile(0.05) # 5th percentile (cheapest 5% to exclude accessories)
    iqr = q75 - q25
    
    lower_bound = q25 - 1.5 * iqr
    if lower_bound < p5:
        lower_bound = p5
    upper_bound = q75 + 1.5 * iqr

    # Terapkan filter harga wajar
    price_mask = (df['price_shown'] >= lower_bound) & (df['price_shown'] <= upper_bound)
    
    # Terapkan filter batas stok logis (<= 100000 Pcs)
    stock_mask = pd.Series(True, index=df.index)
    if 'total_stock' in df.columns:
        stock_mask = df['total_stock'] <= 100000

    # Data layak (clean) wajib memenuhi kedua kriteria di atas secara bersamaan
    df_cleaned = df[price_mask & stock_mask].copy()
    final_size = len(df_cleaned)
    dropped_count = initial_size - final_size
    
    print(f"--- [PEMBERSIHAN OUTLIER IQR + PERSENTIL (SINKRON)] ---")
    print(f"Q1 (25th): Rp{q25:,.2f} | Q3 (75th): Rp{q75:,.2f}")
    print(f"IQR: Rp{iqr:,.2f}")
    print(f"Batas Bawah (P5 Capped): Rp{lower_bound:,.2f} | Batas Atas: Rp{upper_bound:,.2f}")
    print(f"Jumlah Outlier Dihapus: {dropped_count} produk dari total {initial_size} data.")
    print(f"---------------------------------")
    
    if final_size == 0:
        print("WARNING: Filter IQR menghasilkan 0 data. Membatalkan pembersihan outlier untuk mencegah error.")
        return df
        
    return df_cleaned
