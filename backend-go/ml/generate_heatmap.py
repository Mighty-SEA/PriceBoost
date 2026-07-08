# generate_heatmap.py - Visualisasi Matriks Korelasi (Heatmap) untuk Skripsi
# Dijalankan menggunakan: python generate_heatmap.py atau python generate_heatmap.py [keyword_id]

import os
import sys
import argparse
import numpy as np
import pandas as pd
import matplotlib
matplotlib.use('Agg') # Force non-GUI background rendering
import matplotlib.pyplot as plt

# Tambahkan folder root backend-go/ml ke python path agar package pipeline terbaca
script_dir = os.path.dirname(os.path.abspath(__file__))
if script_dir not in sys.path:
    sys.path.append(script_dir)

from pipeline.db import get_connection, get_keyword_name, fetch_product_data
from pipeline.preprocess import handle_missing_values, remove_price_outliers
from pipeline.features import encode_categorical
from pipeline.config import SQL_COLUMNS, FEATURES

def fetch_all_product_data(conn):
    """Mengambil seluruh data produk untuk korelasi global across all keywords"""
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
    JOIN (
        SELECT DISTINCT ON (product_id) *
        FROM product_snapshots
        ORDER BY product_id, scraped_at DESC
    ) s ON s.product_id = p.id
    LEFT JOIN shops sh ON sh.id = p.shop_id
    WHERE s.price_shown > 0
    """
    cur.execute(query)
    rows = cur.fetchall()
    cur.close()
    return rows

def main():
    parser = argparse.ArgumentParser(description="Generate Correlation Heatmap for Skripsi")
    parser.add_argument("keyword_id", nargs="?", type=int, default=None, help="Optional: Keyword ID to filter correlation analysis")
    args = parser.parse_args()

    print("==================================================")
    print("  PriceBoost Correlation Matrix Generator (Heatmap)")
    print("==================================================")

    # 1. Hubungkan ke database
    conn = get_connection()

    # 2. Ambil data (Filter berdasarkan keyword_id jika disediakan, jika tidak ambil global)
    if args.keyword_id is not None:
        try:
            keyword_name = get_keyword_name(conn, args.keyword_id)
            print(f"Menganalisis Kategori: '{keyword_name}' (ID: {args.keyword_id})")
            rows = fetch_product_data(conn, args.keyword_id)
            suffix = f"_{args.keyword_id}"
            title_suffix = f" Kategori '{keyword_name}'"
        except Exception as e:
            print(f"Error: {e}")
            conn.close()
            sys.exit(1)
    else:
        print("Menganalisis Data Gabungan (Global)")
        rows = fetch_all_product_data(conn)
        suffix = "_global"
        title_suffix = " (Global Dataset)"

    print(f"Sampel data terambil: {len(rows)} produk")
    if len(rows) < 4:
        print("ERROR: Data terlalu sedikit (< 4) untuk menghitung matriks korelasi.")
        conn.close()
        sys.exit(1)

    # 3. Load ke Pandas DataFrame
    df = pd.DataFrame(rows, columns=SQL_COLUMNS)

    # 4. Preprocessing & Encoding (IQR & Capped P5 Outliers)
    df = handle_missing_values(df)
    df = remove_price_outliers(df)
    df = encode_categorical(df)

    if len(df) < 4:
        print("ERROR: Sampel data pasca filter pencilan (IQR) kurang dari 4.")
        conn.close()
        sys.exit(1)

    # 5. Hitung Matriks Korelasi Pearson (12 Fitur + 1 Dependen)
    all_vars = ['price_shown'] + FEATURES
    corr_matrix = df[all_vars].corr().fillna(0) # Fill NaN (e.g. constant variables with 0 variance) with 0.0

    # Tampilkan matriks angka di konsol agar pengguna bisa copy-paste sebagai tabel
    print("\n--- [MATRIKS KORELASI PEARSON (NUMERIK)] ---")
    print(corr_matrix.round(3))
    print("-------------------------------------------\n")

    # 6. Gambar Heatmap menggunakan Matplotlib
    fig, ax = plt.subplots(figsize=(11, 9))
    
    # Label variabel formal sesuai bab skripsi Anda
    labels = [
        'Harga Jual (Y)',
        'Kondisi (X1)',
        'Min Order (X2)',
        'Stok (X3)',
        'Rating Avg (X4)',
        'Ulasan Bintang 5 (X5)',
        'Ulasan Bintang 4 (X6)',
        'Ulasan Bintang 3 (X7)',
        'Ulasan Bintang 2 (X8)',
        'Ulasan Bintang 1 (X9)',
        'Total Ulasan (X10)',
        'Varian Produk (X11)',
        'Review Toko (X12)'
    ]

    im = ax.imshow(corr_matrix, cmap='coolwarm', vmin=-1, vmax=1)

    # Tambahkan Legend Colorbar
    cbar = ax.figure.colorbar(im, ax=ax, fraction=0.046, pad=0.04)
    cbar.ax.set_ylabel("Koefisien Korelasi Pearson (r)", rotation=-90, va="bottom", fontsize=10)

    # Atur tick label axis
    ax.set_xticks(np.arange(len(labels)))
    ax.set_yticks(np.arange(len(labels)))
    ax.set_xticklabels(labels, rotation=45, ha="right", fontsize=9)
    ax.set_yticklabels(labels, fontsize=9)

    # Tulis nilai korelasi di dalam sel kotak (anotasi teks)
    for i in range(len(labels)):
        for j in range(len(labels)):
            val = corr_matrix.iloc[i, j]
            # Sesuaikan warna teks (hitam/putih) agar kontras dengan warna background sel
            color = "white" if abs(val) > 0.55 else "black"
            ax.text(j, i, f"{val:.2f}", ha="center", va="center", color=color, fontsize=8)

    ax.set_title(f"Matriks Korelasi (Heatmap) Variabel Penelitian{title_suffix}", fontsize=12, pad=20, fontweight='bold')
    
    fig.tight_layout()

    # 7. Simpan gambar ke folder root project
    project_root = os.path.abspath(os.path.join(script_dir, "..", ".."))
    filename = f"correlation_heatmap{suffix}.png"
    output_path = os.path.join(project_root, filename)
    
    plt.savefig(output_path, dpi=300)
    plt.close()

    print(f"SUCCESS: Grafik Heatmap berhasil disimpan!")
    print(f"Path Berkas: [correlation_heatmap{suffix}.png](file:///{output_path.replace(os.sep, '/')})")
    print("==================================================")

    # Tutup koneksi database
    conn.close()

if __name__ == "__main__":
    main()
