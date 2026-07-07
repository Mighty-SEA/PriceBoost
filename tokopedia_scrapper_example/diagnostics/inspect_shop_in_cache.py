import json

with open('cache_dump.json', 'r', encoding='utf-8') as f:
    cache = json.load(f)

print("--- SHOP INFO IN CACHE ---")
shop_keys = [k for k in cache.keys() if "shop" in k.lower()]
print(f"Found {len(shop_keys)} keys containing 'shop':")
for sk in shop_keys[:25]:
    val = cache[sk]
    print(f"\nKey: {sk}")
    if isinstance(val, dict):
        print(json.dumps({k2: str(val[k2])[:150] for k2 in val.keys()[:8]}, indent=2))
    else:
        print(str(val)[:150])

print("\n--- WAREHOUSE STOCK IN CACHE ---")
wh_keys = [k for k in cache.keys() if "warehouse" in k.lower() or "stock" in k.lower()]
print(f"Found {len(wh_keys)} keys containing 'warehouse' or 'stock':")
for wk in wh_keys[:10]:
    val = cache[wk]
    print(f"\nKey: {wk}")
    if isinstance(val, dict):
        print(json.dumps({k2: str(val[k2])[:150] for k2 in val.keys()[:8]}, indent=2))
    else:
        print(str(val)[:150])
