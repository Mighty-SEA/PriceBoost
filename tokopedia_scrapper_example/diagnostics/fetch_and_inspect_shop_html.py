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
    print("Successfully fetched HTML!")
    
    # 1. Search for any image URL containing "avatar" or "logo" or "shop"
    urls = re.findall(r'https://[^\s"\'<>]*(?:avatar|logo|shop)[^\s"\'<>]*', html)
    print(f"\nFound {len(urls)} URLs containing avatar/logo/shop:")
    for u in list(set(urls))[:20]:
        print(f"- {u}")
        
    # 2. Look for shopID 9127399 in HTML lines
    print("\nScanning for shop ID '9127399' in HTML body:")
    body_lines = []
    for idx, line in enumerate(html.split('\n'), 1):
        if "9127399" in line:
            body_lines.append((idx, line.strip()[:180]))
            
    print(f"Found {len(body_lines)} lines containing shop ID:")
    for idx, line in body_lines[:15]:
        print(f"Line {idx}: {line}")
else:
    print(f"HTTP Status: {res.status_code}")
