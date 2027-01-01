<p align="center">
  <img src="docs/images/filternet_logo.svg" alt="FilterNet Logo" width="124" height="124">
</p>

<h1 align="center">FilterNet v3.2.0 (فیلترنت)</h1>

<p align="center">
  <strong>محیط گرافیکی دسکتاپ برای ویندوز، لینوکس و مک · تشخیص سقف بایت ~۱.۲ تا ۱.۴ کیلوبایت TCP و وایت‌لیست SNI مقید به ASN · تست لینک‌های IPv6 و `quota_frozen` · پریست `gfw-tcp-quota-2027` و مولد اسکریپت `ICMP + WireGuard` · رفع سقوط `MSS=48B` در کرنل لینوکس — ساخته‌شده توسط Aiden Azad (<a href="https://github.com/v7lthronyx1">V7lthronyx</a>)</strong>
</p>

<p align="center">
  <a href="README.md">English README</a> ·
  <a href="https://github.com/v7lthronyx1/filternet/releases/latest">دانلود باینری دسکتاپ</a> ·
  <a href="docs/DESKTOP_STUDIO_GUIDE.md">راهنمای کامل محیط دسکتاپ و پنل‌ها</a> ·
  <a href="docs/HIDDIFY_INTEGRATION.md">اتصال به Hiddify / Go Core</a> ·
  <a href="docs/BEGINNERS_GUIDE_FA.md">راهنمای ساده قدم‌به‌قدم</a> ·
  <a href="docs/CROSS_PLATFORM_GUIDE.md">راهنمای سیستم‌عامل‌ها</a> ·
  <a href="docs/MCI_FORENSIC_FINDINGS.md">گزارش فنی آذر ۱۴۰۵</a>
</p>

<p align="center">
  <img src="docs/images/filternet_brand_showcase.png" alt="هویت بصری و لوگوی FilterNet v3.0.0" width="100%">
</p>

---

## تازه‌های نسخه ۳.۲.۰

- **تشخیص سقف بایت ~۱.۲ تا ۱.۴ کیلوبایت TCP و وایت‌لیست SNI مقید به ASN:** مقایسه مستقیم روی آی‌پی یکسان Anycast کلودفلر (`speed.cloudflare.com` و `cdnjs.cloudflare.com` در برابر `cloudflare-ech.com`، `workers.dev` و `pages.dev`)، تست سقف آپلود `6 KB` روی هاستینگ و تست جعل SNI روی ASN نامرتبط (`POST_HANDSHAKE_TCP_QUOTA`، `ASN_BOUND_SNI_WHITELIST` و `CLOUDFLARE_ECH_BLOCKED`).
- **تحلیل قطع زودهنگام مسیر، لیست خاکستری هاستینگ و افت انتخابی UDP:** بررسی قطع/کندی میانه دانلود روی ۱۰ شبکه CDN و هاستینگ، شناسایی تانل/VPN فعال در مسیر و افت انتخابی UDP.
- **تست لینک‌های IPv6، تشخیص `quota_frozen` و اولویت‌دهی سابسکریپشن:** بررسی مستقیم آدرس‌های `[ipv6]:port`، شناسایی سرورهایی که دست می‌دهند ولی بعد از ~۱ کیلوبایت قفل می‌شوند (`quota_frozen`)، اولویت‌دهی `[ipv6-direct]`، افزودن `XHTTP mode=packet-up` و خاموش کردن اجباری `Mux`.
- **رفع باگ کرنل `MSS=48B` و شنود دوپشته `::`:** اسکریپت بهینه‌سازی VPS مقدار `net.ipv4.tcp_mtu_probing = 0` و `net.ipv4.tcp_base_mss = 1024` را اعمال می‌کند (و فایل‌های قبلی `/etc/sysctl.d/*.conf` را اصلاح می‌کند) و در سرورهای دارای IPv6 شنود دوپشته `::` را فعال می‌کند.
- **پریست `gfw-tcp-quota-2027` و مولد اسکریپت `ICMP + WireGuard`:** دستور `filternet-go tune -gen-icmp-tunnel <dir> -relay-ip <IR_IP> -exit-ip <EXIT_IP>` (و API استودیو `/api/vps/icmp-tunnel`) اسکریپت‌های آماده `exit-icmp-wg.sh` و `relay-icmp-wg.sh` را با کلید X25519، `udp2raw --raw-mode icmp`، `wg0 MTU 1320` و تایمر خودترمیم ۶۰ ثانیه‌ای می‌سازد.
- **رابط زیرفرمانی `filternet-go`:** زیرفرمان‌های `scan`، `sites`، `links`، `history`، `monitor`، `tune`، `diff`، `gui`، `update` و `version` همراه با ورود امن رمز و باینری‌های آماده `filternet-go-*`.

## قابلیت‌های نسخه ۳.۱.۰

- **طراحی تازه محیط دسکتاپ:** نتیجه اسکن به شکل کابلی ۲۴ رشته‌ای از دستگاه تو تا اینترنت جهانی کشیده می‌شود. هر رشته یک روش اتصال است که پشت فیلتر قطع می‌شود یا از آن رد می‌شود. فیروزه‌ای همیشه شبکه داخلی و بنفش همیشه بین‌الملل است.
- **بررسی سایت:** تا ۲۰ دامنه وارد کن و ببین کدام مرحله خراب است (DNS، اتصال، رمزنگاری یا پاسخ سایت). این‌طور معلوم می‌شود سایت فیلتر است، خودش به ایران سرویس نمی‌دهد، یا فقط DNS دستکاری شده است.
- **تست کانفیگ:** تأخیر، افت بسته و TLS تا سرورِ حداکثر ۶۰ لینک سنجیده و مرتب می‌شود. می‌توانی کانفیگ‌های سالم را یکجا کپی کنی یا QR آفلاین بگیری. این تست وارد حساب نمی‌شود، پس کانفیگ منقضی هم ممکن است در دسترس دیده شود.
- **تاریخچه، نمودار و مقایسه:** روند امتیاز و سرعت هر اپراتور رسم می‌شود، هر دو اسکن را می‌شود با هم مقایسه کرد و گزارش‌های JSON قدیمی را یکجا اضافه کرد.
- **پایش خودکار:** تا وقتی برنامه باز است، هر ۱۵ تا ۱۸۰ دقیقه یک اسکن سریع تکرار می‌شود و فقط تغییر واقعی فیلترینگ خبر داده می‌شود.
- **پیش‌نمایش خواناتر پنل:** فقط خط‌هایی که عوض می‌شوند نشان داده می‌شود و دکمه اعمال فقط برای همان تنظیمی فعال است که پیش‌نمایش آن را دیده‌ای.
- **رفع اشکال:** اسکن متوقف‌شده دیگر به شکل گزارش نادرست «ضعف مودم» ذخیره نمی‌شود؛ زبان، پوسته و تنظیمات اسکن بین اجراها می‌ماند؛ و متن داخل گزارش واردشده دیگر نمی‌تواند در پنجره برنامه اسکریپت اجرا کند.

## قابلیت‌های نسخه‌های ۳.۰

- **هماهنگی کامل `v3.0.2` با Hiddify:** ثبت صریح وضعیت `NotMeasured` برای گیت‌وی محلی روی پلتفرم‌هایی که سیستم‌عامل آن را گزارش نمی‌دهد (مثل Android/iOS یا نبود ابزار `ping`) همراه با نمایش `NOT MEASURED` به‌جای خطای جعلی `ISSUE` / `0.0% loss`، عدم صدور هشدار `ISP_ACCESS_HOP_LOSS_DEGRADATION` بدون اندازه‌گیری لایه ۱، و استفاده از کلیدهای واقعی `HiddifyOptions` (`remote-dns-address`، `direct-dns-address`، `block-quic`، `tls-tricks` و `mux`) در خروجی `BuildHiddifySnippetJSON`.
- **اصلاحیه `v3.0.1` (رفع ایشیو [#3](https://github.com/v7lthronyx1/filternet/issues/3)):** تشخیص بومی گیت‌وی واقعی روی **ویندوز** (`iphlpapi.dll` و فالبک `route print`) و **مک** (`route -n get`)، تست چندپورتی (`80`/`443`/`53`) همراه با فالبک `ping` برای لایه ۱، شناسایی صحیح `WSAECONNREFUSED` در ویندوز و حذف فالبک اشتباه `127.0.0.1:80`.

- **محیط گرافیکی (`FilterNet Desktop Studio`) برای ویندوز، لینوکس و مک:**
  باینری تک‌فایلی خالص Go (`CGO_ENABLED=0` بدون وابستگی خارجی و بدون CDN) با پوسته تاریک و روشن، فونت‌های آفلاین `Vazirmatn` و `JetBrains Mono`، لوگوی اختصاصی **منشور سایبری (Cyber-Prism)**، اسکن زنده (SSE)، ماتریس ۲۴ پروب DPI، تاریخچه گزارش‌ها، مقایسه ممیزی‌ها و دکمه ساخت میانبر دسکتاپ (`filternet-desktop` یا `filternet-go gui` یا `filternet gui`).
- **تنظیم خودکار پنل‌ها همراه با پیش‌نمایش Diff، بکاپ محلی و Rollback:**
  پشتیبانی کامل از **3x-ui / x-ui (سنایی)**، **Marzban (مرزبان)**، **Marzneshin (مرزنشین)**، **PasarGuard (پاسارگاد)**، **Hiddify Panel (هیدیفای)** و فایل خام **Xray / Sing-box JSON**.
- **اجرای خودکار روی سرور VPS با SSH یا اسکریپت `filternet-vps-tune.sh`:**
  تشخیص و پچ خودکار پنل‌های نصب‌شده روی سرور، فعال‌سازی `BBR` / `fq` / `TCP Fast Open` / `MTU probing` و پین اختیاری نود سالم Fastly با بکاپ در `/var/backups/filternet-*`.
- **بهینه‌ساز سابسکریپشن، لینک و WireGuard بدون نیاز به دسترسی سرور:**
  تغییر خودکار SNIهای مسدود، افزودن فرگمنت TLS، تنظیم `fp=chrome` و `alpn=h2,http/1.1`، انتقال پروتکل‌های مسدود UDP/QUIC به انتهای لیست و تولید خروجی **Links / Config**، **Base64 Sub**، **Hiddify / Sing-box JSON** و **Xray Client JSON**.

---

## تصاویر محیط گرافیکی نسخه دسکتاپ (نسخه ۳.۲.۰)

| وضعیت، پوسته تیره فارسی | وضعیت، پوسته روشن انگلیسی |
| :---: | :---: |
| ![محیط تاریک FilterNet Studio](docs/images/08_studio_scanner_dark_fa.png) | ![محیط روشن FilterNet Studio](docs/images/09_studio_scanner_light_en.png) |

| صفحه سرور، پیش‌نمایش تغییرات | اسکریپت خودکار VPS و SSH |
| :---: | :---: |
| ![پیش‌نمایش تغییرات تنظیمات Xray](docs/images/10_studio_panel_tuner_fa.png) | ![اسکریپت VPS و SSH](docs/images/11_studio_vps_ssh_fa.png) |

| بهینه‌سازی و تست کانفیگ | تاریخچه، نمودار و مقایسه |
| :---: | :---: |
| ![بهینه‌ساز سابسکریپشن](docs/images/12_studio_sub_optimizer_fa.png) | ![تاریخچه و مقایسه دو اسکن](docs/images/13_studio_report_diff_fa.png) |

| بررسی سایت |
| :---: |
| ![بررسی مرحله‌به‌مرحله چند سایت](docs/images/14_studio_site_check_fa.png) |

---

## دانلود و نصب سریع (۳ روش)

### روش ۱: دانلود مستقیم فایل آماده دسکتاپ (ساده‌ترین راه)
از صفحه **[GitHub Releases](https://github.com/v7lthronyx1/filternet/releases/latest)** باینری سیستم‌عامل خودتان را همراه با `SHA256SUMS.txt` دانلود کنید:

- **ویندوز ۱۰ و ۱۱:** `filternet-desktop-windows-amd64.exe` (یا `arm64.exe`) — دو بار کلیک کنید.
- **لینوکس:** `filternet-desktop-linux-amd64` (یا `arm64`):
  ```bash
  chmod +x filternet-desktop-linux-amd64
  ./filternet-desktop-linux-amd64 -lang fa
  ```
- **مک (اپل‌سیلیکون / اینتل):** `filternet-desktop-macos-arm64` (یا `amd64`):
  ```bash
  chmod +x filternet-desktop-macos-arm64
  xattr -dr com.apple.quarantine filternet-desktop-macos-arm64
  ./filternet-desktop-macos-arm64 -lang fa
  ```

### روش ۲: نصب یک‌دستوری (CLI + دانلود خودکار محیط دسکتاپ)

**ویندوز (PowerShell):**
```powershell
irm https://raw.githubusercontent.com/v7lthronyx1/filternet/main/install.ps1 | iex
filternet-desktop
filternet menu --lang fa
```

**مک، لینوکس و اندروید (Termux):**
```bash
curl -fsSL https://raw.githubusercontent.com/v7lthronyx1/filternet/main/install.sh | bash
filternet-desktop
filternet menu --lang fa
```

### روش ۳: ساخت از سورس Go (`Go 1.22+` بدون وابستگی)
```bash
git clone https://github.com/v7lthronyx1/filternet.git
cd filternet
bash scripts/build-desktop.sh dist
./dist/filternet-desktop-linux-amd64 -lang fa
```

---

## آموزش کامل بخش‌های FilterNet Studio و پنل‌ها

برای راهنمای فیلدبه‌فیلد به همراه نکات امنیتی، صفحه **[docs/DESKTOP_STUDIO_GUIDE.md](docs/DESKTOP_STUDIO_GUIDE.md)** را ببینید.

### ۱. اسکن زنده و داشبورد جرم‌شناسی
1. **پروفایل منطقه** (`ir` و غیره) را انتخاب کنید. اگر VPN روشن است، از منوی **کارت شبکه** در **تنظیمات اسکن** اینترنت واقعی خودتان (مثل `eth0` یا USB tether) را انتخاب کنید تا فیلترنت بدون قطع VPN مسیر واقعی اپراتور را بسنجد.
2. تیک **پنهان کردن آی‌پی در گزارش** را روشن نگه دارید و **شروع اسکن** را بزنید.
3. نتیجه شامل امتیاز سلامت ۰ تا ۱۰۰، تفکیک سه‌لایه (مودم / شبکه داخلی / بین‌الملل و DPI)، نمودار ۶ لایه سلامت، ماتریس ۲۴ پروب DPI با فیلتر `ALL`/`PASS`/`RST`/`DROP` و استخر `Reality SNI` نمایش داده می‌شود.
4. می‌توانید فایل HTML/PDF آماده ثبت شکایت در سامانه `195.cra.ir` را دانلود کنید یا با **اعمال روی سرور** مستقیم به بخش سرور بروید.

### ۲. اعمال خودکار تنظیمات روی سرور و پنل‌ها (`Backup` + `Diff` + `Rollback`)
1. در بالای صفحه، پلن پیشنهادی **TunePlan** (شامل `Reality SNI`، `Fragment Length/Interval`، `Primary Bare-IP DoH`، `Mux`، اولویت پایین UDP/QUIC و `BBR`) را بررسی یا ویرایش کنید. همچنین پریست‌های آماده `mci-loss-2026`، `irancell-antifrag-2026` و `tci-http302-2026` موجود است.
2. یکی از پنل‌ها را انتخاب کنید:
   - **`3x-ui / x-ui (سنایی)`:** آدرس پنل + نام کاربری/رمز (و کد `2FA` اختیاری) یا Session Cookie.
   - **`Marzban (مرزبان)` / `PasarGuard (پاسارگاد)`:** آدرس پنل + نام کاربری/رمز یا توکن.
   - **`Marzneshin (مرزنشین)`:** مانند مرزبان، به‌همراه نام اختیاری `Backend`.
   - **`Hiddify Panel (هیدیفای)`:** آدرس پنل + `Hiddify-API-Key` (نمایش تغییرات و تولید دستورات `hiddifypanel set-setting` و `hiddify apply`).
   - **`Xray JSON` / `Sing-box JSON`:** ویرایش آفلاین فایل خام بدون اتصال به سرور.
3. همیشه ابتدا **پیش‌نمایش تغییرات** را بزنید، خط‌های `+` و `-` را بررسی کنید و سپس **بکاپ و اعمال** را بزنید. بکاپ روی همین دستگاه ذخیره می‌شود و با دکمه **برگرداندن** هر زمان قابل بازگردانی است.

### ۳. اسکریپت خودکار VPS و اجرای SSH
در صفحه **سرور**، حالت **سرور با SSH** را انتخاب کنید. می‌توانید اسکریپت `filternet-vps-tune.sh` را دانلود کنید، یا با مشخصات SSH ابتدا **اجرای آزمایشی** و سپس **اعمال روی سرور** را بزنید. فایل‌های ویرایش‌شده سرور داخل `/var/backups/filternet-*` ذخیره می‌شوند.

### ۴. بهینه‌ساز سابسکریپشن و کانفیگ کلاینت (بدون دسترسی سرور)
لینک‌های `vless://`، `vmess://`، `trojan://`، `hy2://`، `tuic://`، `ss://`، متن Base64، آدرس سابسکریپشن، فایل WireGuard `.conf` یا JSON خام را در صفحه **کانفیگ‌ها** وارد کنید و **بهینه کن** را بزنید؛ خروجی به شکل لینک، Base64، sing-box و Xray آماده کپی است. با **تست اتصال این کانفیگ‌ها** می‌بینید کدام سرورها جواب می‌دهند.

---

## جدول کامل دستورات خط فرمان (`v3.2.0`)

```bash
filternet-desktop -addr 127.0.0.1:18780 -lang fa -load-report report.json
filternet-go gui -lang fa
filternet-go scan -region ir -i eth0 -redact -lang fa -json report.json -o report.html
filternet-go sites instagram.com github.com -lang fa
filternet-go links sub.txt -ok -o working.txt
filternet-go history list
filternet-go monitor -every 30 -lang fa
filternet-go diff old.json new.json -lang fa
filternet-go tune -preset gfw-tcp-quota-2027
filternet-go tune -gen-icmp-tunnel ./icmp-wg -relay-ip 203.0.113.10 -exit-ip 198.51.100.20
filternet-go tune -from-report report.json -panel 3x-ui -url https://panel.example.com:2053 -user admin -apply
filternet-go tune -from-report report.json -panel marzban -url https://panel.example.com -user admin -apply
filternet-go tune -from-report report.json -panel marzneshin -url https://panel.example.com -user admin -backend xray -apply
filternet-go tune -from-report report.json -panel hiddify -url https://panel.example.com/secret -ask-token
filternet-go tune -from-report report.json -rollback ~/.config/filternet/backups/BACKUP.json -user admin
filternet-go tune -from-report report.json -gen-vps-script filternet-vps-tune.sh
filternet-go tune -from-report report.json -ssh root@203.0.113.10 -ssh-key ~/.ssh/id_ed25519 -apply
filternet-go tune -from-report report.json -rewrite-sub links.txt -out tuned.txt
```

**دستورات پایتون و استقرار تک‌دستوری VPS:**
```bash
filternet
filternet gui --lang fa
filternet probe -i eth0 --redact
sudo filternet hosts-pin apply
filternet wg-prepare raw.conf -o clean.conf
filternet dns-config --target android
filternet gen --ip 203.0.113.10 --protocols all --count 3 --qr -o ./out
sudo filternet server add-user --users sara,reza
sudo filternet server list
curl -fsSL https://raw.githubusercontent.com/v7lthronyx1/filternet/main/scripts/vps-setup.sh | sudo bash -s -- --count 5 --qr
```

---

## قابلیت‌های کلیدی هسته و یافته‌های واقعی آذر ۱۴۰۵

- **موتور خالص Go بدون وابستگی (`pkg/filternet`)** آماده اجرا داخل `hiddify-core` / `sing-box` / اندروید / iOS با `filternet.RunToHTML(ctx, opts)`.
- **۲۴ پروب زنده DPI** (شامل `sni_end_shift`، `hdr_mid_sni`، `split_5b`، `rec_hdr_split`، `rec_split_10`، `sni_upper_mixed`، `pad_before_sni`، `clean_sni_reality`) برای کشف «تله ضدفرگمنت» و `TCP_SPLIT_2B_BLOCKED_REC_REQUIRED`.
- **گزارش HTML کاملاً آفلاین و واکنش‌گرا (`390px`)** با تم تاریک/روشن، فونت تعبیه‌شده، استخر `Reality SNI` و امضای `SHA-256`.

![مقایسه واقعی گزارش HTML روی همراه اول بدون وی‌پی‌ان در برابر سرور تمیز](docs/images/06_filtering_vs_clean_comparison.png)

![خروجی واقعی تست E2E از پشت وی‌پی‌ان روی همراه اول و عبور موفق Reality + Fragment](docs/images/07_live_e2e_terminal_verification.png)

| نشانه مشکل | یافته دقیق در بررسی آذر ۱۴۰۵ (Audit V4-LAN) | راه‌حل آماده در FilterNet |
| :--- | :--- | :--- |
| کندی و قطعی به خاطر آنتن است یا فیلترینگ؟ | مودم/لان `0.0%` افت (`0.59 ms`)، شبکه داخلی `15/15` سالم (`32.61 Mbps`) و مسیر تمیز خارجی (`18.19 Mbps`) هم‌زمان با افت `16.7%–23.3%` روی VPN | علت‌یابی سه‌لایه در داشبورد و `filternet probe` |
| سایت‌ها و VPN به سرور نمی‌رسند | DNS جعلی در کپچر از `102` به **`176` (`+72.5%`)** جهش کرد و رکورد `HTTPS` از `22` به `8` سقوط کرد؛ `DoT 0/7`، `DoH دامنه 0/5`، `DoQ 0/2` و `HTTP/3 0/6` | `filternet dns-config --target apple\|android\|chrome\|crossplatform\|systemd` |
| دانلود `apt` و `pip` وسط کار قفل می‌شود | نود `151.101.18.132` روی **`5.5 KB`** (با **`75`** ارسال مجدد) و دو نود **`151.101.130.132`** و **`151.101.66.132`** روی **`~41 KB`** قفل می‌کنند؛ فقط **`146.75.118.132`** سالم است (`1.71 Mbps`) | `sudo filternet hosts-pin apply` یا گزینه Fastly Pin در اسکریپت VPS |
| قطع ارتباط ناگهانی وسط لود سایت | **`143`** بسته جعلی `TCP RST` با `TTL=60` (`86.7%`) در `51.03 ms`؛ `ECH GREASE = 0/18` ولی `rec_split_2/5 = 11/18` | تیون خودکار فرگمنت (`tlshello,10-30,1-5` / `10-20,10-20`) + `Reality Vision / XHTTP` |
| بعضی سرورهای ابری اصلاً پینگ یا سرعت نمی‌دهند | قطع **`35.6%` (`21/59`)**: `Linode 5/6`، `DigitalOcean 6/7`، `OVH 4/5` با حلقه روتر `10.71.111.x` تا `7,628 ms` و افت `75%` | `filternet server audit` و سوئیچ خودکار به پروفایل `iran-cdn-rescue` |

![منوی تعاملی فیلترنت در محیط واقعی کالی لینوکس](docs/images/01_filternet_overview.png)

![خروجی ساخت کانفیگ چندپروتکلی با QR کد قابل اسکن گوشی](docs/images/04_cross_platform_quickstart.png)

---

## مستندات تکمیلی و لایسنس

- **[راهنمای کامل محیط دسکتاپ، پنل‌ها و SSH (`DESKTOP_STUDIO_GUIDE.md`)](docs/DESKTOP_STUDIO_GUIDE.md)**
- [راهنمای اتصال به Hiddify / Go Core (`pkg/filternet`)](docs/HIDDIFY_INTEGRATION.md)
- [راهنمای ساده قدم‌به‌قدم فارسی](docs/BEGINNERS_GUIDE_FA.md) · [Plain-Language Guide (EN)](docs/BEGINNERS_GUIDE_EN.md)
- [راهنمای جامع سیستم‌عامل‌ها (Windows, macOS, Linux, Android/Termux)](docs/CROSS_PLATFORM_GUIDE.md)
- [گزارش فنی همراه اول (`AS197207`) تا آذر ۱۴۰۵](docs/MCI_FORENSIC_FINDINGS.md) · [یافته‌های V6 همراه اول](docs/MCI_V6_FORENSIC_FINDINGS.md) · [یافته‌های ADSL مخابرات](docs/TCI_ADSL_FORENSIC_FINDINGS.md)
- اگر برای ثبت شکایت رسمی در سامانه **۱۹۵** یا تحلیل `PCAPNG` و PDF مستندسازی نیاز دارید، از پروژه مکمل **[shitnet](https://github.com/v7lthronyx1/shitnet)** استفاده کنید.

هیچ کلید خصوصی، IP مشترک یا فایل کپچر خامی در این مخزن قرار ندارد ([SECURITY.md](SECURITY.md) · [CONTRIBUTING.md](CONTRIBUTING.md)).

MIT License — Copyright (c) 2026 **Aiden Azad (V7lthronyx)**
