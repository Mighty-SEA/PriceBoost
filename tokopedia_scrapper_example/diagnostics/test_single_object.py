from curl_cffi import requests as requests_cffi
import json
import os

GQL_URL = "https://gql.tokopedia.com/graphql/pdpMainInfo"

def load_session():
    if not os.path.exists('session.json'):
        return None
    with open('session.json', 'r') as f:
        cookies = json.load(f)
        return cookies

def try_gql(payload):
    cookies = load_session()
    if not cookies:
        return False, "No session.json"
        
    s = requests_cffi.Session(impersonate="chrome110")
    for k, v in cookies.items():
        s.cookies.set(k, v)
        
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
        res_json = response.json()
        # Handle if response is list or dict
        if isinstance(res_json, list):
            res_json = res_json[0]
        if res_json.get('errors'):
            return False, res_json['errors'][0].get('message')
        return True, res_json.get('data')
    except Exception as e:
        return False, str(e)

# Reconstructed query based on user's exact captures
q_reconstructed = """query pdpMainInfo($productID: String!, $extParam: String, $layoutID: String) {
  pdpMainInfo(productID: $productID, extParam: $extParam, layoutID: $layoutID) {
    data {
      wishlistCount
      shopFinishRate {
        finishRate
      }
      shopInfo {
        shopTier
        badgeURL
        closedInfo {
          closedNote
          reason
          detail {
            openDate
          }
        }
        isOpen
        favoriteData {
          totalFavorite
          alreadyFavorited
        }
        activeProduct
        createInfo {
          epochShopCreated
        }
        shopAssets {
          avatar
        }
        shopCore {
          domain
          shopID
          name
          shopScore
          url
          ownerID
        }
        location
        isCOD
      }
    }
  }
}"""

variables = {
  "productID": "102883262896",
  "extParam": "",
  "layoutID": ""
}

# Test 1: Batched list format
payload_list = [{
    "operationName": "pdpMainInfo",
    "variables": variables,
    "query": q_reconstructed
}]
ok1, res1 = try_gql(payload_list)
print(f"Test 1 (List format): OK={ok1}, Res={res1 if ok1 else str(res1)[:200]}")

# Test 2: Single object format
payload_single = {
    "operationName": "pdpMainInfo",
    "variables": variables,
    "query": q_reconstructed
}
ok2, res2 = try_gql(payload_single)
print(f"Test 2 (Single object format): OK={ok2}, Res={res2 if ok2 else str(res2)[:200]}")
