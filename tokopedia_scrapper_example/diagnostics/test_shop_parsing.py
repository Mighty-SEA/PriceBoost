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
        print("Loaded GQL cache successfully!")
        
        # 1. Shop ID & Name
        shop_id = ""
        shop_name = ""
        basic_keys = [k for k in cache.keys() if k.startswith("pdpBasicInfo")]
        if basic_keys:
            shop_id = cache[basic_keys[0]].get('shopID') or ""
            shop_name = cache[basic_keys[0]].get('shopName') or ""
        print(f"Shop ID: {shop_id}")
        print(f"Shop Name: {shop_name}")
        
        # 2. Shop Domain from URL
        shop_domain = ""
        try:
            parts = url.split('/')
            if len(parts) > 3:
                shop_domain = parts[3]
        except:
            pass
        print(f"Shop Domain: {shop_domain}")
        
        # 3. isCOD
        is_cod_bool = False
        for k, v in cache.items():
            if isinstance(v, dict) and 'isCOD' in v:
                if v['isCOD'] is True:
                    is_cod_bool = True
                    break
        is_cod = "Ya" if is_cod_bool else "Tidak"
        print(f"Is COD: {is_cod}")
        
        # 4. Total Stock
        total_stock = 0
        comp_keys = [k for k in cache.keys() if "components" in k and k.endswith(".data.0")]
        variant_comp = None
        for ck in comp_keys:
            val = cache[ck]
            if isinstance(val, dict) and "variants" in val and "children" in val:
                variant_comp = val
                break
                
        if variant_comp:
            children_refs = variant_comp.get('children') or []
            for ref in children_refs:
                ref_id = ref.get('id')
                if ref_id in cache:
                    child = cache[ref_id]
                    stock_ref = child.get('stock') or {}
                    stock_id = stock_ref.get('id')
                    if stock_id in cache:
                        s_val = cache[stock_id].get('stock') or 0
                        try:
                            total_stock += int(s_val)
                        except:
                            pass
        else:
            stock_keys = [k for k in cache.keys() if "pdpContentSnapshotStock" in str(cache[k]) or "stock" in k.lower()]
            for sk in stock_keys:
                val = cache[sk]
                if isinstance(val, dict) and 'value' in val:
                    try:
                        total_stock = int(val['value'])
                        break
                    except:
                        pass
        print(f"Total Stock: {total_stock}")
    else:
        print("Could not load GQL cache")
else:
    print(f"HTTP Status: {res.status_code}")
