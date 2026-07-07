import sys
from curl_cffi import requests as requests_cffi
import json
import csv
import time
import os
import random
import urllib.parse

# Memaksa standar output/error untuk menggunakan UTF-8 di Windows agar kebal terhadap kesalahan encoding 'charmap' saat mem-print emoji
if sys.platform.startswith('win'):
    try:
        sys.stdout.reconfigure(encoding='utf-8')
        sys.stderr.reconfigure(encoding='utf-8')
    except AttributeError:
        pass

# URL GraphQL Tokopedia
GQL_URL = "https://gql.tokopedia.com/graphql/SearchProductV5Query"

def load_session():
    if not os.path.exists('session.json'):
        print("❌ Error: session.json tidak ditemukan.")
        return None
    try:
        with open('session.json', 'r', encoding='utf-8') as f:
            data = json.load(f)
        cookie_dict = {}
        if isinstance(data, list):
            for c in data:
                cookie_dict[c.get("name")] = c.get("value")
        elif isinstance(data, dict):
            cookie_dict = data
        if "_SID_Tokopedia_" in cookie_dict:
            return cookie_dict
    except Exception as e:
        print(f"❌ Error saat membaca session.json: {e}")
    return None

def scrape_products(keyword, total_pages=1, order_by=23):
    cookie_dict = load_session()
    if not cookie_dict:
        print("❌ Gagal: Session tidak valid.")
        return False

    s = requests_cffi.Session(impersonate="chrome110")
    for k, v in cookie_dict.items():
        s.cookies.set(k, v)

    kw_encoded = urllib.parse.quote(keyword)
    user_id = cookie_dict.get("tuid", "72753277")
    
    # Headers Lengkap Sesuai HTTP Tools Anda
    headers = {
        "Accept": "*/*",
        "Accept-Language": "id,en-US;q=0.9,en;q=0.8",
        "Content-Type": "application/json",
        "Origin": "https://www.tokopedia.com",
        "Referer": "https://www.tokopedia.com/",
        "Sec-Fetch-Dest": "empty",
        "Sec-Fetch-Mode": "cors",
        "Sec-Fetch-Site": "same-site",
        "x-source": "tokopedia-lite",
        "x-device": "desktop-0.0",
        "x-tkpd-lite-service": "zeus",
        "x-version": "844d199",
        "tkpd-userid": user_id,
        "Priority": "u=4"
    }
    s.headers.update(headers)

    # QUERY LENGKAP 100% SESUAI CAPTURE ANDA
    full_gql_query = """query SearchProductV5Query($params: String!) {
  searchProductV5(params: $params) {
    header {
      totalData
      responseCode
      __typename
    }
    data {
      products {
        oldID: id
        id: id_str_auto_
        name
        url
        rating
        mediaURL {
          image
          image300
          __typename
        }
        price {
          text
          number
          original
          __typename
        }
        shop {
          name
          city
          __typename
        }
        labelGroups {
          position
          title
          __typename
        }
        __typename
      }
      __typename
    }
    __typename
  }
}"""

    all_products = []
    seen_ids = set()

    for page in range(1, total_pages + 1):
        start_offset = (page - 1) * 60
        print(f"\n[*] Scraping HALAMAN {page} (Offset: {start_offset})...")
        
        # Params string disederhanakan namun tetap mengandung field kunci
        params_str = f"device=desktop&ob={order_by}&page={page}&q={kw_encoded}&related=true&rows=60&source=search&st=product&start={start_offset}&user_id={user_id}"
        
        payload = [{
            "operationName": "SearchProductV5Query",
            "variables": {"params": params_str},
            "query": full_gql_query
        }]

        try:
            response = s.post(GQL_URL, json=payload, timeout=30, http_version=1)
            if response.status_code == 403:
                print("❌ Gagal: Akses diblokir oleh sistem anti-bot (403 Forbidden).")
                break
            elif response.status_code == 429:
                print("❌ Gagal: Terkena rate limit pembatasan frekuensi (429 Too Many Requests).")
                break
            elif response.status_code != 200:
                print(f"❌ Gagal: Respon server Tokopedia HTTP {response.status_code}.")
                break
                
            res_json = response.json()[0]
            
            if res_json.get('errors'):
                print(f"❌ GQL Error: {res_json['errors'][0].get('message')}")
                break

            data_root = res_json.get('data', {}).get('searchProductV5', {})
            products = data_root.get('data', {}).get('products', [])
            
            if not products:
                print("[*] Selesai: Tidak ada produk lagi.")
                break
            
            new_count = 0
            for p in products:
                # Ambil ID baru (id_str_auto_)
                p_id = p.get('id') or p.get('oldID')
                if p_id and p_id not in seen_ids:
                    all_products.append(p)
                    seen_ids.add(p_id)
                    new_count += 1
            
            if products:
                top = products[0]
                r_val = top.get('rating') or "0"
                s_val = "0"
                for lbl in top.get('labelGroups', []):
                    if lbl.get('position') == 'ri_product_credibility':
                        s_val = lbl.get('title')
                        break
                print(f"   > [OK] {top.get('name')[:30]}... | {s_val} | Rating: {r_val}")

            print(f"✅ Halaman {page}: Berhasil tarik {new_count} produk baru. (Total: {len(all_products)})")
            
            if page < total_pages:
                jeda = random.randint(5, 12)
                print(f"[*] Jeda aman {jeda} detik...")
                time.sleep(jeda)
            
        except Exception as e:
            print(f"❌ Terjadi kesalahan: {e}")
            break

    if all_products:
        save_to_csv(all_products)
        return True
    return False

def save_to_csv(products):
    filename = 'tokopedia_search_results.csv'
    fieldnames = [
        'ID Produk', 'Nama Produk', 'Harga', 'Harga Asli', 
        'Harga Nett', 'Diskon', 'Promo', 'Rating', 'Terjual', 
        'Nama Toko', 'Lokasi Toko', 'URL Produk', 'URL Gambar', 
        'URL Gambar 300'
    ]
    with open(filename, 'w', newline='', encoding='utf-8') as f:
        writer = csv.DictWriter(f, fieldnames=fieldnames)
        writer.writeheader()
        for p in products:
            rating = p.get('rating') or "0"
            
            # Ekstrak data dari labelGroups
            sales = "0"
            nett_price = ""
            discount = ""
            promo_label = ""
            
            for label in p.get('labelGroups', []):
                pos = label.get('position')
                title = label.get('title')
                if pos == 'ri_product_credibility':
                    sales = title
                elif pos == 'nett_price':
                    nett_price = title
                elif pos == 'ri_ribbon':
                    discount = title
                elif pos == 'promotion_label':
                    promo_label = title
                elif pos == 'final_price' and not nett_price:
                    nett_price = title
            
            # Fallback jika nett_price tidak ditemukan di labelGroups
            if not nett_price:
                nett_price = p.get('price', {}).get('text') or ""
                
            original_price = p.get('price', {}).get('original') or ""
            img_url = p.get('mediaURL', {}).get('image') or ""
            img_url_300 = p.get('mediaURL', {}).get('image300') or ""
            
            writer.writerow({
                'ID Produk': p.get('id') or p.get('oldID'),
                'Nama Produk': p.get('name'),
                'Harga': p.get('price', {}).get('text'),
                'Harga Asli': original_price,
                'Harga Nett': nett_price,
                'Diskon': discount,
                'Promo': promo_label,
                'Rating': rating,
                'Terjual': sales,
                'Nama Toko': p.get('shop', {}).get('name'),
                'Lokasi Toko': p.get('shop', {}).get('city'),
                'URL Produk': p.get('url'),
                'URL Gambar': img_url,
                'URL Gambar 300': img_url_300
            })
    print(f"\n🎊 BERHASIL! {len(products)} item unik disimpan ke {filename}")

if __name__ == "__main__":
    import sys
    order_map = {"1": 23, "2": 5, "3": 5, "4": 3, "5": 4}
    
    if len(sys.argv) > 1:
        # CLI Mode (Orchestrator or CLI run)
        # Usage: python tokopedia_scraper.py <keyword> <pages> <sort_option>
        kw = sys.argv[1]
        pages = int(sys.argv[2]) if len(sys.argv) > 2 else 1
        ch = sys.argv[3] if len(sys.argv) > 3 else "2" # Default to Terlaris (2 -> ob=5)
        print(f"\n[CLI] Tokopedia Scraper: Kata Kunci='{kw}', Halaman={pages}, Urutan Opsi={ch} (ob={order_map.get(ch, 5)})")
        try:
            success = scrape_products(kw, pages, order_map.get(ch, 5))
            if not success:
                print("❌ Tokopedia Search Scraper gagal menghasilkan data.")
                sys.exit(1)
        except Exception as e:
            print(f"Error: {e}")
            sys.exit(1)
    else:
        # Interactive Mode
        print("\n" + "═"*45)
        print("      TOKOPEDIA SCRAPER V5 (STABLE FINAL)      ")
        print("═"*45)
        kw = input("🔍 Masukkan Kata Kunci : ")
        pages = input("📄 Jumlah Halaman      : ")
        print("\n📦 Urutan: [1] Sesuai [2] Terlaris (Rekomendasi) [3] Ulasan [4] Termurah [5] Termahal")
        ch = input("👉 Pilih (1-5): ")
        try:
            success = scrape_products(kw, int(pages), order_map.get(ch, 23))
            if not success:
                sys.exit(1)
        except Exception as e:
            print(f"Error: {e}")
            sys.exit(1)
