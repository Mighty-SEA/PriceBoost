import json

with open('shop_diagnostics.json', 'r', encoding='utf-8') as f:
    data = json.load(f)

print(f"Total matched objects: {len(data)}")
types = {}
for k, v in data.items():
    if isinstance(v, dict):
        tn = v.get('__typename', 'None')
        types[tn] = types.get(tn, 0) + 1
        
        # If it's a shop type or basic info, let's print it!
        if "shop" in tn.lower() or "basicinfo" in tn.lower():
            print(f"\nKey: {k} (Type: {tn})")
            print(json.dumps(v, indent=2))

print("\n--- Object Types distribution ---")
for t, count in types.items():
    print(f"- {t}: {count}")
