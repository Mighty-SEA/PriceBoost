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

    # 1. Filter out stock outliers (> 100000 Pcs)
    if 'total_stock' in df.columns:
        initial_stock_size = len(df)
        df = df[df['total_stock'] <= 100000].copy()
        stock_dropped = initial_stock_size - len(df)
        if stock_dropped > 0:
            print(f"INFO: Dibuang {stock_dropped} produk dengan stok berlebih (> 100000 Pcs).")

    if len(df) < 4:
        return df

    q25 = df['price_shown'].quantile(0.25)
    q75 = df['price_shown'].quantile(0.75)
    p5 = df['price_shown'].quantile(0.05) # 5th percentile (cheapest 5% to exclude accessories)
    iqr = q75 - q25
    
    lower_bound = q25 - 1.5 * iqr
    if lower_bound < p5:
        lower_bound = p5
    upper_bound = q75 + 1.5 * iqr
    
    initial_size = len(df)
    df_cleaned = df[(df['price_shown'] >= lower_bound) & (df['price_shown'] <= upper_bound)].copy()
    final_size = len(df_cleaned)
    dropped_count = initial_size - final_size
    
    print(f"--- [PEMBERSIHAN OUTLIER IQR + PERSENTIL] ---")
    print(f"Q1 (25th): Rp{q25:,.2f} | Q3 (75th): Rp{q75:,.2f}")
    print(f"IQR: Rp{iqr:,.2f}")
    print(f"Batas Bawah (P5 Capped): Rp{lower_bound:,.2f} | Batas Atas: Rp{upper_bound:,.2f}")
    print(f"Jumlah Outlier Dihapus: {dropped_count} produk dari total {initial_size} data.")
    print(f"---------------------------------")
    
    if final_size == 0:
        print("WARNING: Filter IQR menghasilkan 0 data. Membatalkan pembersihan outlier untuk mencegah error.")
        return df
        
    return df_cleaned
