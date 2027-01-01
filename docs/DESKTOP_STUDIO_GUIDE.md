<p align="center">
  <img src="images/filternet_logo.svg" alt="FilterNet Logo" width="96" height="96">
</p>

<h1 align="center">FilterNet Desktop Studio v3.2.0 — Complete Guide (EN / FA)</h1>

> **[English Manual](#english-manual)** · **[راهنمای کامل فارسی](#persian-manual)** · **[Main README](../README.md)** · **[Hiddify / Go Core API](HIDDIFY_INTEGRATION.md)**

---

<a id="english-manual"></a>

## English Manual

**FilterNet Desktop Studio** is a single-binary, zero-dependency Pure-Go desktop application (`CGO_ENABLED=0`, zero CDN) with `Dark` / `Light` themes and live `فارسی` / `English` RTL/LTR switching) for **Windows**, **Linux**, and **macOS**.

### 1. Security & Architecture

- **Loopback-Only Server:** Binds strictly to `127.0.0.1` (random free port by default, or fixed via `-addr 127.0.0.1:18780`). It is never exposed to the LAN or internet.
- **Per-Session Auth Token (`X-FilterNet-Token`):** Every API request (`/api/*`) and SSE stream requires a cryptographically random per-process token generated at startup.
- **Host & Origin Guard:** Rejects unexpected `Host` headers and cross-origin browser requests (`403 Forbidden`) to prevent DNS-rebinding attacks.
- **100% Offline Typography & Brand Assets:** Embeds `Vazirmatn` (variable `100–900`) and `JetBrains Mono` (`400`/`700`) WOFF2 fonts plus the vector Cyber-Prism SVG logo directly inside the Go binary.
- **Automatic Local Backups & Rollback:** Before applying changes to any panel API, FilterNet writes a timestamped backup JSON file to `.config/filternet/backups/` in your home folder, on every OS.
- **Local Data:** Scans are saved in `.config/filternet/reports/`. Language, theme, scan options and the monitoring interval are saved in `.config/filternet/studio.json`. Passwords, tokens and SSH details are never written to that file.
- **Imported Reports Stay Data:** The page runs only its own script file (Content Security Policy), so text inside a report someone sends you cannot run as code.
- **Browser App-Mode Window:** Launches a chromeless native-feel window via Edge, Chrome, Brave, Vivaldi, or Chromium (`--app=...`), or falls back to the OS default browser. Use **`Create Desktop Shortcut`** in the sidebar to create an OS launcher (including the Cyber-Prism SVG icon on Linux at `~/.local/share/icons/hicolor/scalable/apps/filternet-desktop.svg`).

---

### 2. Download, Install & Launch

#### Windows 10 / 11
1. Download `filternet-desktop-windows-amd64.exe` (or `arm64.exe` for ARM PCs) from **[GitHub Releases](https://github.com/v7lthronyx1/filternet/releases/latest)**.
2. Double-click the `.exe` (no installation needed). If SmartScreen warns about an unsigned open-source binary, choose **More info → Run anyway**.
3. Optional flags from PowerShell:
   ```powershell
   .\filternet-desktop-windows-amd64.exe -lang en
   ```

#### Linux (`amd64` / `arm64`)
```bash
curl -fsSL https://github.com/v7lthronyx1/filternet/releases/latest/download/filternet-desktop-linux-amd64 -o filternet-desktop
chmod +x filternet-desktop
./filternet-desktop -lang en
```
*(Or click **Create Desktop Shortcut** inside the app to register it in your application menu with the FilterNet Cyber-Prism icon.)*

#### macOS (`Apple Silicon arm64` / `Intel amd64`)
```bash
curl -fsSL https://github.com/v7lthronyx1/filternet/releases/latest/download/filternet-desktop-macos-arm64 -o filternet-desktop
chmod +x filternet-desktop
xattr -dr com.apple.quarantine filternet-desktop
./filternet-desktop -lang en
```
*(Replace `arm64` with `amd64` on Intel Macs.)*

#### Verify Download Integrity (`SHA256SUMS.txt`)
```bash
sha256sum -c SHA256SUMS.txt --ignore-missing
```

#### Build From Source (Go 1.22+)
```bash
git clone https://github.com/v7lthronyx1/filternet.git
cd filternet
bash scripts/build-desktop.sh dist
```

---

### 3. Status

![Status page with the 24-strand cable, dark theme, Persian](images/08_studio_scanner_dark_fa.png)

![Status page with the 24-strand cable, light theme, English](images/09_studio_scanner_light_en.png)

**Start a scan**

1. Press **Start scan**. The cable shows the path being measured, and the 24 DPI results appear as soon as they are ready.
2. Press **Stop** at any time. A stopped scan is not saved.

**Scan options**

- **Country:** `ir`, `global`, `cn`, `ru`, `tr`, `af`, `id` or `br`. Endpoints come from GitHub with a 24-hour local cache.
- **Network interface:** with a VPN on, pick your physical interface so that the ISP line itself is measured.
- **ISP name:** history and charts are grouped by this name.
- **Quick scan** skips slow cloud endpoints. **Skip speed test** downloads no test files. **Hide IP addresses in the report** is on by default.

**Read the cable**

Each of the 24 strands is one way of connecting. It runs from your device through the modem and the domestic network to the filter.

| Mark at the filter | Meaning |
| :--- | :--- |
| The strand continues in violet | The method passes |
| Red tick | The connection was reset (`RST`) or answered with a forged page |
| Amber ring | No answer came back |

Point at a strand to see its method, target and time. The same methods are listed below the cable in four groups, with a filter for passed, reset and unanswered ones. Under the modem, the domestic network and the global internet you see speed, packet loss and latency.

**Use the result**

- **Settings that work right now** lists the protocol, Reality SNI, TLS fragment and secure DNS, each with a copy button.
- **Tune my configs with this** and **Apply to my server** carry these settings to the next pages.
- **Open report** and **Download report** give the standalone bilingual HTML report, which prints to PDF for a complaint at `195.cra.ir`.

---

### 4. Site check

![Site check with the four steps of each domain](images/14_studio_site_check_fa.png)

Enter up to 20 domains. Each one is followed through DNS, connect, TLS and the site's response, from your own line.

| Result | What it means |
| :--- | :--- |
| Open | Every step worked |
| Filtered | The connection is cut when the site name is seen, or a forged page is returned |
| Secure connection fails | The server answers but TLS fails with every method; the whole address is probably restricted |
| Server unreachable | No connection to the address. It is blocked or the server is down, so compare from another network |
| Connects, then no answer | TLS works but no data follows. Some filters stall the data after connecting |
| Only DNS is forged | The site works; a secure DNS fixes it |
| The site refuses you | The site answered `403` or `451`, usually a country restriction or a bot check |

---

### 5. Configs

![Config tuning and connection test](images/12_studio_sub_optimizer_fa.png)

Paste share links (`vless://`, `vmess://`, `trojan://`, `hy2://`, `tuic://`, `ss://`), Base64 text, a subscription URL, a WireGuard `.conf`, or Xray / sing-box JSON.

- **Tune** applies the current settings: replaces blocked Reality SNIs, adds the TLS fragment, sets `fp=chrome` and `alpn=h2,http/1.1`, moves blocked UDP/QUIC links to the end, and sets WireGuard `MTU 1280` / `Keepalive 25`. The output is available as links, Base64, sing-box JSON and Xray JSON.
- **Only test** measures latency, packet loss and TLS to each server without changing anything. At most 60 links are tested per run.
- **Copy working configs** copies the ones that responded. **QR** draws a code on this device for scanning with a phone.

The test does not log in to the server, so an expired account can still look reachable. WireGuard and obfuscated Hysteria2 servers do not answer strangers and are shown as "Can't be tested".

---

### 6. Server

![Preview of the changes to a config](images/10_studio_panel_tuner_fa.png)

At the top, review or edit the **Suggested settings** (`TunePlan`). **Source** switches between your latest scan and the built-in operator presets:
- **Reality SNI** (selected automatically from your healthiest TLS 1.3 + H2 SNI probe)
- **TLS Fragment** (`packets`, `length`, `interval` — avoids blocked `split_2b` when `TCP_SPLIT_2B_BLOCKED_REC_REQUIRED` is detected)
- **Primary Bare-IP DoH** (e.g., `https://9.9.9.9/dns-query` or `https://1.1.1.1/dns-query`)
- **Loss-Resilient Mux (`h2mux`)**, **Demote UDP/QUIC**, **Prefer Port 443**, and **Linux BBR + TFO**

#### Panel

Select your panel type and enter its address and login:

| Panel | Required Fields | What FilterNet Patches Automatically |
| :--- | :--- | :--- |
| **`3x-ui / x-ui`** | Base URL, Username + Password (optional `2FA`) or Session Cookie | Reality `dest` / `serverNames`, `sockopt.tcpFastOpen`, optional rebind to port `443`, `xrayTemplateConfig` (`freedom` fragment outbound + bare-IP DoH/TCP-53 DNS), service restart |
| **`Marzban`** | Base URL, Username + Password or Bearer Token | OAuth2 `/api/admin/token`, patches core Xray JSON (`fragment` outbound, DNS, Reality SNI/TFO), backup, update & restart |
| **`Marzneshin`** | Base URL, Username + Password or Bearer Token, optional **Backend Name** | OAuth2 `/api/admins/token`, patches selected backend via `/api/backends`, backup, update & restart |
| **`PasarGuard`** | Base URL, Username + Password or Bearer Token | Patches core JSON configuration with diff, local backup, update & restart |
| **`Hiddify Panel`** | Base URL + `Hiddify-API-Key` | Inspects `server_status`, users & `all-configs`, shows link diff, and generates exact `hiddifypanel set-setting` + `hiddify apply` commands |
| **`Xray JSON` / `Sing-box JSON`** | Paste raw JSON directly | Patches completely locally without any network calls and outputs tuned JSON + unified diff |

**Safe order of work:**
1. Press **Preview changes** and read the diff. It shows only the lines that change, and nothing is written to the server.
2. Press **Back up and apply**. The button works only for exactly what you previewed; editing any field disables it again. A backup is saved on your computer first, then the panel core restarts.
3. To undo, press **Restore** next to a backup at the bottom of the page.

#### Server over SSH

![Server over SSH and the generated script](images/11_studio_vps_ssh_fa.png)

1. Choose what to change: BBR and TCP Fast Open, installed panels, panel restart, and pinning a healthy Fastly node.
2. Either press **Create script** or **Download script** and run it yourself with `sudo bash filternet-vps-tune.sh`, or enter the server address and press **Dry run**, then **Apply to server**.
3. The script saves modified files under `/var/backups/filternet-*` and is safe to run again.

---

### 7. History

![History charts and the comparison of two scans](images/13_studio_report_diff_fa.png)

- **Charts** show the health score and the domestic and international download speed over time, for one ISP or for all of them.
- **Compare:** tick two scans. The older one is always "Before". You see the change of every layer, new and cleared signs of filtering, and methods that started or stopped working.
- **Add report files** imports any number of FilterNet JSON reports.
- **Automatic monitoring** repeats a quick scan without the speed test every 15, 30, 60 or 180 minutes while the app is open. It reports a new verdict, a new or cleared sign of filtering, or a score change of 15 points or more. If you allow notifications, the system shows them too.

---

### 8. Full CLI Automation Reference

```bash
filternet-desktop -addr 127.0.0.1:18780 -lang fa -load-report report.json
filternet-go gui -lang en
filternet-go -region ir -i eth0 -redact -lang fa -json report.json -o report.html
filternet-go diff old.json new.json
filternet-go diff old.json new.json -json -lang fa
filternet-go tune -from-report report.json -panel 3x-ui -url https://panel.example.com:2053 -user admin -pass secret
filternet-go tune -from-report report.json -panel 3x-ui -url https://panel.example.com:2053 -user admin -pass secret -apply
filternet-go tune -from-report report.json -panel marzban -url https://panel.example.com -user admin -pass secret -apply
filternet-go tune -from-report report.json -panel marzneshin -url https://panel.example.com -user admin -pass secret -backend xray -apply
filternet-go tune -from-report report.json -panel hiddify -url https://panel.example.com/secret -token API_KEY
filternet-go tune -from-report report.json -rollback ~/.config/filternet/backups/BACKUP.json -user admin -pass secret
filternet-go tune -from-report report.json -gen-vps-script filternet-vps-tune.sh
filternet-go tune -from-report report.json -ssh root@203.0.113.10 -ssh-key ~/.ssh/id_ed25519 -apply
filternet-go tune -from-report report.json -rewrite-sub links.txt -out tuned.txt
filternet-go tune -preset mci-loss-2026 -rewrite-sub raw.conf -out clean.conf
```

Built-in presets for `-preset`: `mci-loss-2026`, `irancell-antifrag-2026`, `tci-http302-2026`.

---

<a id="persian-manual"></a>

## راهنمای کامل فارسی

**FilterNet Desktop Studio** یک برنامه گرافیکی تک‌فایلی خالص Go (`CGO_ENABLED=0` بدون هیچ وابستگی خارجی و بدون CDN) با پوسته تاریک و روشن و تغییر زنده فارسی/انگلیسی برای **ویندوز، لینوکس و مک** است.

### ۱. امنیت و معماری

- **فقط روی `127.0.0.1`:** سرور محلی برنامه فقط روی لوپ‌بک کامپیوتر شما اجرا می‌شود و به شبکه یا اینترنت باز نمی‌شود.
- **توکن اختصاصی هر اجرا (`X-FilterNet-Token`):** تمام درخواست‌های API و استریم زنده با توکن تصادفی ایمن محافظت می‌شوند و هدرهای `Host` نامعتبر رد می‌شوند.
- **فونت‌ها و لوگو کاملاً آفلاین:** فونت‌های `Vazirmatn` و `JetBrains Mono` به‌صورت WOFF2 و لوگوی برداری **Cyber-Prism** مستقیم داخل باینری تعبیه شده‌اند.
- **محل ذخیره:** در همه سیستم‌عامل‌ها داخل پوشه خانگی، بکاپ‌ها در `.config/filternet/backups/`، اسکن‌ها در `.config/filternet/reports/` و زبان، پوسته و تنظیمات اسکن در `.config/filternet/studio.json`. رمز، توکن و اطلاعات SSH در این فایل نوشته نمی‌شود.
- **گزارش واردشده فقط داده است:** صفحه فقط اسکریپت خودش را اجرا می‌کند، پس متن داخل گزارشی که کسی برایت فرستاده نمی‌تواند به‌عنوان کد اجرا شود.

### ۲. دانلود و اجرای سریع

- **ویندوز ۱۰ و ۱۱:** فایل `filternet-desktop-windows-amd64.exe` (یا `arm64.exe`) را از [GitHub Releases](https://github.com/v7lthronyx1/filternet/releases/latest) دانلود و دو بار کلیک کنید. در صورت نمایش هشدار SmartScreen، گزینه **More info → Run anyway** را بزنید.
- **لینوکس (`amd64` / `arm64`):**
  ```bash
  curl -fsSL https://github.com/v7lthronyx1/filternet/releases/latest/download/filternet-desktop-linux-amd64 -o filternet-desktop
  chmod +x filternet-desktop
  ./filternet-desktop -lang fa
  ```
- **مک (`arm64` اپل‌سیلیکون / `amd64` اینتل):**
  ```bash
  curl -fsSL https://github.com/v7lthronyx1/filternet/releases/latest/download/filternet-desktop-macos-arm64 -o filternet-desktop
  chmod +x filternet-desktop
  xattr -dr com.apple.quarantine filternet-desktop
  ./filternet-desktop -lang fa
  ```
- با زدن دکمه **ساخت میانبر دسکتاپ** در سایدبار، برنامه همراه با لوگوی اختصاصی به منوی سیستم‌عامل شما اضافه می‌شود.

### ۳. بخش‌های برنامه

**وضعیت.** روی **شروع اسکن** بزن. نتیجه به شکل کابلی ۲۴ رشته‌ای از دستگاه تو تا اینترنت جهانی دیده می‌شود و هر رشته یک روش اتصال است. رشته بنفش یعنی روش رد شد، خط قرمز یعنی اتصال قطع شد (RST) و حلقه زرد یعنی جوابی نیامد. زیر کابل، تنظیمی که الان جواب می‌دهد با دکمه کپی آمده است. اگر VPN روشن است، در **تنظیمات اسکن** کارت شبکه اصلی را انتخاب کن تا خود اینترنت اپراتور سنجیده شود. اسکنی که متوقف شود ذخیره نمی‌شود. با **دانلود گزارش** فایل HTML قابل چاپ برای شکایت در `195.cra.ir` را بگیر.

**بررسی سایت.** تا ۲۰ دامنه وارد کن. هر دامنه از DNS، اتصال، رمزنگاری و پاسخ سایت رد می‌شود تا معلوم شود فیلتر است، خود سایت راه نمی‌دهد، فقط DNS دستکاری شده، یا داده بعد از اتصال نگه داشته می‌شود. نتیجه «به سرور سایت نمی‌رسد» هم می‌تواند از مسدود بودن آی‌پی باشد و هم از خاموش بودن سرور.

**کانفیگ‌ها.** لینک‌ها، متن Base64، آدرس سابسکریپشن، فایل WireGuard یا JSON را وارد کن. **بهینه کن** آن‌ها را با تنظیم فعلی اصلاح می‌کند و **فقط تست اتصال** بدون تغییر، تأخیر و افت بسته و TLS تا سرور را می‌سنجد (حداکثر ۶۰ لینک). بعد می‌توانی کانفیگ‌های سالم را کپی کنی یا QR بگیری. این تست وارد حساب نمی‌شود، پس کانفیگ منقضی هم ممکن است سالم دیده شود.

**سرور.** تنظیمات پیشنهادی را بررسی کن، نوع پنل را انتخاب کن و اول **پیش‌نمایش تغییرات** را بزن. فقط خط‌هایی که عوض می‌شوند نشان داده می‌شود. دکمه **بکاپ و اعمال** فقط برای همان چیزی فعال است که پیش‌نمایشش را دیده‌ای. برای برگشت، در پایین صفحه کنار هر بکاپ **برگرداندن** را بزن. در حالت **سرور با SSH** اول **اجرای آزمایشی** و بعد **اعمال روی سرور** را بزن، یا اسکریپت را دانلود و خودت اجرا کن.

**تاریخچه.** روند امتیاز و سرعت هر اپراتور را ببین، دو اسکن را تیک بزن و مقایسه کن، یا گزارش‌های JSON قدیمی را یکجا اضافه کن. **پایش خودکار** تا وقتی برنامه باز است، هر ۱۵، ۳۰، ۶۰ یا ۱۸۰ دقیقه یک اسکن سریع انجام می‌دهد و تغییر فیلترینگ را خبر می‌دهد.

### ۴. دستورات پرکاربرد CLI

```bash
filternet-desktop -lang fa
filternet-go -region ir -i eth0 -redact -lang fa -json report.json -o report.html
filternet-go diff old.json new.json -lang fa
filternet-go tune -from-report report.json -panel 3x-ui -url https://panel.example.com:2053 -user admin -pass secret
filternet-go tune -from-report report.json -panel 3x-ui -url https://panel.example.com:2053 -user admin -pass secret -apply
filternet-go tune -from-report report.json -gen-vps-script filternet-vps-tune.sh
filternet-go tune -from-report report.json -ssh root@203.0.113.10 -apply
filternet-go tune -from-report report.json -rewrite-sub links.txt -out tuned.txt
```
