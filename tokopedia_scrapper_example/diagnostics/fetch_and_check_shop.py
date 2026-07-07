from curl_cffi import requests as requests_cffi
import re
import json

url = "https://www.tokopedia.com/stylelaki/stylelaki-kemeja-lapique-casual-pria-lengan-pendek-slim-fit-anti-kusut-adem-nyaman-1734079413537637776"

s = requests_cffi.Session(impersonate="chrome110")
# Load cookies from session.json
try:
    with open('session.json', 'r') as f:
        cookies = json.load(f)
        for k, v in cookies.items():
            s.cookies.set(k, v)
except:
    pass

headers = {
    "Accept": "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,image/apng,*/*;q=0.8",
    "Accept-Language": "id,en-US;q=0.9,en;q=0.8",
    "User-Agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/110.0.0.0 Safari/537.36"
}

res = s.get(url, headers=headers, timeout=20)
if res.status_code == 200:
    html = res.text
    cache_match = re.search(r'window\.__cache\s*=\s*(\{.*?\});', html, re.DOTALL)
    if not cache_match:
        cache_match = re.search(r'window\.__cache\s*=\s*(\{.*?\})\s*(?:window\.__|$|</script>)', html, re.DOTALL)
        
    if cache_match:
        cache = json.loads(cache_match.group(1))
        print("Successfully loaded cache!")
        
        # Search keys containing shop
        shop_keys = [k for k in cache.keys() if "shop" in k.lower()]
        print(f"\n--- Found {len(shop_keys)} keys containing 'shop' ---")
        for sk in shop_keys[:20]:
            print(f"Key: {sk} -> {str(cache[sk])[:150]}")
            
        # Search keys containing stock or warehouse
        stock_keys = [k for k in cache.keys() if "stock" in k.lower() or "warehouse" in k.lower()]
        print(f"\n--- Found {len(stock_keys)} keys containing 'stock'/'warehouse' ---")
        for stk in stock_keys[:10]:
            print(f"Key: {stk} -> {str(cache[stk])[:150]}")
            
        # Search keys containing cod
        cod_keys = [k for k in cache.keys() if "cod" in k.lower()]
        print(f"\n--- Found {len(cod_keys)} keys containing 'cod' ---")
        for ck in cod_keys[:10]:
            print(f"Key: {ck} -> {str(cache[ck])[:150]}")
    else:
        print("Could not parse __cache")
else:
    print(f"HTTP Status: {res.status_code}")
