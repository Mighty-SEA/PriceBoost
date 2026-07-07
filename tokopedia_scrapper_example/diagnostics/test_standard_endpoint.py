from curl_cffi import requests as requests_cffi
import json
import os

GQL_URL = "https://gql.tokopedia.com/graphql"

def try_gql(query):
    if not os.path.exists('session.json'):
        return False, "No session.json"
    with open('session.json', 'r') as f:
        cookies = json.load(f)
        
    s = requests_cffi.Session(impersonate="chrome110")
    for k, v in cookies.items():
        s.cookies.set(k, v)
        
    payload = [{
        "operationName": "pdpMainInfo",
        "variables": {
          "productID": "102883262896",
          "extParam": "",
          "layoutID": ""
        },
        "query": query
    }]

    headers = {
        "Accept": "*/*",
        "Content-Type": "application/json",
        "Origin": "https://www.tokopedia.com",
        "Referer": "https://www.tokopedia.com/",
        "x-source": "tokopedia-lite",
        "x-device": "desktop-0.0",
        "x-tkpd-lite-service": "zeus",
        "x-version": "844d199",
        "tkpd-userid": cookies.get("tuid", "72753277"),
    }

    try:
        response = s.post(GQL_URL, json=payload, headers=headers, timeout=10, http_version=1)
        res_json = response.json()[0]
        if res_json.get('errors'):
            return False, res_json['errors'][0].get('message')
        return True, res_json.get('data')
    except Exception as e:
        return False, str(e)

q_minimal = """query pdpMainInfo($productID: String!, $extParam: String, $layoutID: String) {
  pdpMainInfo(productID: $productID, extParam: $extParam, layoutID: $layoutID) {
    data {
      wishlistCount
    }
  }
}"""
ok, res = try_gql(q_minimal)
print(f"Standard GQL minimal query: OK={ok}, Res={res}")
