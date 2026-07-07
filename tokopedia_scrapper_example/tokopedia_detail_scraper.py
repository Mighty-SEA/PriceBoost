import sys
from curl_cffi import requests as requests_cffi
import json
import csv
import time
import os
import re
import random
import urllib.parse
from datetime import datetime

# Memaksa standar output/error untuk menggunakan UTF-8 di Windows agar kebal terhadap kesalahan encoding 'charmap' saat mem-print emoji
if sys.platform.startswith('win'):
    try:
        sys.stdout.reconfigure(encoding='utf-8')
        sys.stderr.reconfigure(encoding='utf-8')
    except AttributeError:
        pass

def clean_tokopedia_url(url):
    """Mendekode URL iklan TopAds menjadi URL produk langsung/organik."""
    if not url:
        return url
    if "ta.tokopedia.com" in url or "redirect=" in url:
        try:
            parsed_url = urllib.parse.urlparse(url)
            queries = urllib.parse.parse_qs(parsed_url.query)
            if "redirect" in queries:
                redirect_url = queries["redirect"][0]
                print(f"   [INFO] Mendekode URL iklan TopAds ke URL Produk langsung: {redirect_url[:50]}...")
                return redirect_url
        except Exception as e:
            pass
    return url

# Helper function to load session cookies
def load_session():
    if not os.path.exists('session.json'):
        print("[ERROR] session.json tidak ditemukan. Silakan login terlebih dahulu.")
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

# Helper function to scrape shop-specific details from the shop's main page
def fetch_shop_details(s, shop_domain, shop_cache):
    if not shop_domain:
        return {
            "created_date": "",
            "shop_avatar": "",
            "rating_stats": ""
        }
        
    if shop_domain in shop_cache:
        return shop_cache[shop_domain]
        
    print(f"   [INFO] Menarik detail toko dari halaman toko: {shop_domain}...")
    url = f"https://www.tokopedia.com/{shop_domain}"
    headers = {
        "Accept": "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,image/apng,*/*;q=0.8",
        "Accept-Language": "id,en-US;q=0.9,en;q=0.8",
        "Sec-Fetch-Dest": "document",
        "Sec-Fetch-Mode": "navigate",
        "Sec-Fetch-Site": "same-origin",
        "Upgrade-Insecure-Requests": "1"
    }
    
    details = {
        "created_date": "",
        "shop_avatar": "",
        "rating_stats": ""
    }
    
    try:
        response = s.get(url, headers=headers, timeout=20, http_version=1)
        if response.status_code == 200:
            html = response.text
            cache_match = re.search(r'window\.__cache\s*=\s*(\{.*?\});', html, re.DOTALL)
            if not cache_match:
                cache_match = re.search(r'window\.__cache\s*=\s*(\{.*?\})\s*(?:window\.__|$|</script>)', html, re.DOTALL)
                
            if cache_match:
                cache = json.loads(cache_match.group(1))
                
                # 1. Dibuat Pada (openSince)
                for k, v in cache.items():
                    if isinstance(v, dict) and v.get('__typename') == 'createData':
                        details["created_date"] = v.get("openSince") or ""
                        break
                        
                # 2. Avatar Toko (avatar)
                for k, v in cache.items():
                    if isinstance(v, dict) and v.get('__typename') == 'imageData':
                        details["shop_avatar"] = v.get("avatar") or ""
                        break
                        
                # 3. Rating Toko (ratingScore)
                for k, v in cache.items():
                    if isinstance(v, dict) and v.get('__typename') == 'productrevShopRating':
                        score = v.get("ratingScore") or ""
                        total = v.get("totalRating") or ""
                        details["rating_stats"] = f"{score} (Total: {total})"
                        break
                        
            # Delay minimal setelah request halaman toko agar aman
            time.sleep(random.uniform(1.2, 2.5))
        else:
            print(f"   [WARN] Halaman toko {shop_domain} merespon HTTP {response.status_code}")
    except Exception as e:
        print(f"   [WARN] Gagal menarik detail toko {shop_domain}: {e}")
        
    shop_cache[shop_domain] = details
    return details

# Main HTML parser for product pages
def fetch_html_details(s, url):
    headers = {
        "Accept": "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,image/apng,*/*;q=0.8",
        "Accept-Language": "id,en-US;q=0.9,en;q=0.8",
        "Sec-Fetch-Dest": "document",
        "Sec-Fetch-Mode": "navigate",
        "Sec-Fetch-Site": "same-origin",
        "Upgrade-Insecure-Requests": "1"
    }

    try:
        response = s.get(url, headers=headers, timeout=20, http_version=1)
        if response.status_code == 403:
            print("[WARN] Peringatan: Akses HTML diblokir (403 Forbidden).")
            return "BLOCKED_403"
        elif response.status_code == 429:
            print("[WARN] Peringatan: Terkena Rate Limit HTML (429 Too Many Requests).")
            return "BLOCKED_429"
        elif response.status_code != 200:
            print(f"[WARN] Peringatan: Respon HTML tidak sukses (HTTP {response.status_code}).")
            return None

        html = response.text
        
        # 1. Fallback specs & description parsing menggunakan regex
        pattern = r'\{"title"\s*:\s*"([^"]+)"\s*,\s*"subtitle"\s*:\s*"([^"]+)"'
        specs = {}
        for m in re.finditer(pattern, html):
            title = m.group(1).encode('ascii', 'ignore').decode('ascii')
            subtitle = m.group(2).encode('ascii', 'ignore').decode('ascii')
            specs[title] = subtitle

        desc_match = re.search(r'data-testid="lblPDPDescriptionProduk"[^>]*>(.*?)</div>', html, re.DOTALL)
        description = ""
        if desc_match:
            description = desc_match.group(1).replace("<br>", "\n").replace("<br/>", "\n").replace("<br />", "\n")
            description = re.sub('<[^<]+?>', '', description).strip()
            description = description.replace("&quot;", '"').replace("&amp;", '&').replace("&lt;", '<').replace("&gt;", '>')

        # Inisialisasi variabel rich data
        kondisi = specs.get("Kondisi", "Baru")
        min_order = specs.get("Pemesanan Minimum", "1 Buah")
        kategori = specs.get("Kategori", "")
        etalase = specs.get("Etalase", "")
        
        bintang_5 = "0 (0%)"
        bintang_4 = "0 (0%)"
        bintang_3 = "0 (0%)"
        bintang_2 = "0 (0%)"
        bintang_1 = "0 (0%)"
        
        total_varian = 0
        min_varian_price = ""
        max_varian_price = ""
        daftar_varian = ""

        # Shop fallbacks
        shop_id = ""
        shop_name = ""
        shop_domain = ""
        is_cod = "Tidak"
        total_stock = 0
        wishlist = "0"

        # Ekstrak shop domain dari URL
        try:
            parts = url.split('/')
            if len(parts) > 3:
                shop_domain = parts[3]
        except:
            pass

        # 2. Ekstrak data dari GQL Cache (__cache) di dalam HTML
        cache_match = re.search(r'window\.__cache\s*=\s*(\{.*?\});', html, re.DOTALL)
        if not cache_match:
            cache_match = re.search(r'window\.__cache\s*=\s*(\{.*?\})\s*(?:window\.__|$|</script>)', html, re.DOTALL)
            
        if cache_match:
            try:
                cache = json.loads(cache_match.group(1))
                
                # A. Kategori Breadcrumbs
                cat_keys = [k for k in cache.keys() if k.startswith("pdpCategory") and not k.startswith("pdpCategoryDetail")]
                if cat_keys:
                    cat_obj = cache[cat_keys[0]]
                    details = cat_obj.get('detail') or []
                    cat_names = []
                    for detail_ref in details:
                        ref_id = detail_ref.get('id')
                        if ref_id in cache:
                            name = cache[ref_id].get('name')
                            if name:
                                cat_names.append(name)
                    if cat_names:
                        kategori = " > ".join(cat_names)
                        
                # B. Deskripsi Alternatif dari Cache
                desc_keys = [k for k in cache.keys() if "productDetailDescription" in k]
                if desc_keys:
                    content_val = cache[desc_keys[0]].get('content')
                    if content_val:
                        description = content_val.strip()

                # C. Rating Breakdown (Bintang 1-5)
                rating_keys = [k for k in cache.keys() if "productrevGetProductRatingAndTopics" in k and "rating.detail" in k]
                ratings_map = {"1": "0", "2": "0", "3": "0", "4": "0", "5": "0"}
                for rk in rating_keys:
                    val = cache[rk]
                    rate = str(val.get('rate'))
                    total_rev = val.get('totalReviews') or "0"
                    if rate in ratings_map:
                        ratings_map[rate] = str(total_rev)
                bintang_5 = ratings_map["5"]
                bintang_4 = ratings_map["4"]
                bintang_3 = ratings_map["3"]
                bintang_2 = ratings_map["2"]
                bintang_1 = ratings_map["1"]

                # D. Shop Basic Info dari pdpBasicInfo
                basic_keys = [k for k in cache.keys() if k.startswith("pdpBasicInfo")]
                if basic_keys:
                    basic_obj = cache[basic_keys[0]]
                    shop_id = basic_obj.get('shopID') or ""
                    shop_name = basic_obj.get('shopName') or ""

                # E. Wishlist Count
                for k, v in cache.items():
                    if isinstance(v, dict) and 'wishlistCount' in v:
                        wishlist = str(v['wishlistCount'])
                        break

                # F. COD status
                is_cod_bool = False
                for k, v in cache.items():
                    if isinstance(v, dict) and 'isCOD' in v:
                        if v['isCOD'] is True:
                            is_cod_bool = True
                            break
                is_cod = "Ya" if is_cod_bool else "Tidak"

                # G. Varian & Harga Varian
                comp_keys = [k for k in cache.keys() if "components" in k and k.endswith(".data.0")]
                variant_comp = None
                for ck in comp_keys:
                    val = cache[ck]
                    if isinstance(val, dict) and "variants" in val and "children" in val:
                        variant_comp = val
                        break

                if variant_comp:
                    children_refs = variant_comp.get('children') or []
                    prices = []
                    variants_summary = []
                    
                    for ref in children_refs:
                        ref_id = ref.get('id')
                        if ref_id in cache:
                            child = cache[ref_id]
                            price = child.get('price') or 0
                            price_fmt = child.get('priceFmt') or f"Rp{price:,}"
                            disc = child.get('discPercentage') or ""
                            
                            # Opsi
                            opt_names = []
                            opt_json = child.get('optionName') or {}
                            if isinstance(opt_json, dict) and opt_json.get('type') == 'json':
                                opt_names = opt_json.get('json') or []
                            opt_str = ", ".join(opt_names)
                            
                            # Stok
                            stock_val = 0
                            stock_ref = child.get('stock') or {}
                            stock_id = stock_ref.get('id')
                            if stock_id in cache:
                                stock_val = cache[stock_id].get('stock') or 0
                                try:
                                    stock_val = int(stock_val)
                                except:
                                    pass
                            
                            prices.append(price)
                            disc_str = f" [Diskon {disc}]" if disc else ""
                            variants_summary.append(f"{opt_str}: {price_fmt} (Stok: {stock_val}){disc_str}")
                            total_stock += stock_val
                            
                    if prices:
                        total_varian = len(variants_summary)
                        min_varian_price = f"Rp{min(prices):,}"
                        max_varian_price = f"Rp{max(prices):,}"
                        daftar_varian = " | ".join(variants_summary)
                else:
                    # Single stock fallback
                    stock_keys = [k for k in cache.keys() if "pdpContentSnapshotStock" in str(cache[k]) or "stock" in k.lower()]
                    for sk in stock_keys:
                        val = cache[sk]
                        if isinstance(val, dict) and 'value' in val:
                            try:
                                total_stock = int(val['value'])
                                break
                            except:
                                pass
            except Exception as e:
                print(f"[WARN] Gagal memproses JSON cache: {e}")

        return {
            "kondisi": kondisi,
            "min_order": min_order,
            "kategori": kategori,
            "etalase": etalase,
            "deskripsi": description,
            "bintang_5": bintang_5,
            "bintang_4": bintang_4,
            "bintang_3": bintang_3,
            "bintang_2": bintang_2,
            "bintang_1": bintang_1,
            "total_varian": total_varian,
            "min_varian_price": min_varian_price,
            "max_varian_price": max_varian_price,
            "daftar_varian": daftar_varian,
            "shop_id": shop_id,
            "shop_name": shop_name,
            "shop_domain": shop_domain,
            "is_cod": is_cod,
            "total_stock": total_stock,
            "wishlist": wishlist
        }
    except Exception as e:
        print(f"[WARN] Gagal fetch HTML detail: {e}")
        return None

def run_detail_scraper(range_input=None, overwrite_mode=None):
    cookie_dict = load_session()
    if not cookie_dict:
        return False

    input_csv = 'tokopedia_search_results.csv'
    output_csv = 'tokopedia_product_details_rich.csv'
    
    if not os.path.exists(input_csv):
        print(f"[ERROR] {input_csv} tidak ditemukan. Silakan jalankan tokopedia_scraper.py terlebih dahulu.")
        return False

    # Siapkan Cache Toko lokal untuk menghindari request berulang ke toko yang sama
    shop_cache = {}

    products_to_scrape = []
    with open(input_csv, 'r', encoding='utf-8') as f:
        reader = csv.DictReader(f)
        for row in reader:
            products_to_scrape.append({
                'id': row['ID Produk'],
                'name': row['Nama Produk'],
                'price': row['Harga Nett'] or row['Harga'],
                'url': row['URL Produk'],
                'location': row.get('Lokasi Toko') or ""
            })

    total_items = len(products_to_scrape)
    print(f"[OK] Berhasil memuat {total_items} produk dari {input_csv}")
    
    if range_input is None:
        print("\n[INPUT] Masukkan rentang nomor produk yang ingin diambil detailnya:")
        print("   Contoh: '1-10' untuk mengambil 10 produk pertama")
        print("   Contoh: '5-20' untuk mengambil produk nomor 5 sampai 20")
        print("   Contoh: Tekan Enter untuk mengambil semua produk")
        range_input = input("Pilihan rentang: ").strip()
    else:
        range_input = str(range_input).strip()

    start_idx = 1
    end_idx = total_items

    if range_input:
        try:
            if '-' in range_input:
                parts = range_input.split('-')
                start_idx = int(parts[0].strip())
                end_idx = int(parts[1].strip())
            else:
                start_idx = int(range_input.strip())
                end_idx = start_idx
        except ValueError:
            print("[WARN] Input tidak valid. Memproses semua data.")
            start_idx = 1
            end_idx = total_items
            
        # Validasi batas dan normalisasi
        if start_idx < 1:
            start_idx = 1
        if end_idx > total_items:
            end_idx = total_items
        if start_idx > end_idx:
            print("[WARN] Nomor awal lebih besar dari nomor akhir. Membalikkan rentang.")
            start_idx, end_idx = end_idx, start_idx

    # Slice list produk sesuai rentang (1-indexed, maka start_idx-1 ke end_idx)
    sliced_products = products_to_scrape[start_idx-1:end_idx]
    sliced_items = len(sliced_products)
    
    if sliced_items == 0:
        print("[ERROR] Rentang nomor tidak menghasilkan data produk.")
        return False

    print(f"\n[INFO] Mempersiapkan scraper untuk produk nomor {start_idx} sampai {end_idx} (Total: {sliced_items} produk)...")
    
    # Siapkan session curl_cffi
    s = requests_cffi.Session(impersonate="chrome110")
    for k, v in cookie_dict.items():
        s.cookies.set(k, v)

    # Siapkan file output CSV dengan kolom super lengkap
    fieldnames = [
        'ID Produk', 'Nama Produk', 'Harga Tertera', 'URL Produk',
        'Wishlist Count', 'Kondisi', 'Pemesanan Minimum', 'Kategori', 'Etalase',
        'ID Toko', 'Nama Toko', 'Domain Toko', 'Kota Toko', 'Dibuat Pada',
        'Avatar Toko', 'Rating Toko (Stats)', 'Bisa COD', 'Total Stok Gudang', 
        'Rating Bintang 5', 'Rating Bintang 4', 'Rating Bintang 3', 'Rating Bintang 2', 'Rating Bintang 1',
        'Total Varian', 'Harga Varian Terendah', 'Harga Varian Tertinggi', 'Daftar Varian',
        'Deskripsi'
    ]

    # Cek mode tulis (timpa atau lanjut)
    mode = 'w'
    file_exists = os.path.exists(output_csv)
    file_empty = not file_exists or os.path.getsize(output_csv) == 0

    if file_exists and not file_empty:
        print(f"[WARN] Berkas output {output_csv} sudah memiliki data.")
        if overwrite_mode is None:
            pilih_mode = input("[INPUT] Ketik 't' untuk TIMPA (mulai baru) ATAU tekan Enter untuk LANJUTKAN/TEMPEL di bawah: ").strip().lower()
        else:
            pilih_mode = str(overwrite_mode).strip().lower()
            
        if pilih_mode != 't':
            mode = 'a'
            print("[INFO] Mode: Melanjutkan (Append). Data baru akan ditempel di baris bawah.")
        else:
            mode = 'w'
            print("[INFO] Mode: Menimpa (Overwrite). Data lama akan dihapus.")
            # Set file_empty to True so we write header again
            file_empty = True

    with open(output_csv, mode, newline='', encoding='utf-8') as out_f:
        writer = csv.DictWriter(out_f, fieldnames=fieldnames)
        # Tulis header jika file baru/kosong atau mode Timpa
        if mode == 'w' or file_empty:
            writer.writeheader()

        for idx, item in enumerate(sliced_products, 1):
            p_id = item['id']
            p_name = item['name']
            p_price = item['price']
            p_url = item['url']
            p_loc = item.get('location') or ""
            
            real_row_num = start_idx + idx - 1
            print(f"\n[{idx}/{sliced_items}] (CSV Asli: Baris {real_row_num}) Menarik detail ID {p_id} ({p_name[:35]}...)")
            
            # Bersihkan URL iklan Tokopedia (TopAds) menjadi URL langsung produk
            clean_url = clean_tokopedia_url(p_url)
            
            # Tarik HTML halaman produk (Deskripsi, Kondisi, Min Order, Kategori, Etalase, Shop Info, Stok, Varian)
            data_html = fetch_html_details(s, clean_url)
            if data_html in ["BLOCKED_403", "BLOCKED_429"]:
                cooldown = random.randint(30, 60)
                print(f"[WARN] Terdeteksi blokir/rate-limit pada HTML. Melakukan cooldown selama {cooldown} detik sebelum mencoba kembali...")
                time.sleep(cooldown)
                data_html = fetch_html_details(s, clean_url)
                if data_html in ["BLOCKED_403", "BLOCKED_429"]:
                    print("[WARN] HTML tetap terblokir setelah cooldown. Menggunakan data fallback.")
                    data_html = None
            
            # Fallback jika data_html gagal atau kosong
            if not data_html or not isinstance(data_html, dict):
                data_html = {
                    "kondisi": "Baru",
                    "min_order": "1 Buah",
                    "kategori": "",
                    "etalase": "",
                    "deskripsi": "",
                    "bintang_5": "0",
                    "bintang_4": "0",
                    "bintang_3": "0",
                    "bintang_2": "0",
                    "bintang_1": "0",
                    "total_varian": 0,
                    "min_varian_price": "",
                    "max_varian_price": "",
                    "daftar_varian": "",
                    "shop_id": "",
                    "shop_name": "",
                    "shop_domain": "",
                    "is_cod": "Tidak",
                    "total_stock": 0,
                    "wishlist": "0"
                }
            
            shop_id = data_html["shop_id"]
            shop_name = data_html["shop_name"]
            shop_domain = data_html["shop_domain"]
            shop_city = p_loc if p_loc else ""
            wishlist = data_html["wishlist"]

            # Tarik detail toko (Dibuat Pada, Avatar Toko, Rating Toko (Stats)) dari halaman tokonya
            shop_details = fetch_shop_details(s, shop_domain, shop_cache)
            
            created_date = shop_details["created_date"]
            shop_avatar = shop_details["shop_avatar"]
            rating_stats = shop_details["rating_stats"]

            # Tulis ke file CSV
            writer.writerow({
                'ID Produk': p_id,
                'Nama Produk': p_name,
                'Harga Tertera': p_price,
                'URL Produk': clean_url,
                'Wishlist Count': wishlist,
                'Kondisi': data_html["kondisi"],
                'Pemesanan Minimum': data_html["min_order"],
                'Kategori': data_html["kategori"],
                'Etalase': data_html["etalase"],
                'ID Toko': shop_id,
                'Nama Toko': shop_name,
                'Domain Toko': shop_domain,
                'Kota Toko': shop_city,
                'Dibuat Pada': created_date,
                'Avatar Toko': shop_avatar,
                'Rating Toko (Stats)': rating_stats,
                'Bisa COD': data_html["is_cod"],
                'Total Stok Gudang': data_html["total_stock"],
                'Rating Bintang 5': data_html["bintang_5"],
                'Rating Bintang 4': data_html["bintang_4"],
                'Rating Bintang 3': data_html["bintang_3"],
                'Rating Bintang 2': data_html["bintang_2"],
                'Rating Bintang 1': data_html["bintang_1"],
                'Total Varian': data_html["total_varian"],
                'Harga Varian Terendah': data_html["min_varian_price"],
                'Harga Varian Tertinggi': data_html["max_varian_price"],
                'Daftar Varian': data_html["daftar_varian"],
                'Deskripsi': data_html["deskripsi"]
            })
            
            print(f"   [OK] Berhasil memproses!")
            print(f"      [Toko] Name: {shop_name} | ID: {shop_id} | Created: {created_date} | Rating: {rating_stats}")
            print(f"      [Stok] Total: {data_html['total_stock']} | Varian: {data_html['total_varian']}")
            
            # Cooldown dinamis antar produk
            if idx % 10 == 0:
                breather = random.randint(15, 25)
                print(f"[INFO] Istirahat sejenak setelah 10 produk. Jeda aman: {breather} detik...")
                time.sleep(breather)
            else:
                jeda = round(random.uniform(2.5, 4.8), 2)
                print(f"[INFO] Jeda dinamis: {jeda} detik...")
                time.sleep(jeda)

    print(f"\n[OK] BERHASIL SELESAI! Seluruh data detail produk disimpan ke: {output_csv}")
    return True

if __name__ == "__main__":
    import sys
    print("\n" + "="*45)
    print("      TOKOPEDIA DETAIL SCRAPER (PDP RICH)      ")
    print("=============================================")
    try:
        if len(sys.argv) > 1:
            range_arg = sys.argv[1] if sys.argv[1] != "all" else ""
            overwrite_arg = sys.argv[2] if len(sys.argv) > 2 else "t"
            print(f"[CLI] Tokopedia Detail Scraper: Rentang='{range_arg}', Mode Overwrite='{overwrite_arg}'")
            success = run_detail_scraper(range_arg, overwrite_arg)
            if not success:
                print("❌ Tokopedia Detail Scraper gagal.")
                sys.exit(1)
        else:
            success = run_detail_scraper()
            if not success:
                print("❌ Tokopedia Detail Scraper gagal.")
                sys.exit(1)
    except KeyboardInterrupt:
        print("\n👋 Proses dihentikan oleh pengguna.")
        sys.exit(1)
