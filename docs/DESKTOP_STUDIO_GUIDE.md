<p align="center">
  <img src="images/filternet_logo.svg" alt="FilterNet Logo" width="96" height="96">
</p>

<h1 align="center">FilterNet Desktop Studio v3.0.0 — Complete Guide (EN / FA)</h1>

> **[English Manual](#english-manual)** · **[راهنمای کامل فارسی](#persian-manual)** · **[Main README](../README.md)** · **[Hiddify / Go Core API](HIDDIFY_INTEGRATION.md)**

---

<a id="english-manual"></a>

## English Manual

**FilterNet Desktop Studio** is a single-binary, zero-dependency Pure-Go desktop application (`CGO_ENABLED=0`, zero CDN) with a multi-layer **Glassmorphism** interface (`Dark` / `Light` themes and live `فارسی` / `English` RTL/LTR switching) for **Windows**, **Linux**, and **macOS**.

### 1. Security & Architecture

- **Loopback-Only Server:** Binds strictly to `127.0.0.1` (random free port by default, or fixed via `-addr 127.0.0.1:18780`). It is never exposed to the LAN or internet.
- **Per-Session Auth Token (`X-FilterNet-Token`):** Every API request (`/api/*`) and SSE stream requires a cryptographically random per-process token generated at startup.
- **Host & Origin Guard:** Rejects unexpected `Host` headers and cross-origin browser requests (`403 Forbidden`) to prevent DNS-rebinding attacks.
- **100% Offline Typography & Brand Assets:** Embeds `Vazirmatn` (variable `100–900`) and `JetBrains Mono` (`400`/`700`) WOFF2 fonts plus the vector Cyber-Prism SVG logo directly inside the Go binary.
- **Automatic Local Backups & Rollback:** Before applying changes to any panel API, FilterNet writes a timestamped backup JSON file to your OS config directory:
  - **Linux:** `~/.config/filternet/backups/` (reports in `~/.config/filternet/reports/`)
  - **macOS:** `~/Library/Application Support/filternet/backups/`
  - **Windows:** `%AppData%\filternet\backups\`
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

### 3. Tab 1 — Live Diagnostics & Forensic Dashboard

![FilterNet Studio Dark Glassmorphism Dashboard (Persian RTL)](images/08_studio_scanner_dark_fa.png)

![FilterNet Studio Light Glassmorphism Dashboard (English LTR)](images/09_studio_scanner_light_en.png)

1. **Select Region Profile:** Choose `ir`, `global`, `cn`, `ru`, `tr`, `af`, `id`, or `br`. FilterNet fetches region endpoints dynamically from GitHub with a 24-hour local cache.
2. **Test Raw ISP Behind an Active VPN (Optional):** Open **Interface / Source IP** and select your physical network card (e.g., `eth0`, `wlan0`, USB tether, or LAN IP) so probes bypass your VPN tunnel and measure your true carrier line.
3. **Set Options:**
   - **Quick Scan:** Skips slow cloud endpoints and shortens throughput sampling.
   - **Skip Speedtest:** Runs DNS, DPI, SNI, and Fastly probes without downloading speedtest payloads.
   - **Redact IP:** Enabled by default — masks subscriber and LAN IPs (`192.168.x.x`) before rendering or sharing reports.
   - **Load Operator Preset / Import JSON:** Preload built-in presets (`mci-loss-2026`, `irancell-antifrag-2026`, `tci-http302-2026`) or import any saved FilterNet JSON report.
4. **Click `Start Live Scan`:** Watch real-time SSE progress through DNS, DoH/DoT/DoQ, 24 DPI probes, Reality SNI pool, Fastly 6-POP full-GET checks, cloud blackholes, and domestic vs international speedtests.
5. **Read Your Results:**
   - **Path Health Score (`0–100`) & Severity:** `CLEAN`, `LOW`, `MODERATE`, `HIGH`, or `EXTREME`.
   - **3-Tier Fault Attribution:** Separates **Tier 1 (Modem/Link)**, **Tier 2 (Domestic Core)**, and **Tier 3 (International / DPI)**.
   - **6-Layer Breakdown:** Individual scores for `DNS`, `Encrypted DNS`, `Transport / UDP`, `DPI / TLS`, `CDN / Cloud`, and `Speed / RTT`.
   - **Live 24-Probe DPI Matrix:** Filter with `ALL`, `PASS`, `RST`, or `DROP` pills to see which exact evasion bypasses work right now.
   - **Export & Act:** Open or download the standalone bilingual **HTML / Print-to-PDF** report (formatted for `195.cra.ir` evidence filing), copy a shareable summary, or click **`Send to Panel Tuner →`** to carry the exact derived `TunePlan` into Tab 2.

---

### 4. Tab 2 — Automatic Server & Panel Tuner (`Backup` + `Diff` + `Rollback`)

![FilterNet Studio Panel Tuner — 3x-ui Diff & Local Backup](images/10_studio_panel_tuner_fa.png)

At the top of Tab 2, review or edit the **Auto-Tune Plan (`TunePlan`)** derived from your scan or preset:
- **Reality SNI** (selected automatically from your healthiest TLS 1.3 + H2 SNI probe)
- **TLS Fragment** (`packets`, `length`, `interval` — avoids blocked `split_2b` when `TCP_SPLIT_2B_BLOCKED_REC_REQUIRED` is detected)
- **Primary Bare-IP DoH** (e.g., `https://9.9.9.9/dns-query` or `https://1.1.1.1/dns-query`)
- **Loss-Resilient Mux (`h2mux`)**, **Demote UDP/QUIC**, **Prefer Port 443**, and **Linux BBR + TFO**

#### Mode A — Direct Panel REST API

Select your panel tile and enter credentials:

| Panel Tile | Required Fields | What FilterNet Patches Automatically |
| :--- | :--- | :--- |
| **`3x-ui / x-ui`** | Base URL, Username + Password (optional `2FA`) or Session Cookie | Reality `dest` / `serverNames`, `sockopt.tcpFastOpen`, optional rebind to port `443`, `xrayTemplateConfig` (`freedom` fragment outbound + bare-IP DoH/TCP-53 DNS), service restart |
| **`Marzban`** | Base URL, Username + Password or Bearer Token | OAuth2 `/api/admin/token`, patches core Xray JSON (`fragment` outbound, DNS, Reality SNI/TFO), backup, update & restart |
| **`Marzneshin`** | Base URL, Username + Password or Bearer Token, optional **Backend Name** | OAuth2 `/api/admins/token`, patches selected backend via `/api/backends`, backup, update & restart |
| **`PasarGuard`** | Base URL, Username + Password or Bearer Token | Patches core JSON configuration with diff, local backup, update & restart |
| **`Hiddify Panel`** | Base URL + `Hiddify-API-Key` | Inspects `server_status`, users & `all-configs`, shows link diff, and generates exact `hiddifypanel set-setting` + `hiddify apply` commands |
| **`Xray JSON` / `Sing-box JSON`** | Paste raw JSON directly | Patches completely locally without any network calls and outputs tuned JSON + unified diff |

**Recommended Safe Workflow:**
1. Click **`Test & Preview Diff`** to inspect every added (`+`) and removed (`-`) line without modifying the server.
2. Click **`Backup & Auto-Apply`** — FilterNet saves a local backup JSON first, then applies and restarts the core.
3. Need to undo? Scroll to **Local Backups & Rollback** and click **`Rollback`** next to any saved backup record.

#### Mode B — VPS SSH & Self-Contained `filternet-vps-tune.sh`

![FilterNet Studio VPS SSH & Auto-Script Generator](images/11_studio_vps_ssh_fa.png)

1. Switch to the **`VPS SSH / Auto-Script`** tab inside Tab 2.
2. Choose actions: **BBR + fq + TFO**, **Auto-patch Hiddify / Marzban / 3x-ui / Xray / Sing-box**, **Restart Panels**, and optional **Pin Healthy Fastly POP**.
3. Either:
   - Click **`Generate VPS Script`** → **`Copy`** or **`Download .sh`**, upload to your VPS and run `sudo bash filternet-vps-tune.sh`, **OR**
   - Enter `SSH Host`, `SSH User`, `SSH Port`, and optional `Key Path`, run **`SSH Dry-Run`** first, then click **`Apply via SSH`**.
4. The script automatically backs up modified server files under `/var/backups/filternet-*` and is safe to re-run (idempotent).

---

### 5. Tab 3 — Subscription, Share-Link & Client Config Optimizer

![FilterNet Studio Subscription Optimizer — Hiddify / Sing-box Output](images/12_studio_sub_optimizer_fa.png)

No server access required. Paste any of the following into the input box:
- Individual share links: `vless://`, `vmess://`, `trojan://`, `hy2://`, `tuic://`, `ss://`
- Base64-encoded subscription content
- Live HTTPS subscription URL
- WireGuard `.conf` profile
- Raw Xray or Sing-box client JSON

Click **`Optimize Now`**. FilterNet applies your active `TunePlan` (replaces blocked Reality SNIs, attaches TLS fragment parameters, sets `fp=chrome` and `alpn=h2,http/1.1`, demotes blocked UDP/QUIC links to the bottom, tunes WireGuard `MTU 1280` / `Keepalive 25`), prints an exact change log, and provides 4 copy-ready output tabs:
- **`Links / Config`** (tuned URIs, WireGuard `.conf`, or raw JSON)
- **`Base64 Sub`** (ready to serve or import as a subscription)
- **`Hiddify / Sing-box`** (complete client JSON with bare-IP DoH fallbacks and fragment)
- **`Xray Client`** (complete Xray client JSON with `freedom` fragment outbound)

---

### 6. Tab 4 — Longitudinal Report Comparator (`Diff`)

![FilterNet Studio Report Comparator (Diff)](images/13_studio_report_diff_fa.png)

Paste an **Old Report (JSON)** and a **New Report (JSON)** and click **`Compare Reports`** to view:
- Overall **Score Delta**, **Domestic Delta**, **International Delta**, and **Added / Cleared DPI Tags**
- Visual chips for added fingerprints (`+`), cleared fingerprints (`-`), gained bypasses (`GAIN`), and lost bypasses (`LOST`)
- Copyable side-by-side comparison text in English or Persian

---

### 7. Full CLI Automation Reference (`v3.0.0`)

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

**FilterNet Desktop Studio** یک برنامه گرافیکی تک‌فایلی خالص Go (`CGO_ENABLED=0` بدون هیچ وابستگی خارجی و بدون CDN) با تم چندلایه **Glassmorphism** (حالت تاریک و روشن + فارسی/انگلیسی زنده) برای **ویندوز، لینوکس و مک** است.

### ۱. امنیت و معماری

- **فقط روی `127.0.0.1`:** سرور محلی برنامه فقط روی لوپ‌بک کامپیوتر شما اجرا می‌شود و به شبکه یا اینترنت باز نمی‌شود.
- **توکن اختصاصی هر اجرا (`X-FilterNet-Token`):** تمام درخواست‌های API و استریم زنده با توکن تصادفی ایمن محافظت می‌شوند و هدرهای `Host` نامعتبر رد می‌شوند.
- **فونت‌ها و لوگو کاملاً آفلاین:** فونت‌های `Vazirmatn` و `JetBrains Mono` به‌صورت WOFF2 و لوگوی برداری **Cyber-Prism** مستقیم داخل باینری تعبیه شده‌اند.
- **مسیر ذخیره بکاپ و تاریخچه گزارش‌ها:**
  - لینوکس: `~/.config/filternet/backups/`
  - مک: `~/Library/Application Support/filternet/backups/`
  - ویندوز: `%AppData%\filternet\backups\`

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

### ۳. آموزش ۴ بخش اصلی برنامه

1. **اسکن و داشبورد زنده:** پروفایل منطقه (`ir` و غیره) و در صورت روشن بودن VPN، کارت شبکه واقعی (`Interface / Source IP`) را انتخاب کرده و **شروع اسکن زنده** را بزنید. پس از اتمام، امتیاز ۰ تا ۱۰۰، تفکیک سه‌لایه (مودم / داخلی / بین‌الملل)، امتیاز ۶ لایه، ماتریس ۲۴ پروب DPI با فیلتر `PASS`/`RST`/`DROP` و استخر `Reality SNI` نمایش داده می‌شود. می‌توانید گزارش HTML/PDF آماده شکایت در سامانه `195.cra.ir` را باز یا دانلود کنید، یا با **ارسال به تنظیم پنل ←** پلن بهینه‌سازی را مستقیم به تب دوم بفرستید.
2. **پنل و سرور خودکار:** ابتدا مقادیر **TunePlan** (شامل `Reality SNI`، طول و بازه `Fragment`، `DoH` خالص، `Mux`، اولویت پایین UDP/QUIC و `BBR`) را در صورت نیاز ویرایش کنید، سپس یکی از پنل‌های **3x-ui (سنایی)**، **Marzban (مرزبان)**، **Marzneshin (مرزنشین)**، **PasarGuard (پاسارگاد)**، **Hiddify Panel**، **JSON خام Xray/Sing-box** یا **SSH و اسکریپت VPS** را انتخاب کنید. همیشه ابتدا **تست اتصال و پیش‌نمایش Diff** را بزنید تا تغییرات دقیق (`+`/`-`) را ببینید و سپس **بکاپ و اعمال خودکار** را اجرا کنید؛ در هر لحظه از جدول پایین صفحه امکان **Rollback** وجود دارد.
3. **بهینه‌ساز لینک و سابسکریپشن (بدون نیاز به سرور):** لینک‌های `vless://`، `vmess://`، `trojan://`، `hy2://`، `tuic://`، `ss://`، سابسکریپشن Base64 یا URL، فایل WireGuard یا JSON خام را وارد کنید و با زدن **بهینه‌سازی خودکار** خروجی آماده در ۴ قالب (`Links / Config`، `Base64 Sub`، `Hiddify / Sing-box` و `Xray Client`) تحویل بگیرید.
4. **مقایسه گزارش‌ها (Diff):** دو فایل JSON قدیمی و جدید را قرار دهید تا تغییر امتیاز، افت یا رشد سرعت داخلی و بین‌المللی، تگ‌های DPI اضافه‌شده/پاک‌شده و روش‌های دورزدن جدید یا ازدست‌رفته نمایش داده شود.

### ۴. دستورات پرکاربرد CLI نسخه ۳.۰.۰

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
