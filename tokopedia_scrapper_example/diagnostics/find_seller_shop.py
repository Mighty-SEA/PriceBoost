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
        
        # Search for the seller shop's details
        # The seller is stylelaki. Let's search keys or values for "stylelaki" or "STYLELAKI"
        print("\n--- Searching for 'stylelaki' in keys/values ---")
        for k, v in cache.items():
            # Check if STYLELAKI is in key or in value
            if "stylelaki" in k.lower() or "stylelaki" in str(v).lower():
                # Let's inspect this object
                if isinstance(v, dict):
                    print(f"Key: {k}")
                    print(json.dumps({k2: str(v[k2])[:120] for k2 in list(v.keys())[:8]}, indent=2))
                else:
                    print(f"Key: {k} -> {str(v)[:150]}")
    else:
        print("Could not parse __cache")
else:
    print(f"HTTP Status: {res.status_code}")
