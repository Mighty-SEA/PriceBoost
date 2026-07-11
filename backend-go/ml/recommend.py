# recommend.py - Orchestrator Utama Pipeline ML XGBoost

import argparse
import sys
import numpy as np
import pandas as pd

# Impor fungsi-fungsi modular dari package pipeline
from pipeline.db import get_connection, get_keyword_name, fetch_product_data, save_price_recommendation
from pipeline.preprocess import handle_missing_values, remove_price_outliers
from pipeline.features import encode_categorical, scale_features
from pipeline.train import train_and_evaluate
from pipeline.config import SQL_COLUMNS

def main():
    parser = argparse.ArgumentParser(description="XGBoost Price Recommender Pipeline")
    parser.add_argument("--keyword_id", type=int, required=True, help="ID kata kunci pencarian")
    args = parser.parse_args()

    print(f"==================================================")
    print(f"  Memulai Pipeline Rekomendasi Harga XGBoost AI   ")
    print(f"==================================================")

    # 1. Buka koneksi database
    conn = get_connection()

    # 2. Ambil informasi keyword
    keyword_name = get_keyword_name(conn, args.keyword_id)
    print(f"Kata Kunci : '{keyword_name}' (ID: {args.keyword_id})")

    # 3. Tarik data dari database
    rows = fetch_product_data(conn, args.keyword_id)
    print(f"Total Data Terambil: {len(rows)} produk")

    # Evaluasi kecukupan data minimum
    if len(rows) < 3:
        print("WARNING: Data produk terdaftar terlalu sedikit untuk training XGBoost.")
        print("INFO: Menggunakan estimasi statistik sederhana berbasis persentil data pasar.")
        
        prices = [float(r[3]) for r in rows] if rows else [0.0]
        if not prices or sum(prices) == 0:
            prices = [50000.0, 75000.0, 100000.0] # default fallback
            
        low_price = float(np.percentile(prices, 25))
        optimal_price = float(np.percentile(prices, 50))
        high_price = float(np.percentile(prices, 75))
        confidence = 50.0 # Keyakinan rendah karena sampel sedikit
        importances = {}
        
        print(f"--- [METRIK STATISTIK FALLBACK] ---")
        print(f"P25 (Ekonomis) : Rp{low_price:,.2f}")
        print(f"P50 (Optimal)  : Rp{optimal_price:,.2f}")
        print(f"P75 (Premium)  : Rp{high_price:,.2f}")
        print(f"-----------------------------------")
    else:
        # 4. Load ke Pandas DataFrame
        df = pd.DataFrame(rows, columns=SQL_COLUMNS)

        # 5. Data Preprocessing (Pembersihan & IQR Outliers)
        df = handle_missing_values(df)
        df = remove_price_outliers(df)

        # 6. Transformasi & Seleksi Fitur (Categorical Encoding & Normalisasi)
        df = encode_categorical(df)
        X, y = scale_features(df)

        # 7. Training & Evaluasi Model (GridSearchCV)
        low_price, optimal_price, high_price, confidence, importances = train_and_evaluate(X, y)

    # 8. Konversi tipe data untuk SQL & simpan ke database
    low_price = float(max(0.0, round(low_price, 2)))
    optimal_price = float(max(0.0, round(optimal_price, 2)))
    high_price = float(max(0.0, round(high_price, 2)))
    confidence = float(round(confidence, 2))

    save_price_recommendation(conn, args.keyword_id, keyword_name, low_price, optimal_price, high_price, confidence, importances)
    
    # Tutup koneksi database
    conn.close()
    
    print(f"==================================================")
    print(f" Pipeline Sukses Dijalankan. Hasil Disimpan ke DB.")
    print(f"==================================================")

if __name__ == "__main__":
    main()
