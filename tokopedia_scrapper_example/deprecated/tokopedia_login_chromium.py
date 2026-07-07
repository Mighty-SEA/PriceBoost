import asyncio
import json
import os
from playwright.async_api import async_playwright

async def run_login():
    async with async_playwright() as p:
        print("[*] Meluncurkan Chromium...")
        # Pastikan Chromium terinstall
        try:
            browser = await p.chromium.launch(headless=False)
        except Exception:
            print("[!] Chromium belum terinstall, mengunduh sebentar...")
            os.system(f'"{sys.executable}" -m playwright install chromium')
            browser = await p.chromium.launch(headless=False)

        context = await browser.new_context(
            user_agent="Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/133.0.0.0 Safari/537.36"
        )
        
        page = await context.new_page()
        
        print("[*] Membuka halaman login Tokopedia di Chromium...")
        await page.goto("https://www.tokopedia.com/login")
        
        print("\n" + "="*60)
        print(" SILAKAN LOGIN DI JENDELA CHROMIUM YANG TERBUKA ")
        print(" 1. Scan QR atau pakai metode login lainnya      ")
        print(" 2. Selesaikan verifikasi jika muncul             ")
        print(" 3. JANGAN TUTUP jendela browser ini sendiri      ")
        print("="*60 + "\n")
        
        logged_in = False
        for i in range(150): # 5 Menit
            try:
                cookies = await context.cookies()
                has_sid = any(c['name'] == '_SID_Tokopedia_' for c in cookies)
                
                # Cek apakah sudah di beranda dan ada SID
                if has_sid and "login" not in page.url:
                    print("\n🎊 LOGIN BERHASIL!")
                    logged_in = True
                    break
            except: pass
            
            await asyncio.sleep(2)
            if i % 10 == 0:
                print(f"Status: Menunggu login di Chromium... ({i*2}s)")

        if logged_in:
            print("[*] Menyimpan cookies...")
            await asyncio.sleep(3)
            all_cookies = await context.cookies()
            cookie_dict = {c['name']: c['value'] for c in all_cookies}
            
            with open("session.json", "w") as f:
                json.dump(cookie_dict, f, indent=2)
            
            print(f"\n" + "✅"*20)
            print(f"BERHASIL! Session disimpan ke session.json")
            print("Anda sekarang bisa menjalankan: python tokopedia_scraper.py")
            print("✅"*20 + "\n")
        else:
            print("\n❌ Waktu habis.")
            
        await browser.close()

if __name__ == "__main__":
    import sys
    try:
        asyncio.run(run_login())
    except KeyboardInterrupt:
        print("\n👋 Dibatalkan.")
