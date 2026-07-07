from selenium import webdriver
from selenium.webdriver.chrome.service import Service
from selenium.webdriver.chrome.options import Options
from selenium.webdriver.common.by import By
from selenium.webdriver.support.ui import WebDriverWait
from selenium.webdriver.support import expected_conditions as EC
from webdriver_manager.chrome import ChromeDriverManager
import json
import time

def run_login():
    print("\n" + "="*60)
    print("MENGGUNAKAN FULL SELENIUM UNTUK LOGIN")
    print("="*60 + "\n")

    chrome_options = Options()
    # Menghilangkan deteksi bot agar tidak diblokir Akamai
    chrome_options.add_argument("--disable-blink-features=AutomationControlled")
    chrome_options.add_experimental_option("excludeSwitches", ["enable-automation"])
    chrome_options.add_experimental_option('useAutomationExtension', False)
    
    service = Service(ChromeDriverManager().install())
    driver = webdriver.Chrome(service=service, options=chrome_options)
    
    # Bypass deteksi navigator.webdriver
    driver.execute_script("Object.defineProperty(navigator, 'webdriver', {get: () => undefined})")

    try:
        print("[*] Membuka halaman login... Silakan scan QR di browser.")
        driver.get("https://www.tokopedia.com/login")

        print("\n" + "!"*60)
        print(" LANGKAH ANDA:")
        print(" 1. SCAN QR CODE yang muncul di jendela browser Chrome.")
        print(" 2. Klik 'SETUJUI' di HP Anda.")
        print(" 3. Tunggu jendela browser pindah ke Beranda Tokopedia.")
        print("!"*60 + "\n")

        # Sistem otomatis mendeteksi login (menunggu sampai URL bukan /login lagi)
        logged_in = False
        timeout = 300 # 5 Menit
        start_time = time.time()

        print("[*] Menunggu deteksi login otomatis...")
        while time.time() - start_time < timeout:
            current_url = driver.current_url
            
            # Cek apakah sudah keluar dari halaman login/otp
            if "tokopedia.com" in current_url and all(x not in current_url for x in ["/login", "/otp", "/register"]):
                # Cek tambahan: apakah cookie SID sudah ada?
                cookies = {c['name']: c['value'] for c in driver.get_cookies()}
                if "_SID_Tokopedia_" in cookies or "SID_Tokopedia" in cookies:
                    print("\n🎊 LOGIN BERHASIL TERDETEKSI!")
                    logged_in = True
                    break
            
            time.sleep(2)
            # Beri info setiap 30 detik
            if int(time.time() - start_time) % 30 == 0:
                print(f"[*] Masih menunggu... ({int(time.time() - start_time)} detik)")

        if logged_in:
            print("[*] Menjemput cookies...")
            time.sleep(3) # Tunggu sinkronisasi akhir
            final_cookies = driver.get_cookies()
            cookie_dict = {c['name']: c['value'] for c in final_cookies}
            
            with open("session.json", "w") as f:
                json.dump(cookie_dict, f, indent=2)
            
            print(f"✅ SUKSES! {len(cookie_dict)} cookies disimpan ke session.json")
            print("\nAnda sekarang bisa menjalankan scraper: python tokopedia_scraper.py")
        else:
            print("\n❌ Waktu tunggu habis. Login tidak terdeteksi.")

    except Exception as e:
        print(f"❌ Terjadi kesalahan: {e}")
    finally:
        print("\n[*] Menutup browser...")
        driver.quit()

if __name__ == "__main__":
    run_login()
