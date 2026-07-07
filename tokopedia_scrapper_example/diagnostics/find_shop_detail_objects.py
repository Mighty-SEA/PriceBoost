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
        
        # Let's search keys or values for "STYLELAKI", "stylelaki", "9127399", or "Kuningan"
        print("\n--- Scanning cache entries ---")
        for k, v in cache.items():
            if isinstance(v, dict):
                # Search inside dict values
                v_str = str(v).lower()
                if "kuningan" in v_str or "stylelaki" in v_str or "9127399" in v_str or "toko" in v_str:
                    typename = v.get('__typename', '')
                    # We are highly interested in types like pdpShopInfo, pdpShopCore, pdpShopAssets, pdpShopCredibility, etc.
                    if "shop" in typename.lower() or "toko" in typename.lower() or "credibility" in typename.lower():
                        print(f"\nKey: {k} (Type: {typename})")
                        print(json.dumps(v, indent=2))
    else:
        print("Could not parse __cache")
else:
    print(f"HTTP Status: {res.status_code}")
