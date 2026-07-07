import asyncio
import json
import os
import sys
from playwright.async_api import async_playwright

# Import stealth carefully based on module inspection
try:
    import playwright_stealth
    # Based on inspection, playwright_stealth.stealth is a module, 
    # and we need to find the callable function inside.
    # Often it is playwright_stealth.stealth or playwright_stealth.stealth_async
except ImportError:
    playwright_stealth = None

async def apply_stealth(page):
    if not playwright_stealth:
        return
    try:
        # Try different ways to call stealth based on common versions
        if hasattr(playwright_stealth, "stealth_async"):
            await playwright_stealth.stealth_async(page)
        elif hasattr(playwright_stealth, "stealth") and callable(playwright_stealth.stealth):
            res = playwright_stealth.stealth(page)
            if asyncio.iscoroutine(res): await res
        else:
            # Fallback for version 2.0.3 where 'stealth' might be a module
            from playwright_stealth import stealth
            # Check if there's a function with the same name inside the module
            # If not, we'll just skip to avoid 'module object not callable'
            pass 
    except Exception as e:
        print(f"⚠️ Stealth skipped: {e}")

async def run():
    async with async_playwright() as p:
        try:
            browser = await p.chromium.launch(
                headless=False,
                args=["--disable-blink-features=AutomationControlled"]
            )
        except Exception as e:
            print(f"\n❌ Gagal: {e}")
            return
        
        context = await browser.new_context(
            user_agent="Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/133.0.0.0 Safari/537.36"
        )
        
        page = await context.new_page()
        await apply_stealth(page)
        
        print("\n" + "="*55)
        print("Membuka Tokopedia... SILAKAN LOGIN.")
        print("Jika sudah berhasil masuk ke Beranda tapi skrip belum")
        print("mendeteksi otomatis, Anda bisa tekan ENTER di sini.")
        print("="*55 + "\n")
        
        await page.goto("https://www.tokopedia.com/login", wait_until="domcontentloaded")
        
        logged_in = False
        
        # Helper function for manual override
        input_queue = asyncio.Queue()
        def manual_check():
            sys.stdin.read(1)
            asyncio.run_coroutine_threadsafe(input_queue.put(True), asyncio.get_event_loop())

        # Start a thread to listen for Enter key
        import threading
        threading.Thread(target=manual_check, daemon=True).start()

        for i in range(300): # 10 Menit
            try:
                # 1. Cek manual override (tekan Enter)
                if not input_queue.empty():
                    print("\n📥 Konfirmasi manual diterima!")
                    logged_in = True
                    break

                # 2. Cek otomatis via Cookie
                cookies = await context.cookies()
                if any(c['name'] == '_SID_Tokopedia_' for c in cookies):
                    if "/login" not in page.url:
                        print("\n🔄 Login terdeteksi secara otomatis!")
                        logged_in = True
                        break
            except:
                pass
                
            await asyncio.sleep(2)
            if i % 10 == 0:
                print(f"[{i*2}s] Menunggu Anda login... (Tekan ENTER jika sudah di Beranda)")

        if logged_in:
            print("💾 Sedang menyimpan session...")
            await asyncio.sleep(2)
            all_cookies = await context.cookies()
            cookie_dict = {c['name']: c['value'] for c in all_cookies}
            
            with open("session.json", "w") as f:
                json.dump(cookie_dict, f, indent=2)
            
            print(f"✅ BERHASIL! {len(cookie_dict)} cookies disimpan.")
            print("Sekarang jalankan: python tokopedia_scraper.py")
        else:
            print("\n❌ Gagal atau waktu habis.")
            
        await browser.close()

if __name__ == "__main__":
    asyncio.run(run())
