# Plain-Language Guide (No Tech Background Needed)

> نسخه فارسی این راهنما: [راهنمای ساده و کامل فارسی](BEGINNERS_GUIDE_FA.md)

If you have ever stared at your screen wondering why Google loads fine while your VPN spins forever, downloads freeze halfway, or your phone shows full signal bars yet everything foreign times out — this guide is for you.

You do **not** need networking experience to use **FilterNet v3.0.0**. Launch the visual **Glassmorphism Desktop Studio (`FilterNet Studio`)** on **Windows**, **macOS**, and **Linux** (zero terminal needed), or run the interactive bilingual CLI on any platform including Android (`Termux`). Every change is backed up and reversible with one click.

---

## Easiest Option: Visual Desktop Studio (No Terminal Needed!)

Download the single-file **FilterNet Desktop Studio** binary for your OS from **[GitHub Releases](https://github.com/v7lthronyx1/filternet/releases/latest)** (`windows-amd64.exe`, `linux-amd64`, or `macos-arm64`) and launch it.

![FilterNet Desktop Studio — Light Glassmorphism Dashboard](images/09_studio_scanner_light_en.png)

1. Click **`Start Live Scan`** to see immediately whether the issue is your modem/antenna or ISP filtering.
2. If you manage a server panel (`3x-ui`, `Marzban`, `Marzneshin`, `PasarGuard`, or `Hiddify`), click **`Send to Panel Tuner →`**, inspect changes via **`Test & Preview Diff`**, and click **`Backup & Auto-Apply`** (with 1-click **Rollback**).
3. If you only have VPN share links or a subscription URL (no server access), open **`Link Optimizer`**, paste your links/subscription/WireGuard `.conf`, and copy ready-to-import **`Hiddify / Sing-box`** or **`Xray`** configs.

![FilterNet Studio Subscription & Link Optimizer](images/12_studio_sub_optimizer_fa.png)

Full visual manual: **[DESKTOP_STUDIO_GUIDE.md](DESKTOP_STUDIO_GUIDE.md)**.

---

## First: Is It Your Antenna/Modem or Internet Filtering?

![Live FilterNet Probe Showing Dec-2026 Filtering](images/02_how_filtering_breaks_things.png)

In **FilterNet v2.0**, the very first check tests three layers at once so nobody can blame your phone antenna or modem:
- **Layer 1 (Your Router / Gateway):** Checks local packet loss (`0.0%` means your Wi-Fi / LAN / cellular hop to your modem is fine).
- **Layer 2 (Domestic Hosts inside Iran):** Checks `aparat.com` and `arvancloud.ir` (fast & healthy means your local carrier line works).
- **Layer 3 (Foreign Servers & Filtering Core):** Checks DNS forgery (`53` & `5353`), QUIC/DoQ (`853/udp`, `443/udp`), `TCP RST` handshake cutoffs (`51 ms`), Fastly partial stalls (`5.5 KB` & `~41 KB`), and cloud blackholes (`Linode`, `DigitalOcean`, `OVH`).

---

## Step 1: One-Command Install (Windows, macOS, Linux, Android/Termux)

- **Windows 10/11 (PowerShell):**
  ```powershell
  irm https://raw.githubusercontent.com/v7lthronyx1/filternet/main/install.ps1 | iex
  filternet
  ```
- **macOS, Linux, and Android (Termux):**
  ```bash
  curl -fsSL https://raw.githubusercontent.com/v7lthronyx1/filternet/main/install.sh | bash
  filternet
  ```

Want the Persian interactive menu? Add `--lang fa` (or press `L` inside the menu):
```bash
filternet menu --lang fa
```

![FilterNet v2.0 Interactive Menu in Kali Linux](images/01_filternet_overview.png)

---

## Step 2: Check Your Internet Safely (`doctor` & `probe`)

From the interactive menu pick **[1] Quick Diagnostics**, or run directly in Terminal/PowerShell (reads only — changes nothing):

```bash
filternet doctor
filternet probe --redact
```

Adding `--redact` automatically hides your home/LAN/local IPs (`192.168.x.x`) so screenshots are safe to share online. Read the **`[What This Means]`** section at the bottom for plain-English action items.

---

## Step 3: Everyday Fixes & Own-Server Setup

### Fix A — Downloads Freeze at ~5 KB or ~41 KB (`apt` / `pip` / Fastly)
Two new sibling Fastly IPs (`151.101.130.132` and `151.101.66.132`) now pass tiny tests yet stall around **~41 KB** on real files, alongside `151.101.18.132` (`5.5 KB`).
FilterNet v2.0 tests **full-file downloads** before pinning healthy mirrors:
```bash
filternet hosts-pin status
sudo filternet hosts-pin apply
```
Undo anytime:
```bash
sudo filternet hosts-pin revert
```

### Fix B — Encrypted DNS Without Leaking Domain Names
Native Android Private DNS (`853`), DoT, DoQ, and domain-SNI DoH (`cloudflare-dns.com`) are blocked. Talk directly to `https://1.1.1.1/dns-query`:
- **iOS / macOS (`.mobileconfig` profile):**
  ```bash
  filternet dns-config --target apple -o bare-ip-doh.mobileconfig
  ```
- **Android (RethinkDNS / Intra / Nebulo instructions):**
  ```bash
  filternet dns-config --target android
  ```
- **Chrome / Edge / Windows Policy or `dnscrypt-proxy`:**
  ```bash
  filternet dns-config --target chrome
  filternet dns-config --target crossplatform -o dnscrypt-proxy.toml
  ```

### Fix C — Optimize WireGuard `.conf` for Iran (`MTU = 1280`)
```bash
filternet wg-prepare my-vpn.conf -o fixed-vpn.conf
```

### Fix D — Deploy Your Own Adaptive VPN Server in 1 Command + Phone QR
If you bought a Linux VPS (`Ubuntu` / `Debian` / `Alpine` / `RHEL`), run one command as `root` on the server:
```bash
curl -fsSL https://raw.githubusercontent.com/v7lthronyx1/filternet/main/scripts/vps-setup.sh | sudo bash -s -- --count 5 --qr
```

![Adaptive VPS Audit and Multi-Protocol Deploy Preview](images/03_tools_and_fixes_preview.png)

![Multi-User Multi-Protocol Config Generator with Terminal QR](images/04_cross_platform_quickstart.png)

What it does automatically:
1. Checks if your VPS provider (`DigitalOcean`, `Linode`, `OVH`, `Hetzner`, `Vultr`) suffers Iran Hop-30 drops and selects the safest matching profile (`iran-strict-2026`, `iran-mobile-mci`, or `iran-cdn-rescue` when `--domain` is supplied).
2. Actively benchmarks clean TLS `1.3` + `h2` Reality SNIs.
3. Enables TCP BBR, installs Xray / Hysteria2 / TUIC / WireGuard, configures firewall + `systemd`, and generates share links, Xray TLS Fragment configs (`dialerProxy`), Sing-box, Clash Meta, WireGuard `.conf`, and scannable **QR codes** right in the terminal!

Just want to generate client configs or QR codes offline for any server IP? Pick **[2]** in `filternet menu` or run:
```bash
filternet gen --ip 203.0.113.10 --protocols vless-reality-vision,hysteria2,wireguard --count 3 --qr -o ./configs-out
```
