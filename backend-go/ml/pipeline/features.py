# features.py - Transformasi & Normalisasi Fitur

import pandas as pd
from sklearn.preprocessing import MinMaxScaler
from .config import NUMERIC_FEATURES_TO_SCALE, FEATURES

def encode_categorical(df):
    """Melakukan encoding variabel kategorikal ke bentuk numerik"""
    # 1. Encoding kondisi barang (Baru = 1, Bekas = 0)
    df['condition_val'] = df['condition'].apply(lambda x: 1 if str(x).strip().lower() == 'baru' else 0)
    
    # 2. Penskalaan tipe kolom eksplisit ke float untuk mencegah error DMatrix
    df['price_shown'] = df['price_shown'].astype(float)
    df['rating'] = df['rating'].astype(float)
    df['shop_rating'] = df['shop_rating'].astype(float)
    df['min_order'] = df['min_order'].astype(float)
    df['total_stock'] = df['total_stock'].astype(float)
    df['wishlist_count'] = df['wishlist_count'].astype(float)
    
    df['rating_star_5'] = df['rating_star_5'].astype(float)
    df['rating_star_4'] = df['rating_star_4'].astype(float)
    df['rating_star_3'] = df['rating_star_3'].astype(float)
    df['rating_star_2'] = df['rating_star_2'].astype(float)
    df['rating_star_1'] = df['rating_star_1'].astype(float)
    
    # 3. Hitung total ulasan sebagai fitur volume penjualan
    df['total_rating_count'] = df['rating_star_5'] + df['rating_star_4'] + df['rating_star_3'] + df['rating_star_2'] + df['rating_star_1']
    
    df['total_variants'] = df['total_variants'].astype(float)
    df['shop_reviews'] = df['shop_reviews'].astype(float)
    
    return df

def scale_features(df):
    """Menormalisasi fitur numerik menggunakan MinMaxScaler (skala 0 - 1)"""
    # Pisahkan X (fitur) dan y (target)
    X = df[FEATURES].copy()
    y = df['price_shown'].copy()
    
    # Isi nilai kosong yang tersisa dengan 0
    X = X.fillna(0)
    
    # Normalisasi kolom numerik yang ditentukan
    scaler = MinMaxScaler()
    X[NUMERIC_FEATURES_TO_SCALE] = scaler.fit_transform(X[NUMERIC_FEATURES_TO_SCALE])
    
    return X, y
