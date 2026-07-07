from selenium import webdriver
from selenium.webdriver.edge.service import Service
from selenium.webdriver.edge.options import Options
from webdriver_manager.microsoft import EdgeChromiumDriverManager
import json
import time
import os

def run_edge_login():
    # Konfigurasi Edge (Chromium based) agar tidak terdeteksi sebagai bot
    options = Options()
    options.add_argument("--disable-blink-features=AutomationControlled")
    options.add_experimental_option("excludeSwitches", ["enable-automation"])
    options.add_experimental_option("useAutomationExtension", False)
    
    # Gunakan profile user agent standar
    options.add_argument("user-agent=Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/133.0.0.0 Safari/537.36")

    print("[*] Menyiapkan Browser Microsoft Edge...")
    try:
        # Gunakan EdgeDriverManager untuk otomatisasi download driver yang tepat
        service = Service(EdgeChromiumDriverManager().install())
        driver = webdriver.Edge(service=service, options=options)
    except Exception as e:
        print(f"❌ Gagal menyiapkan Edge: {e}")
        print("TIPS: Pastikan Microsoft Edge terpasang di komputer Anda.")
        return

    # Bypass deteksi navigator.webdriver
    driver.execute_cdp_cmd("Page.addScriptToEvaluateOnNewDocument", {
        "source": """
            Object.defineProperty(navigator, 'webdriver', {
                get: () => undefined
            })
        """
    })

    try:
        print("[*] Membuka halaman login Tokopedia di Edge...")
        driver.get("https://www.tokopedia.com/login")
        
        print("\n" + "="*60)
        print(" SILAKAN LOGIN DI JENDELA EDGE YANG TERBUKA ")
        print(" 1. Scan QR atau pakai metode login lainnya      ")
        print(" 2. Selesaikan verifikasi jika muncul             ")
        print(" 3. JANGAN TUTUP jendela Edge ini sendiri         ")
        print("="*60 + "\n")
        
        print("[*] Menunggu deteksi login otomatis...")
        
        logged_in = False
        max_wait = 300 # 5 Menit
        
        for i in range(max_wait // 2):
            try:
                current_url = driver.current_url
                is_on_auth = any(x in current_url for x in ["/login", "/otp", "/register"])
                
                cookies = driver.get_cookies()
                has_sid = any(c['name'] == '_SID_Tokopedia_' for c in cookies)
                
                if not is_on_auth and has_sid:
                    print("\n🎊 LOGIN TERDETEKSI BERHASIL!")
                    logged_in = True
                    break
            except:
                pass
            
            time.sleep(2)
            if i % 5 == 0:
                print(f"Status: Menunggu login... ({i*2} detik)")

        if logged_in:
            print("[*] Sinkronisasi cookie...")
            time.sleep(3)
            
            all_cookies = driver.get_cookies()
            cookie_dict = {c['name']: c['value'] for c in all_cookies}
            
            with open("session.json", "w") as f:
                json.dump(cookie_dict, f, indent=2)
            
            print(f"\n" + "✅"*20)
            print(f"BERHASIL! {len(cookie_dict)} cookies disimpan ke session.json")
            print("Sekarang Anda bisa menjalankan: python tokopedia_scraper.py")
            print("✅"*20 + "\n")
        else:
            print("\n❌ Login tidak terdeteksi dalam waktu 5 menit.")
            
    except Exception as e:
        print(f"❌ Terjadi kesalahan: {e}")
    finally:
        print("[*] Menutup browser...")
        driver.quit()

if __name__ == "__main__":
    try:
        run_edge_login()
    except KeyboardInterrupt:
        print("\n👋 Proses dihentikan.")
