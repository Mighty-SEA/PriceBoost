import re
import json
from curl_cffi import requests as requests_cffi

url = "https://www.tokopedia.com/stylelaki/stylelaki-kemeja-lapique-casual-pria-lengan-pendek-slim-fit-anti-kusut-adem-nyaman-1734079413537637776"

s = requests_cffi.Session(impersonate="chrome110")
# Load cookies
try:
    with open('../session.json', 'r', encoding='utf-8') as f:
        data = json.load(f)
    cookie_dict = {}
    if isinstance(data, list):
        for c in data:
            cookie_dict[c.get("name")] = c.get("value")
    elif isinstance(data, dict):
        cookie_dict = data
    for k, v in cookie_dict.items():
        s.cookies.set(k, v)
except Exception as e:
    pass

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
        # Search all dict values for keys that contain wishlist
        for k, v in cache.items():
            if isinstance(v, dict):
                for sub_k, sub_v in v.items():
                    if "wish" in sub_k.lower():
                        print(f"Found match: Cache key: '{k}' -> '{sub_k}': {sub_v}")
else:
    print(f"Status: {res.status_code}")
