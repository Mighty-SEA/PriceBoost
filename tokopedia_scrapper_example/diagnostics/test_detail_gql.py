from curl_cffi import requests as requests_cffi
import json
import os
import urllib.parse

GQL_URL = "https://gql.tokopedia.com/graphql"

def load_session():
    if not os.path.exists('session.json'):
        return None
    with open('session.json', 'r') as f:
        cookies = json.load(f)
        return cookies

def try_query(operation_name, query_string, variables):
    cookie_dict = load_session()
    if not cookie_dict:
        return False, "No session"

    s = requests_cffi.Session(impersonate="chrome110")
    for k, v in cookie_dict.items():
        s.cookies.set(k, v)

    headers = {
        "Accept": "*/*",
        "Accept-Language": "id,en-US;q=0.9,en;q=0.8",
        "Content-Type": "application/json",
        "Origin": "https://www.tokopedia.com",
        "Referer": "https://www.tokopedia.com/",
        "Sec-Fetch-Dest": "empty",
        "Sec-Fetch-Mode": "cors",
        "Sec-Fetch-Site": "same-site",
        "x-source": "tokopedia-lite",
        "x-device": "desktop-0.0",
        "x-tkpd-lite-service": "zeus",
        "x-version": "844d199",
        "tkpd-userid": cookie_dict.get("tuid", "72753277"),
        "Priority": "u=4"
    }
    s.headers.update(headers)

    payload = [{
        "operationName": operation_name,
        "variables": variables,
        "query": query_string
    }]

    try:
        response = s.post(GQL_URL, json=payload, headers=headers, timeout=10, http_version=1)
        res_json = response.json()[0]
        if res_json.get('errors'):
            return False, res_json['errors'][0].get('message')
        return True, res_json.get('data')
    except Exception as e:
        return False, str(e)

if __name__ == "__main__":
    # Let's test with a real product ID from the CSV
    # Product ID: 100258733526
    product_id = "100258733526"
    product_key = "kemeja-basic-polos-dewasa-lengan-pendek-pria-bahan-soft-katun-lembut-nyerap-keringat-kemeja-berkerah-katun-slimfit-ke-meja-kemeja-unisex-distro-1731073011841795197"
    shop_domain = "raffkemejastore"

    print("=== STARTING DETAILED PDP GQL DISCOVERY ===")

    # Candidate 1: pdpGetDetail
    q1 = """query pdpGetDetail($productID: String!) {
  pdpGetDetail(productID: $productID) {
    data {
      description
      weight
      condition
    }
  }
}"""
    ok1, res1 = try_query("pdpGetDetail", q1, {"productID": product_id})
    if ok1:
        print("Candidate 1 (pdpGetDetail) SUCCEEDED!")
        print(json.dumps(res1, indent=2))
    else:
        print(f"Candidate 1 failed: {res1}")

    # Candidate 2: pdpGetLayoutV4 (or pdpGetLayout)
    # This query usually fetches all layout components
    q2 = """query pdpGetLayout($shopDomain: String!, $productKey: String!, $layoutID: String, $apiVersion: Float) {
  pdpGetLayout(shopDomain: $shopDomain, productKey: $productKey, layoutID: $layoutID, apiVersion: $apiVersion) {
    name
    value
  }
}"""
    ok2, res2 = try_query("pdpGetLayout", q2, {"shopDomain": shop_domain, "productKey": product_key, "apiVersion": 4})
    if ok2:
        print("Candidate 2 (pdpGetLayout) SUCCEEDED!")
        print(json.dumps(res2, indent=2)[:500])
    else:
        print(f"Candidate 2 failed: {res2}")
