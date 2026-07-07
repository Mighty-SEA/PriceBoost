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
        
        # Scan for shop ID "9127399" or "stylelaki" or "STYLELAKI"
        for k, v in cache.items():
            val_str = str(v)
            if "9127399" in val_str or "stylelaki" in val_str.lower():
                typename = "None"
                if isinstance(v, dict):
                    typename = v.get('__typename', 'None')
                print(f"- Key: {k} (Type: {typename})")
                if isinstance(v, dict):
                    # Print small details like city, domain, created, avatar
                    interesting = [x for x in ['name', 'domain', 'city', 'location', 'avatar', 'logo', 'epochShopCreated', 'isCOD', 'isCod'] if x in v]
                    if interesting:
                        print(f"  Interesting fields: {interesting}")
                        for inf in interesting:
                            print(f"    {inf}: {v[inf]}")
    else:
        print("Could not parse __cache")
else:
    print(f"HTTP Status: {res.status_code}")
