from selenium import webdriver
from selenium.webdriver.chrome.service import Service
from selenium.webdriver.chrome.options import Options
from webdriver_manager.chrome import ChromeDriverManager
import json
import time
import os

def start_login():
    print("\n" + "="*60)
    print("MENGGUNAKAN SELENIUM UNTUK LOGIN (DEFINITIF)")
    print("="*60 + "\n")

    chrome_options = Options()
    # Penyamaran agar tidak terdeteksi bot
    chrome_options.add_argument("--disable-blink-features=AutomationControlled")
    chrome_options.add_experimental_option("excludeSwitches", ["enable-automation"])
    chrome_options.add_experimental_option('useAutomationExtension', False)
    
    print("[*] Menyiapkan browser Chrome...")
    try:
        service = Service(ChromeDriverManager().install())
        driver = webdriver.Chrome(service=service, options=chrome_options)
    except Exception as e:
        print(f"❌ Gagal membuka Chrome: {e}")
        print("Pastikan Google Chrome sudah terinstall di komputer Anda.")
        return

    # Sembunyikan tanda automation
    driver.execute_script("Object.defineProperty(navigator, 'webdriver', {get: () => undefined})")

    try:
        print("[*] Membuka halaman login Tokopedia...")
        driver.get("https://www.tokopedia.com/login")

        print("\n" + "!"*60)
        print(" LANGKAH ANDA:")
        print(" 1. SCAN QR CODE langsung di jendela Chrome yang baru terbuka.")
        print(" 2. Klik 'SETUJUI' di aplikasi Tokopedia HP Anda.")
        print(" 3. TUNGGU BROWSER pindah ke halaman utama (Beranda).")
        print(" 4. Skrip akan menutup browser dan menyimpan session otomatis.")
        print("!"*60 + "\n")

        # Monitoring proses login
        start_time = time.time()
        timeout = 600 # Batas waktu 10 menit
        
        while time.time() - start_time < timeout:
            try:
                current_url = driver.current_url
                
                # Jika sudah bukan di halaman login/otp, berarti kemungkinan besar sudah masuk
                if "tokopedia.com" in current_url and all(x not in current_url for x in ["/login", "/otp", "/register"]):
                    # Ambil semua cookie
                    selenium_cookies = driver.get_cookies()
                    cookie_dict = {c['name']: c['value'] for c in selenium_cookies}
                    
                    # Cek apakah cookie utama sudah didapat
                    if "_SID_Tokopedia_" in cookie_dict or "SID_Tokopedia" in cookie_dict:
                        print("\n🎊 LOGIN BERHASIL TERDETEKSI!")
                        print("[*] Mengamankan session data...")
                        
                        with open("session.json", "w") as f:
                            json.dump(cookie_dict, f, indent=2)
                        
                        print(f"✅ SUKSES! {len(cookie_dict)} cookies disimpan ke session.json")
                        print("\nSekarang Anda bisa menjalankan scraper: python tokopedia_scraper.py")
                        return True
            except:
                pass
            
            time.sleep(2)
            if int(time.time() - start_time) % 30 == 0:
                print(f"[*] Masih menunggu Anda login di browser... ({int(time.time() - start_time)}s)")
        
        print("\n❌ Waktu tunggu habis. Login tidak terdeteksi.")
        return False

    except Exception as e:
        print(f"❌ Terjadi kesalahan: {e}")
        return False
    finally:
        try:
            driver.quit()
        except:
            pass

if __name__ == "__main__":
    start_login()
