from curl_cffi import requests as requests_cffi
import json
import os

GQL_URL = "https://gql.tokopedia.com/graphql/pdpMainInfo"

def load_session():
    if not os.path.exists('session.json'):
        print("❌ session.json not found")
        return None
    with open('session.json', 'r') as f:
        cookies = json.load(f)
        return cookies

def debug_gql():
    cookies = load_session()
    if not cookies:
        return
        
    product_id = "102883262896" # STYLELAKI
    user_id = cookies.get("tuid", "72753277")
    
    query = """query pdpMainInfo($productID: String!, $extParam: String, $layoutID: String) {
  pdpMainInfo(productID: $productID, extParam: $extParam, layoutID: $layoutID) {
    data {
      wishlistCount
      shopInfo {
        shopCore {
          shopID
          name
          domain
          url
        }
        shopAssets {
          avatar
        }
        createInfo {
          epochShopCreated
        }
        location
        shopCredibility {
          stats {
            value
          }
        }
        isCOD
      }
      nearestWarehouses {
        product_id
        stock
        price
        warehouse_info {
          warehouse_id
          postal_code
        }
      }
    }
  }
}"""

    payload = [{
        "operationName": "pdpMainInfo",
        "variables": {
          "productID": str(product_id),
          "extParam": "",
          "layoutID": ""
        },
        "query": query
    }]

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
        "tkpd-userid": user_id,
        "Priority": "u=4"
    }

    s = requests_cffi.Session(impersonate="chrome110")
    for k, v in cookies.items():
        s.cookies.set(k, v)
        
    print(f"Sending GQL POST to: {GQL_URL} ...")
    try:
        response = s.post(GQL_URL, json=payload, headers=headers, timeout=15, http_version=1)
        print(f"HTTP Status: {response.status_code}")
        print(f"Response Headers: {response.headers}")
        print(f"Response Text: {response.text[:2000]}")
    except Exception as e:
        print(f"Request failed: {e}")

if __name__ == "__main__":
    debug_gql()
