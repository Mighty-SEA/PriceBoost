import re

with open('pdp_sample.html', 'r', encoding='utf-8') as f:
    html = f.read()

print("Searching pdp_sample.html for shop assets...")

# Search for any image URL containing "avatar" or "shop"
urls = re.findall(r'https://[^\s"\'<>]*(?:avatar|shop|logo)[^\s"\'<>]*', html)
print(f"Found {len(urls)} URLs containing avatar/shop/logo:")
for u in set(urls)[:20]:
    print(f"- {u}")

# Let's search for the shop domain or name near an img tag
# STYLELAKI shopID is 9127399. Let's find where 9127399 appears in HTML (outside script tags)
print("\nScanning for shop ID '9127399' in HTML body:")
body_lines = []
for idx, line in enumerate(html.split('\n'), 1):
    if "9127399" in line:
        body_lines.append((idx, line.strip()[:150]))

print(f"Found {len(body_lines)} lines containing shop ID:")
for idx, line in body_lines[:15]:
    print(f"Line {idx}: {line}")
