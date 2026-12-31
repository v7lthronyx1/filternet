# Cross-Platform Setup Guide (Windows, macOS, Linux, Android / Termux)

**FilterNet v3.1.0** ships in two zero-dependency editions:
1. **Desktop Studio GUI & Go Engine (`filternet-desktop`, `filternet-go`):** Pure Go `1.22+` (`CGO_ENABLED=0`, zero external modules) with prebuilt binaries for Windows, Linux, and macOS (`amd64` & `arm64`) — see **[DESKTOP_STUDIO_GUIDE.md](DESKTOP_STUDIO_GUIDE.md)**.
2. **Python CLI Suite (`filternet`):** Pure Python 3.9+ standard library (`dependencies = []`) for diagnostics, Curve25519 keys, terminal QR codes, adaptive VPS audits, and multi-protocol config generation.

---

## Prebuilt Desktop Studio Binaries (Windows, Linux, macOS)

Download from **[GitHub Releases](https://github.com/v7lthronyx1/filternet/releases/latest)** (`SHA256SUMS.txt` included):
- **Windows:** `filternet-desktop-windows-amd64.exe` / `arm64.exe`
- **Linux:** `filternet-desktop-linux-amd64` / `arm64` (`chmod +x` then run `./filternet-desktop-linux-amd64 -lang en`)
- **macOS:** `filternet-desktop-macos-arm64` / `amd64` (`chmod +x`, `xattr -dr com.apple.quarantine`, then run)

Or build all 6 binaries locally from source:
```bash
bash scripts/build-desktop.sh dist
```

---

## One-Command Installation (CLI + Desktop Studio Auto-Download)

### Windows 10 / 11 (PowerShell)
```powershell
irm https://raw.githubusercontent.com/v7lthronyx1/filternet/main/install.ps1 | iex
```
Then open a new PowerShell/Terminal window and run:
```powershell
filternet
```
*(No Git required — `install.ps1` installs the Python CLI into `%LOCALAPPDATA%\FilterNet\venv`, downloads `filternet-desktop.exe` from GitHub Releases when reachable, and adds both commands to your user `PATH`.)*

### macOS, Linux & Android (Termux)
```bash
curl -fsSL https://raw.githubusercontent.com/v7lthronyx1/filternet/main/install.sh | bash
```
Launch the Desktop Studio GUI or interactive menu (English or Persian):
```bash
filternet-desktop
filternet
filternet menu --lang fa
```

Or run directly from a local git clone with zero installation:
```bash
git clone https://github.com/v7lthronyx1/filternet.git
cd filternet
python3 -m filternet doctor
```

---

## 1. Windows

### Diagnostics, Redaction & Hosts Pinning
```powershell
filternet doctor
filternet probe --redact
filternet probe -i 192.168.1.50
```
To fix stalled `pip` / Fastly downloads (`151.101.18.132` 5.5 KB stall and `.130`/`.66` ~41 KB full-GET stalls), run PowerShell **as Administrator**:
```powershell
filternet hosts-pin status
filternet hosts-pin apply
```
To undo later:
```powershell
filternet hosts-pin revert
```

### Encrypted DNS (Bare-IP DoH `1.1.1.1`)
Domain DoH (`cloudflare-dns.com`), DoT (`853/tcp`), DoQ (`853/udp`), and plaintext DNS (`53`/`5353`) are blocked/hijacked.
1. Generate the `dnscrypt-proxy` config:
   ```powershell
   filternet dns-config --target crossplatform -o dnscrypt-proxy.toml
   ```
2. Or print the Chrome/Edge/Brave bare-IP DoH guide and Windows policy keys:
   ```powershell
   filternet dns-config --target chrome
   ```

### Multi-Protocol Client Generation & WireGuard
Generate share links, Xray TLS Fragment JSON, Sing-box JSON, Clash Meta YAML, WireGuard `.conf`, and scannable terminal QR codes:
```powershell
filternet gen --ip 203.0.113.10 --protocols vless-reality-vision,vless-reality-xhttp,hysteria2,wireguard --count 3 --qr -o .\my-configs
filternet wg-prepare .\raw-profile.conf -o .\clean-profile.conf
```

---

## 2. macOS & iOS

### Diagnostics & Bare-IP DoH Profile (`.mobileconfig`)
```bash
filternet doctor
filternet probe --redact
filternet dns-config --target apple -o bare-ip-doh.mobileconfig
```
Double-click `bare-ip-doh.mobileconfig` (on macOS System Settings -> Profiles -> Install, or AirDrop it to iPhone/iPad) to force encrypted DNS directly to `https://1.1.1.1/dns-query` without needing DoT/port `853`.

Or run local `dnscrypt-proxy` via Homebrew:
```bash
brew install dnscrypt-proxy
filternet dns-config --target crossplatform -o "$(brew --prefix)/etc/dnscrypt-proxy.toml"
sudo brew services start dnscrypt-proxy
networksetup -setdnsservers Wi-Fi 127.0.0.1
```

### WireGuard & Fastly Pinning
```bash
filternet wg-prepare ~/Downloads/profile.conf -o ~/Downloads/profile-clean.conf
sudo filternet hosts-pin apply
```

---

## 3. Linux (Client & VPS Server)

### Client Diagnostics & Legacy Network Helpers
```bash
filternet doctor
filternet probe -i eth0 --redact
sudo filternet hosts-pin apply
filternet wg-prepare ~/Downloads/raw.conf -o ~/Downloads/clean.conf
```
Linux-specific system tools included under `scripts/`:
- [`./scripts/diagnose-vpn.sh`](../scripts/diagnose-vpn.sh) — Inspects NetworkManager rules, orphan `172.20.0.0/16` bridges, Surfshark `cache.json`, DNS, PMTU, and Fastly mirrors.
- [`./scripts/ss-wg`](../scripts/ss-wg) — Clean WireGuard tunnel lifecycle (`fix-system`, `up`, `down`, `clean`, `status`).
- [`./scripts/fix-fastly-apt.sh`](../scripts/fix-fastly-apt.sh) — Pins healthy Fastly POPs in `/etc/hosts` and installs `99-filternet-ipv4` for APT.

### One-Command Adaptive Iran VPS Deployment
Run directly on any fresh Ubuntu / Debian / RHEL / Alpine VPS (`amd64` or `arm64`):
```bash
curl -fsSL https://raw.githubusercontent.com/v7lthronyx1/filternet/main/scripts/vps-setup.sh | sudo bash -s -- --count 5 --qr
```
With a Cloudflare-proxied CDN domain (recommended when VPS provider ranges like DigitalOcean/Linode/OVH suffer Hop-30 loss):
```bash
curl -fsSL https://raw.githubusercontent.com/v7lthronyx1/filternet/main/scripts/vps-setup.sh | sudo bash -s -- --domain cdn.example.net --profile iran-cdn-rescue --users ali,sara --qr
```
Manage users anytime afterward:
```bash
sudo filternet server add-user --users reza,nima
sudo filternet server remove-user sara
sudo filternet server list
sudo filternet server export --user ali --qr
sudo filternet server status
```

---

## 4. Android / Termux

1. Install Termux from F-Droid or GitHub Releases, then run:
   ```bash
   curl -fsSL https://raw.githubusercontent.com/v7lthronyx1/filternet/main/install.sh | bash
   ```
2. Launch diagnostics or generate client configs / QR codes on the go:
   ```bash
   filternet menu --lang fa
   filternet gen --ip 203.0.113.10 --protocols vless-reality-vision,hysteria2 --qr
   ```
3. For encrypted DNS on Android (native Private DNS uses blocked DoT TCP/853):
   ```bash
   filternet dns-config --target android
   ```
   Configure RethinkDNS / Intra / Nebulo with bare-IP DoH `https://1.1.1.1/dns-query`.
