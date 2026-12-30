<p align="center">
  <img src="docs/images/filternet_logo.svg" alt="FilterNet Logo" width="124" height="124">
</p>

<h1 align="center">FilterNet v3.0.2 (فیلترنت)</h1>

<p align="center">
  <strong>Cross-Platform Glassmorphism Desktop Studio (Windows, Linux, macOS) · Multi-Panel Server Auto-Tuner (3x-ui / Marzban / Marzneshin / PasarGuard / Hiddify / VPS SSH) · Subscription &amp; WireGuard Optimizer · Zero-Dependency Go &amp; Python Censorship Forensics</strong>
</p>

<p align="center">
  <strong>نسخه ۳.۰.۰ فیلترنت: محیط گرافیکی شیشه‌ای (Glassmorphism) برای ویندوز، لینوکس و مک · اعمال خودکار تنظیمات روی پنل‌های سنایی، مرزبان، مرزنشین، پاسارگاد و هیدیفای همراه با Diff، بکاپ و Rollback · بهینه‌ساز سابسکریپشن و ۲۴ پروب زنده DPI</strong>
</p>

<p align="center">
  Built by <strong>Aiden Azad</strong> — <a href="https://github.com/v7lthronyx1">V7lthronyx</a>
</p>

<p align="center">
  <a href="#english">English Guide</a> ·
  <a href="#persian">راهنمای کامل فارسی</a> ·
  <a href="https://github.com/v7lthronyx1/filternet/releases/latest">Download Desktop Binaries</a> ·
  <a href="docs/DESKTOP_STUDIO_GUIDE.md">Desktop &amp; Panel Manual</a> ·
  <a href="docs/HIDDIFY_INTEGRATION.md">Hiddify / Go Core API</a> ·
  <a href="docs/BEGINNERS_GUIDE_EN.md">Beginner Guide (EN)</a> ·
  <a href="docs/BEGINNERS_GUIDE_FA.md">راهنمای ساده فارسی</a> ·
  <a href="docs/CROSS_PLATFORM_GUIDE.md">Cross-Platform Setup</a> ·
  <a href="README_FA.md">Dedicated Persian Page</a>
</p>

<p align="center">
  <img src="docs/images/filternet_brand_showcase.png" alt="FilterNet v3.0.0 Cyber-Prism Brand Identity and Glassmorphism Design" width="100%">
</p>

---

<a id="english"></a>

## English Guide

### What Is New in FilterNet v3.0.2 / v3.0.1 / v3.0.0?

- **`v3.0.2` Hiddify Alignment:** Marks unmeasured local gateways (`NotMeasured: true`, e.g. Android/iOS or when `ping` is unavailable) explicitly in `LatencyTier` and HTML/Studio reports (`NOT MEASURED` instead of `ISSUE` + `0.0% loss`), suppresses `ISP_ACCESS_HOP_LOSS_DEGRADATION` when Tier 1 was not measured, and emits Hiddify's real `HiddifyOptions` JSON keys (`remote-dns-address`, `direct-dns-address`, `block-quic`, `tls-tricks`, `mux`) in `BuildHiddifySnippetJSON`.
- **`v3.0.1` Hotfix (Fixes [#3](https://github.com/v7lthronyx1/filternet/issues/3)):** Native **Windows** (`iphlpapi.dll` `GetIpForwardTable` / `GetBestRoute` + `route print` fallback) and **macOS** (`route -n get`) default gateway detection, multi-port (`80`/`443`/`53`) + ICMP `ping` Tier-1 fallback, Windows `WSAECONNREFUSED` handling, and removal of the false `127.0.0.1:80` loopback probe.

1. **Cross-Platform Pure-Go Desktop Studio (`cmd/filternet-desktop` & `filternet-go gui`):**
   Single-binary chromeless desktop application for **Windows**, **Linux**, and **macOS** (`CGO_ENABLED=0`, zero external Go dependencies, zero CDN). Features a multi-layer **Glassmorphism** Dark & Light theme, live `FA` / `EN` switching with embedded `Vazirmatn` + `JetBrains Mono` WOFF2 fonts, the **Cyber-Prism** vector logo & OS window favicon, real-time SSE scanning, 6-layer breakdown, 24-probe DPI matrix, saved report history, report comparator, and 1-click OS desktop shortcut creation (with icon install on Linux).
2. **Automatic Server & Multi-Panel Auto-Tuner (`pkg/paneltune` & `filternet-go tune`):**
   Converts any FilterNet JSON report (or built-in operator presets: `mci-loss-2026`, `irancell-antifrag-2026`, `tci-http302-2026`) into an editable `TunePlan` and applies it with **unified Diff preview, automatic local backup, and 1-click Rollback**:
   - **3x-ui / x-ui (Sanaei):** patches Reality `dest` / `serverNames`, `sockopt.tcpFastOpen`, optional port `443` rebind, and `xrayTemplateConfig` (`freedom` fragment outbound + bare-IP DoH/TCP-53 DNS), then restarts Xray.
   - **Marzban / Marzneshin / PasarGuard:** authenticates via OAuth2 (`/api/admin/token` & `/api/admins/token`), patches core or named backend (`/api/backends`) Xray/Sing-box JSON config, backs up locally, updates, and restarts.
   - **Hiddify Panel (Hiddify Manager):** connects via `Hiddify-API-Key` to inspect status/users/configs, optimizes user links, and prints the exact `hiddifypanel set-setting` + `hiddify apply` command block.
   - **Raw Xray / Sing-box JSON:** patches pasted config files 100% offline with unified diff output.
   - **VPS SSH Auto-Tuner & Script Generator:** builds an idempotent `filternet-vps-tune.sh` (Linux `BBR`/`fq`/`TFO`/`MTU probing`, optional healthy Fastly POP `/etc/hosts` pin, auto-detect & patch Hiddify/Marzban/3x-ui/Xray/Sing-box with `/var/backups/filternet-*` backups) and executes `Dry-Run` or live over system `ssh`.
3. **Universal Subscription, Share-Link & Client Config Optimizer:**
   Works without server access: paste `vless://`, `vmess://`, `trojan://`, `hy2://`, `tuic://`, `ss://` links, Base64 subscriptions, subscription URLs, WireGuard `.conf`, or raw Xray/Sing-box JSON to rewrite blocked Reality SNIs, attach TLS fragment parameters, enforce `fp=chrome` & `alpn=h2,http/1.1`, demote blocked UDP/QUIC links, and output **Links / Config**, **Base64 Sub**, **Hiddify / Sing-box JSON**, and **Xray Client JSON**.
4. **Cyber-Prism Brand Identity (`docs/images/`):**
   Includes master vector SVG ([filternet_logo.svg](docs/images/filternet_logo.svg)), transparent `512×512` PNG ([filternet_logo.png](docs/images/filternet_logo.png)), Windows `.ico` ([filternet_icon.ico](docs/images/filternet_icon.ico)), and embedded Go helpers (`BrandLogoHTML()`, `BrandLogoDataURI()`).

---

### Desktop Studio v3.0.0 Visual Tour

| Dark Glassmorphism Dashboard (Persian RTL) | Light Glassmorphism Dashboard (English LTR) |
| :---: | :---: |
| ![FilterNet Studio Dark Glassmorphism Dashboard](docs/images/08_studio_scanner_dark_fa.png) | ![FilterNet Studio Light Glassmorphism Dashboard](docs/images/09_studio_scanner_light_en.png) |

| Direct Panel Auto-Tuner (`3x-ui` Diff & Backup) | VPS SSH & Self-Contained `filternet-vps-tune.sh` |
| :---: | :---: |
| ![FilterNet Studio 3x-ui Auto-Tuner Diff and Backup](docs/images/10_studio_panel_tuner_fa.png) | ![FilterNet Studio VPS SSH Auto-Script Generator](docs/images/11_studio_vps_ssh_fa.png) |

| Subscription Optimizer (`Hiddify / Sing-box` Output) | Longitudinal Report Comparator (`Diff`) |
| :---: | :---: |
| ![FilterNet Studio Subscription Optimizer](docs/images/12_studio_sub_optimizer_fa.png) | ![FilterNet Studio Report Diff Comparator](docs/images/13_studio_report_diff_fa.png) |

---

### 3 Ways to Install & Launch

#### 1. Direct Prebuilt Desktop Binaries (No Go / No Python Required)
Download the single-file executable for your platform from **[GitHub Releases (`v3.0.0`)](https://github.com/v7lthronyx1/filternet/releases/latest)** (with `SHA256SUMS.txt`):

| Platform | Architecture | Binary |
| :--- | :--- | :--- |
| **Windows 10/11** | `amd64` / `arm64` | `filternet-desktop-windows-amd64.exe` / `filternet-desktop-windows-arm64.exe` |
| **Linux** | `amd64` / `arm64` | `filternet-desktop-linux-amd64` / `filternet-desktop-linux-arm64` |
| **macOS** | `arm64` / `amd64` | `filternet-desktop-macos-arm64` / `filternet-desktop-macos-amd64` |

```bash
chmod +x filternet-desktop-linux-amd64
./filternet-desktop-linux-amd64 -lang en
```
*(On macOS, run `xattr -dr com.apple.quarantine filternet-desktop-macos-arm64` before the first launch.)*

#### 2. One-Command Installer (CLI + Auto-Downloads Desktop Studio)

**Windows 10/11 (PowerShell):**
```powershell
irm https://raw.githubusercontent.com/v7lthronyx1/filternet/main/install.ps1 | iex
filternet-desktop
filternet
```

**macOS, Linux & Android (Termux):**
```bash
curl -fsSL https://raw.githubusercontent.com/v7lthronyx1/filternet/main/install.sh | bash
filternet-desktop
filternet
```

#### 3. Build or Install From Go Source (`Go 1.22+`, Zero External Dependencies)
```bash
git clone https://github.com/v7lthronyx1/filternet.git
cd filternet
bash scripts/build-desktop.sh dist
./dist/filternet-desktop-linux-amd64 -lang en
```
Or install the standalone Go CLI directly:
```bash
go install github.com/v7lthronyx1/filternet/cmd/filternet-go@latest
go install github.com/v7lthronyx1/filternet/cmd/filternet-desktop@latest
```

---

### Complete Step-by-Step Tutorial (Desktop Studio + Panels + CLI)

For screenshots and field-by-field instructions, see **[docs/DESKTOP_STUDIO_GUIDE.md](docs/DESKTOP_STUDIO_GUIDE.md)**.

#### Step 1 — Run Live Diagnostics & Export Offline Evidence
1. Launch `filternet-desktop` (defaults to `127.0.0.1` loopback with per-session `X-FilterNet-Token` security).
2. Choose your **Region Profile** (`ir`, `global`, `cn`, `ru`, `tr`, `af`, `id`, `br`). If a VPN is currently active, select your raw ISP network adapter in **Interface / Source IP** (e.g., `eth0` or USB tether) to measure the real carrier line without disabling your VPN.
3. Keep **Redact IP** enabled before taking screenshots or sharing reports.
4. Click **Start Live Scan** to execute DNS, DoH/DoT/DoQ, 24 DPI probes, Reality SNI pool checks, Fastly 6-POP downloads, cloud reachability, and domestic vs international speedtests.
5. Inspect the **3-Tier Fault Attribution**, **6-Layer Breakdown**, and filterable **24-Probe DPI Matrix** (`ALL`, `PASS`, `RST`, `DROP`). Export **HTML / Print-to-PDF** for `195.cra.ir` regulatory complaints, or click **`Send to Panel Tuner →`**.

#### Step 2 — Auto-Tune Your Server Panel (With Diff, Backup & Rollback)
1. In **Server & Panel Tuner**, review the derived `TunePlan` (`Reality SNI`, `Fragment Length/Interval`, `Primary Bare-IP DoH`, `Loss-Resilient Mux`, `Demote UDP/QUIC`, `Prefer Port 443`, `Linux BBR + TFO`). You can also load built-in presets: `mci-loss-2026`, `irancell-antifrag-2026`, or `tci-http302-2026`.
2. Pick your panel tile (`3x-ui / x-ui`, `Marzban`, `Marzneshin`, `PasarGuard`, `Hiddify Panel`, `Xray JSON`, or `Sing-box JSON`) and enter URL + credentials (or API key / session cookie).
3. Always click **`Test & Preview Diff`** first to verify exact unified diff changes.
4. Click **`Backup & Auto-Apply`**. FilterNet saves a local JSON backup first (`~/.config/filternet/backups/`, `~/Library/Application Support/filternet/backups/`, or `%AppData%\filternet\backups\`), updates the panel, and restarts the service.
5. Click **`Rollback`** in the Local Backups table at any time to restore the previous config cleanly.

#### Step 3 — Tune Any VPS via SSH or Self-Contained Bash Script
1. Switch to **VPS SSH / Auto-Script** inside Tab 2.
2. Select desired steps (`BBR + fq + TFO`, `Auto-patch Hiddify / Marzban / 3x-ui / Xray / Sing-box`, `Restart Panels`, optional `Pin Healthy Fastly POP`).
3. Click **`Generate VPS Script`** to download/copy `filternet-vps-tune.sh`, or enter your SSH details and run **`SSH Dry-Run`** followed by **`Apply via SSH`**. Modified server files are backed up in `/var/backups/filternet-*`.

#### Step 4 — Optimize Client Subscriptions Without Server Access
1. Open **Link Optimizer** and paste `vless://`, `vmess://`, `trojan://`, `hy2://`, `tuic://`, `ss://` links, Base64 subscription text, an HTTPS subscription URL, a WireGuard `.conf`, or raw Xray/Sing-box JSON.
2. Click **`Optimize Now`** and copy output from **Links / Config**, **Base64 Sub**, **Hiddify / Sing-box**, or **Xray Client**.

#### Step 5 — Compare Reports Over Time (`Diff`)
Open **Report Diff**, paste an older JSON report and a newer JSON report, and click **`Compare Reports`** to inspect score deltas, domestic/international speed shifts, added/cleared DPI fingerprints, and gained/lost bypasses.

---

### Complete CLI Command Reference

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
```

**Python Suite & One-Command VPS Deploy:**
```bash
filternet                                                                # Interactive bilingual wizard (--lang fa for Persian)
filternet gui --lang fa                                                  # Launch Desktop Studio GUI from Python CLI
filternet probe -i eth0 --redact                                         # Live 3-way check, DNS, DoQ/QUIC, DPI, Fastly full GET & cloud test
sudo filternet hosts-pin apply                                           # Pin Fastly POPs verified on full download (fixes 5.5 KB & ~41 KB stalls)
filternet wg-prepare raw.conf -o clean.conf                              # Optimize WireGuard .conf (MTU 1280, Keepalive 25, DoH Endpoint)
filternet dns-config --target apple -o bare-ip-doh.mobileconfig          # Generate iOS/macOS bare-IP DoH profile (or android / chrome / systemd)
filternet gen --ip 203.0.113.10 --protocols all --count 5 --qr -o ./out  # Generate 11-protocol bundles for 5 users + Fragment + QR
sudo filternet server add-user --users ali,sara                          # Add users to an existing FilterNet VPS deployment
```

**One-Command Adaptive Iran VPS Deploy (Ubuntu / Debian / RHEL / Alpine):**
```bash
curl -fsSL https://raw.githubusercontent.com/v7lthronyx1/filternet/main/scripts/vps-setup.sh | sudo bash -s -- --count 5 --qr
```

---

### Core Engine Highlights (`v2.6.0` Foundations Included in `v3.0.0`)

- **Cyber Forensic Dark/Light Offline HTML UI (`~195 KB`) & Fixed `390px` Mobile Layout** with embedded `Vazirmatn` + `JetBrains Mono` WOFF2 fonts (zero CDN) and 6-layer breakdown.
- **24 Live DPI Probes & MCI Audit #7 Countermeasures** (`sni_end_shift`, `hdr_mid_sni`, `tls12_normal`, `split_5b`, `rec_hdr_split`, `rec_split_10`, `sni_upper_mixed`, `pad_before_sni`, `clean_sni_reality`), detecting **Anti-Fragmentation RST Traps** and `TCP_SPLIT_2B_BLOCKED_REC_REQUIRED`.
- **HTTP/2 Bare-IP DoH & Reality SNI Pool** (`8.8.8.8`, `9.9.9.9`, `94.140.14.14`, `1.1.1.1`; `cloudflare.com`, `cdn.jsdelivr.net`, `microsoft.com`, `dns.google`) with copy-ready Hiddify/Xray snippets.
- **Zero-Dependency Pure-Go Engine (`pkg/filternet`)** ready for single-call embedding inside **`hiddify-core` / `sing-box` / Android / iOS / Flutter** via `filternet.RunToHTML(ctx, opts)` ([docs/HIDDIFY_INTEGRATION.md](docs/HIDDIFY_INTEGRATION.md)).

![FilterNet Interactive Menu in Kali Linux](docs/images/01_filternet_overview.png)

![Side-by-Side Comparison: Direct Iran MCI Filtering vs Clean Unfiltered Baseline](docs/images/06_filtering_vs_clean_comparison.png)

![Live E2E Verification Terminal: Reality+Fragment Tunnel Bypass Over Raw MCI](docs/images/07_live_e2e_terminal_verification.png)

### Real Dec-2026 Filtering Findings (`eth0` behind VPN on `AS197207`)

![Live FilterNet Probe Showing Dec-2026 Filtering](docs/images/02_how_filtering_breaks_things.png)

| What Breaks | Dec-2026 Empirical Finding | Built-in FilterNet Fix |
| :--- | :--- | :--- |
| **Is it my antenna/modem or filtering?** | Tier 1 LAN `0.0%` loss (`0.59 ms`), Tier 2 IR domestic `15/15` OK (`32.61 Mbps`), Vultr-AMS `18.19 Mbps` clean vs VPN `16.7%–23.3%` loss | `filternet probe` / Desktop Studio 3-Way Attribution (`ISP_CORE_FILTERING_CONFIRMED`) |
| **Sites & DNS fail everywhere** | Forged PCAP DNS surged `102 -> 176` (`+72.5%`) on `53` & `5353`; `HTTPS RR` stripped (`22 -> 8`); `DoT 0/7`, `DoH-Dom 0/5`, `DoQ 0/2`, `HTTP/3 0/6` (`42 out / 0 in`) | `filternet dns-config --target apple|android|chrome|crossplatform|systemd` (Bare-IP DoH) |
| **`apt` / `pip` freeze mid-download** | **Expanded to `3 / 4` Fastly POPs**: `.18.132` (`5.5 KB`, `75` retrans) + **`.130.132` & `.66.132` stall at `~41 KB` on full GET**; only `146.75.118.132` clean (`1.71 Mbps`) | `sudo filternet hosts-pin apply` or VPS script Fastly pin |
| **DPI cuts connections at 51 ms** | `143` forged `TCP RST`s (`86.7%` `TTL=60`, `51.03 ms` vs `145.73 ms`, `p=3.51e-40`); `ECH GREASE = 0/18`, `rec_split_2/5 = 11/18` | Auto-Tuner & Fragment profiles (`tlshello,10-30,1-5` / `10-20,10-20`) + Reality `Vision`/`XHTTP` |
| **Some VPS IPs lag or drop completely** | `21/59` (`35.6%`) failed (`Linode 5/6`, `DO 6/7`, `OVH 4/5`); Hop-30 `10.71.111.x` loops to `7,628 ms` & `62.5%–75.0%` loss | `filternet server audit` flags high-risk ASNs & picks `iran-cdn-rescue` |

![Adaptive VPS Audit and Multi-Protocol Deploy Preview](docs/images/03_tools_and_fixes_preview.png)

![Multi-User Multi-Protocol Config Generator with Terminal QR](docs/images/04_cross_platform_quickstart.png)

---

<a id="persian"></a>

## راهنمای کامل فارسی

### چه چیزهایی در نسخه ۳.۰.۰ فیلترنت جدید است؟

۱. **محیط گرافیکی دسکتاپ Glassmorphism برای ویندوز، لینوکس و مک (`cmd/filternet-desktop` و `filternet-go gui`):**
   باینری تک‌فایلی خالص Go (`CGO_ENABLED=0` بدون هیچ وابستگی خارجی و بدون CDN) با تم شیشه‌ای دوگانه **تاریک و روشن**، کلید تغییر زنده **`فارسی / English`**، فونت‌های آفلاین `Vazirmatn` و `JetBrains Mono`، لوگوی اختصاصی **منشور سایبری (Cyber-Prism)**، اسکن زنده (SSE)، ماتریس ۲۴ پروب DPI، تاریخچه اسکن‌ها، مقایسه ممیزی‌ها و دکمه ساخت میانبر دسکتاپ همراه با آیکون.
۲. **تنظیم خودکار سرور و پنل‌ها (`pkg/paneltune` و `filternet-go tune`):**
   بر اساس گزارش واقعی فیلترنت شما (یا پریست‌های آماده `mci-loss-2026`، `irancell-antifrag-2026` و `tci-http302-2026`) یک `TunePlan` قابل ویرایش می‌سازد و همراه با **پیش‌نمایش Diff، بکاپ محلی و بازگردانی یک‌کلیکی (Rollback)** اعمال می‌کند:
   - **سنایی (`3x-ui / x-ui`):** اصلاح `dest` / `serverNames` ریالیتی، `tcpFastOpen`، تغییر اختیاری پورت به `443`، فرگمنت و DNS در `xrayTemplateConfig` و ری‌استارت.
   - **مرزبان، مرزنشین و پاسارگاد:** اتصال OAuth2، ویرایش خودکار هسته Xray/Sing-box (یا Backend انتخابی در مرزنشین)، بکاپ محلی و ری‌استارت.
   - **هیدیفای پنل (`Hiddify Manager`):** اتصال با `Hiddify-API-Key` برای بررسی وضعیت/کاربران/لینک‌ها و تولید دستورات آماده `hiddifypanel set-setting` و `hiddify apply`.
   - **اسکریپت و اجرای SSH روی VPS:** تولید اسکریپت `filternet-vps-tune.sh` (تنظیم `BBR`، `fq`، `TFO`، پین اختیاری نود سالم Fastly و پچ خودکار پنل‌ها با بکاپ در `/var/backups/filternet-*`) و اجرای `Dry-Run` یا زنده از طریق `ssh`.
۳. **بهینه‌ساز سابسکریپشن، لینک و WireGuard بدون نیاز به دسترسی سرور:**
   پشتیبانی از `vless://`، `vmess://`، `trojan://`، `hy2://`، `tuic://`، `ss://`، سابسکریپشن Base64 یا URL، فایل WireGuard `.conf` و JSON خام Xray/Sing-box با خروجی **Links / Config**، **Base64 Sub**، **Hiddify / Sing-box JSON** و **Xray Client JSON**.

### تصاویر واقعی محیط گرافیکی FilterNet Studio v3.0.0

| داشبورد و اسکنر زنده — تم تاریک فارسی | داشبورد و اسکنر زنده — تم روشن انگلیسی |
| :---: | :---: |
| ![محیط تاریک FilterNet Studio](docs/images/08_studio_scanner_dark_fa.png) | ![محیط روشن FilterNet Studio](docs/images/09_studio_scanner_light_en.png) |

| تنظیم خودکار پنل 3x-ui همراه با Diff و بکاپ | اسکریپت خودکار VPS و SSH |
| :---: | :---: |
| ![پنل تیونر 3x-ui](docs/images/10_studio_panel_tuner_fa.png) | ![اسکریپت SSH سرور](docs/images/11_studio_vps_ssh_fa.png) |

| بهینه‌ساز سابسکریپشن (`Hiddify / Sing-box`) | مقایسه دو گزارش ممیزی (`Diff`) |
| :---: | :---: |
| ![بهینه‌ساز سابسکریپشن](docs/images/12_studio_sub_optimizer_fa.png) | ![مقایسه گزارش‌ها](docs/images/13_studio_report_diff_fa.png) |

### دانلود، نصب و اجرای سریع

- **دانلود مستقیم باینری آماده (بدون نیاز به نصب Go یا Python):** از صفحه **[GitHub Releases (`v3.0.0`)](https://github.com/v7lthronyx1/filternet/releases/latest)** فایل مخصوص سیستم‌عامل خودتان (`windows-amd64.exe`، `linux-amd64`، `macos-arm64` و نسخه `arm64/amd64` همه آن‌ها) را دانلود و اجرا کنید.
- **نصب یک‌دستوری ویندوز (PowerShell):**
  ```powershell
  irm https://raw.githubusercontent.com/v7lthronyx1/filternet/main/install.ps1 | iex
  filternet-desktop
  filternet menu --lang fa
  ```
- **نصب یک‌دستوری مک، لینوکس و اندروید (Termux):**
  ```bash
  curl -fsSL https://raw.githubusercontent.com/v7lthronyx1/filternet/main/install.sh | bash
  filternet-desktop
  filternet menu --lang fa
  ```
- **ساخت از روی سورس Go:**
  ```bash
  bash scripts/build-desktop.sh dist
  ./dist/filternet-desktop-linux-amd64 -lang fa
  ```

### آموزش خلاصه ۴ مرحله‌ای (راهنمای کامل: [docs/DESKTOP_STUDIO_GUIDE.md](docs/DESKTOP_STUDIO_GUIDE.md))

۱. **اسکن و تشخیص:** برنامه را باز کنید، منطقه (`ir`) را انتخاب کنید و اگر VPN روشن است از منوی کارت شبکه مسیر واقعی اپراتور را انتخاب کنید. سپس **شروع اسکن زنده** را بزنید و گزارش HTML/PDF یا دکمه **ارسال به تنظیم پنل ←** را انتخاب کنید.
۲. **تنظیم خودکار پنل:** نوع پنل (`3x-ui`، `Marzban`، `Marzneshin`، `PasarGuard`، `Hiddify Panel` یا فایل خام JSON) را انتخاب کرده، ابتدا **تست اتصال و پیش‌نمایش Diff** را ببینید و سپس **بکاپ و اعمال خودکار** را بزنید. هر زمان خواستید از بخش بکاپ‌ها **Rollback** کنید.
۳. **سرور VPS با SSH:** از تب `SSH و اسکریپت خودکار VPS` اسکریپت `filternet-vps-tune.sh` را دانلود یا مستقیم با `Dry-Run` و سپس اجرا روی سرور اعمال کنید.
۴. **بهینه‌ساز سابسکریپشن (بدون سرور):** لینک‌ها یا آدرس سابسکریپشن/فایل WireGuard را وارد کنید تا نسخه تیون‌شده همراه با JSON آماده `Hiddify / Sing-box` و `Xray` تحویل بگیرید.

**راه‌اندازی یک‌دستوری سرور VPS جدید لینوکس (برای مثال برای ۵ کاربر همراه با QR کد):**
```bash
curl -fsSL https://raw.githubusercontent.com/v7lthronyx1/filternet/main/scripts/vps-setup.sh | sudo bash -s -- --count 5 --qr
```

---

## Docs & Companion Forensics

- **[Desktop Studio v3.0.0 & Panel Auto-Tuner Complete Manual (EN / FA)](docs/DESKTOP_STUDIO_GUIDE.md)**
- [Hiddify / Go Core Integration Guide (`pkg/filternet` & `RunToHTML`)](docs/HIDDIFY_INTEGRATION.md)
- [Beginner Guide — No Tech Skills Needed (EN)](docs/BEGINNERS_GUIDE_EN.md) · [راهنمای ساده فارسی (FA)](docs/BEGINNERS_GUIDE_FA.md)
- [Cross-Platform Setup Guide (Windows, macOS, Linux, Android/Termux)](docs/CROSS_PLATFORM_GUIDE.md)
- [MCI (`AS197207`) Multi-Session Forensic Findings (V1–V4 Dec 2026)](docs/MCI_FORENSIC_FINDINGS.md) · [MCI V6 Findings](docs/MCI_V6_FORENSIC_FINDINGS.md) · [TCI ADSL Findings](docs/TCI_ADSL_FORENSIC_FINDINGS.md)
- [Root Causes & Applied Fixes](docs/TIMELINE_AND_FIXES.md) · [Manual Diagnostics Guide](docs/DIAGNOSTICS_GUIDE.md)
- Full `dumpcap`/`tshark` PCAP captures & legal complaint bundles (`195.cra.ir`): **[shitnet](https://github.com/v7lthronyx1/shitnet)**

No private keys, subscriber IPs, or raw packet captures live in this repository ([SECURITY.md](SECURITY.md) · [CONTRIBUTING.md](CONTRIBUTING.md)).

MIT License — Copyright (c) 2026 **Aiden Azad (V7lthronyx)**
