import sys
import os
import re
import json
from curl_cffi import requests as requests_cffi

# Memaksa standar output/error untuk menggunakan UTF-8 di Windows agar kebal terhadap kesalahan encoding 'charmap' saat mem-print emoji
if sys.platform.startswith('win'):
    try:
        sys.stdout.reconfigure(encoding='utf-8')
        sys.stderr.reconfigure(encoding='utf-8')
    except AttributeError:
        pass

url = "https://www.tokopedia.com/stylelaki/stylelaki-kemeja-lapique-casual-pria-lengan-pendek-slim-fit-anti-kusut-adem-nyaman-1734079413537637776"

s = requests_cffi.Session(impersonate="chrome110")
# Load cookies from session.json (di parent folder '../session.json')
session_path = '../session.json'
try:
    with open(session_path, 'r', encoding='utf-8') as f:
        data = json.load(f)
    cookie_dict = {}
    if isinstance(data, list):
        for c in data:
            cookie_dict[c.get("name")] = c.get("value")
    elif isinstance(data, dict):
        cookie_dict = data
    for k, v in cookie_dict.items():
        s.cookies.set(k, v)
    print(f"Loaded {len(cookie_dict)} cookies from session.json")
except Exception as e:
    print(f"Failed to load session: {e}")

headers = {
    "Accept": "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,image/apng,*/*;q=0.8",
    "Accept-Language": "id,en-US;q=0.9,en;q=0.8",
    "User-Agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/110.0.0.0 Safari/537.36"
}

res = s.get(url, headers=headers, timeout=20, http_version=1)
if res.status_code == 200:
    html = res.text
    cache_match = re.search(r'window\.__cache\s*=\s*(\{.*?\});', html, re.DOTALL)
    if not cache_match:
        cache_match = re.search(r'window\.__cache\s*=\s*(\{.*?\})\s*(?:window\.__|$|</script>)', html, re.DOTALL)

    if cache_match:
        cache = json.loads(cache_match.group(1))
        # Cari key atau value yang mengandung kata "wish" (case-insensitive)
        wishlist_keys = []
        for k, v in cache.items():
            k_str = str(k).lower()
            v_str = json.dumps(v).lower() if isinstance(v, (dict, list)) else str(v).lower()
            if "wish" in k_str or "wish" in v_str:
                wishlist_keys.append(k)
        
        print(f"Found {len(wishlist_keys)} wishlist keys:")
        for wk in wishlist_keys:
            print(f"Key: {wk} -> {cache[wk]}")
    else:
        print("Could not load GQL cache")
else:
    print(f"HTTP Status: {res.status_code}")
