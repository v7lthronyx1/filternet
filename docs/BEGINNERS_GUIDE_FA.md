# راهنمای ساده و کامل فارسی (بدون نیاز به دانش فنی)

> English version of this guide: [Plain-Language Guide (English)](BEGINNERS_GUIDE_EN.md)

اگر گوشی یا کامپیوترتان آنتن و اینترنت کامل دارد، سایت‌های ایرانی سریع باز می‌شوند، اما VPN وصل نمی‌شود، دانلودهایتان وسط کار قفل می‌کند یا همه‌چیز بی‌دلیل قطع می‌شود — این راهنما دقیقاً برای شما است.

نسخه **۳.۰.۰ فیلترنت** به‌طور کامل ساده و خودکار شده تا روی **ویندوز، مک و لینوکس** با **محیط گرافیکی شیشه‌ای دسکتاپ (`FilterNet Studio`)** و روی اندروید (`Termux`) فقط با یک دستور نصب شود، با **منوی فارسی** کار کند، پنل‌های سرور (`3x-ui`، مرزبان، مرزنشین، پاسارگاد، هیدیفای) و لینک‌های سابسکریپشن را خودکار تنظیم کند و روی سرور شخصی VPS کل کانفیگ‌های ضدفیلتر و QR کد موبایل را تحویل بدهد.

---

## ساده‌ترین راه: محیط گرافیکی دسکتاپ (بدون ترمینال!)

اگر نمی‌خواهید با دستورات متنی کار کنید، کافی است فایل آماده **FilterNet Desktop Studio** مخصوص سیستم‌عامل‌تان را از [صفحه Releases](https://github.com/v7lthronyx1/filternet/releases/latest) دانلود و اجرا کنید (`filternet-desktop-windows-amd64.exe` در ویندوز، `linux-amd64` در لینوکس و `macos-arm64` در مک).

![محیط گرافیکی FilterNet Desktop Studio — تم تاریک فارسی](images/08_studio_scanner_dark_fa.png)

۱. روی **شروع اسکن زنده** بزنید تا مشکل خطتان (آنتن/مودم یا فیلترینگ هسته) مشخص شود.
۲. اگر پنل سرور (`3x-ui`، مرزبان، مرزنشین، پاسارگاد یا هیدیفای) دارید، دکمه **ارسال به تنظیم پنل ←** را بزنید، اول **تست اتصال و پیش‌نمایش Diff** را ببینید و بعد **بکاپ و اعمال خودکار** را اجرا کنید (امکان **Rollback** یک‌کلیکی همیشه هست).
۳. اگر فقط لینک VPN یا سابسکریپشن دارید و سرور مال شما نیست، به تب **بهینه‌ساز لینک** بروید، لینک را بچسبانید و خروجی آماده `Hiddify / Sing-box` یا `Xray` را کپی کنید.

![بهینه‌ساز لینک و سابسکریپشن در FilterNet Studio](images/12_studio_sub_optimizer_fa.png)

راهنمای کامل محیط دسکتاپ و همه پنل‌ها: **[DESKTOP_STUDIO_GUIDE.md](DESKTOP_STUDIO_GUIDE.md)**.

---

## اول: مشکل از آنتن گوشی/مودم است یا از فیلترینگ؟

![خروجی واقعی بررسی فیلترینگ در محیط کالی لینوکس](images/02_how_filtering_breaks_things.png)

فیلترنت در اولین بخش خروجی خود سه لایه را هم‌زمان می‌سنجد تا مشخص شود مقصر واقعی کیست:
- **لایه ۱ (مودم و شبکه داخلی):** اگر افت بسته `0.0%` باشد، آنتن و کابل شما کاملاً سالم است.
- **لایه ۲ (سایت‌های داخل ایران):** تست `aparat.com` و `arvancloud.ir` نشان می‌دهد اینترنت پایه اپراتور سرعت و پایداری کامل دارد.
- **لایه ۳ (فیلترینگ هسته):** دستکاری DNS (پورت `53` و `5353`)، بستن کامل `QUIC / DoQ UDP` (`853` و `443`)، قطع ارتباط جعلی در `51 ms`، قفل دانلودهای Fastly (`5.5 KB` و `~41 KB`) و بلک‌هول شدن دیتاسنترهایی مثل `Linode`، `DigitalOcean` و `OVH`.

---

## قدم اول: نصب با یک دستور (روی هر سیستم‌عامل)

- **ویندوز ۱۰ و ۱۱ (در PowerShell):**
  ```powershell
  irm https://raw.githubusercontent.com/v7lthronyx1/filternet/main/install.ps1 | iex
  filternet menu --lang fa
  ```
- **مک، لینوکس و اندروید (برنامه Termux):**
  ```bash
  curl -fsSL https://raw.githubusercontent.com/v7lthronyx1/filternet/main/install.sh | bash
  filternet menu --lang fa
  ```

![منوی تعاملی فیلترنت ۲ در محیط واقعی کالی لینوکس](images/01_filternet_overview.png)

---

## قدم دوم: بررسی اینترنت بدون هیچ تغییری روی سیستم

در منوی تعاملی عدد **`1`** را بزنید یا مستقیم این دستورها را اجرا کنید:

```bash
filternet doctor
filternet probe --redact
```

سوییچ `--redact` به‌صورت خودکار آی‌پی مودم و خط اینترنت شما را به `x.x` تغییر می‌دهد تا هنگام عکس گرفتن یا اشتراک‌گذاری هیچ اطلاعات حساسی لو نرود. در انتهای خروجی، بخش **`[What This Means]`** دقیقاً می‌گوید چه چیزی مسدود شده و چه کاری انجام دهید.

---

## قدم سوم: انتخاب راه‌حل فوری یا ساخت سرور شخصی

### ۱. حل قفل شدن دانلود و آپدیت `apt` و `pip` (مشکل ۵.۵ و ۴۱ کیلوبایت Fastly)
در موج جدید آذر ۱۴۰۵، علاوه‌بر سرور `151.101.18.132` (قفل سر ۵.۵ کیلوبایت)، دو سرور **`151.101.130.132`** و **`151.101.66.132`** هم روی دانلود فایل کامل حوالی **`41 KB`** قفل می‌کنند. دستور زیر فایل کامل را تست و تنها آی‌پی سالم را ثبت می‌کند:
```bash
filternet hosts-pin status
sudo filternet hosts-pin apply
```
بازگشت به حالت اول:
```bash
sudo filternet hosts-pin revert
```

### ۲. استفاده از DNS رمزگذاری‌شده مقاوم (DoH با آی‌پی خالص `1.1.1.1`)
چون Private DNS اندروید (`853`) و دامنه‌های `cloudflare-dns.com` مسدود می‌شوند:
- **آیفون و مک (ساخت فایل پروفایل آماده نصب `.mobileconfig`):**
  ```bash
  filternet dns-config --target apple -o bare-ip-doh.mobileconfig
  ```
- **اندروید (تنظیم در RethinkDNS / Intra):**
  ```bash
  filternet dns-config --target android
  ```
- **مرورگر Chrome / Edge یا `dnscrypt-proxy` ویندوز/لینوکس:**
  ```bash
  filternet dns-config --target chrome
  filternet dns-config --target crossplatform -o dnscrypt-proxy.toml
  ```

### ۳. بهینه‌سازی کانفیگ‌های WireGuard برای اینترنت ایران (`MTU = 1280`)
```bash
filternet wg-prepare my-vpn.conf -o fixed-vpn.conf
```

### ۴. راه‌اندازی یک‌دستوری سرور شخصی VPS و دریافت QR کد موبایل

اگر یک سرور مجازی لینوکس (`Ubuntu` / `Debian` / `Alpine` / `RHEL`) خریده‌اید، با دسترسی `root` کافی است همین یک خط را روی سرور بزنید (مثلاً برای ۵ کاربر):

```bash
curl -fsSL https://raw.githubusercontent.com/v7lthronyx1/filternet/main/scripts/vps-setup.sh | sudo bash -s -- --count 5 --qr
```

![پیش‌نمایش ممیزی و نصب تطبیقی سرور VPS در کالی لینوکس](images/03_tools_and_fixes_preview.png)

![خروجی ساخت کانفیگ چندپروتکلی با QR کد قابل اسکن گوشی](images/04_cross_platform_quickstart.png)

این دستور خودکار چه‌کار می‌کند؟
1. ریسک دیتاسنتر شما در ایران را می‌سنجد (اگر دیتاسنتر پرخطر مثل DigitalOcean/Linode/OVH باشد، با `--domain` حالت `iran-cdn-rescue` را پیشنهاد می‌دهد؛ در حالت عادی پروفایل `iran-strict-2026` یا `iran-mobile-mci` را انتخاب می‌کند).
2. بهترین دامنه‌های تمیز TLS `1.3` + `h2` را اسکن و انتخاب می‌کند.
3. الگوریتم سرعت `BBR`، فایروال و سرویس‌های **Xray (`Reality Vision` + `XHTTP`)، `Trojan`، `SS-2022`، `Hysteria2`، `TUIC` و `WireGuard`** را نصب و اجرا می‌کند.
4. برای تک‌تک کاربران لینک اشتراک، فایل آماده **Xray Fragment + `1.1.1.1` DoH + روت مستقیم `.ir`**، **Sing-box**، **Clash Meta**، **WireGuard** و **QR کد قابل اسکن مستقیم با گوشی** می‌سازد.

اگر فقط می‌خواهید بدون تغییر سرور، آفلاین برای سرور فعلی‌تان کانفیگ و QR کد بسازید، از گزینه **`2`** منو یا دستور زیر استفاده کنید:
```bash
filternet gen --ip 203.0.113.10 --protocols vless-reality-vision,hysteria2,wireguard --count 3 --qr -o ./my-configs
```
