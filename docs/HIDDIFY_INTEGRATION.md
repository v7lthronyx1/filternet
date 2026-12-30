# Hiddify / Go Core Integration Guide (`pkg/filternet`)

**FilterNet (`v3.0.0`)** exposes a clean, **zero-dependency Pure Go package** designed for direct embedding inside **`hiddify-core`** (`sing-box`), `gomobile` (Android/iOS), desktop Flutter apps (Windows/macOS/Linux), and standalone diagnostic binaries — while keeping the independent **FilterNet** tool & repository fully standalone under **Aiden Azad (V7lthronyx)**.

---

## Key Architecture Highlights

1. **Zero External Go Dependencies (`go 1.22` standard library only):** `go.mod` contains zero third-party packages. Compiles natively with `CGO_ENABLED=0` across `linux/amd64`, `linux/arm64`, `android/arm64`, `darwin/arm64`, `ios/arm64`, and `windows/amd64`.
2. **iOS App Store Compliance & Dynamic Region Config (`Region`):** Zero `.ir` or country-specific provider domains are compiled into Go binaries. Pass `Region: "ir"` (`"cn"`, `"ru"`, `"tr"`, `"af"`, `"id"`, `"br"`, `"global"`, or `"other"`) and FilterNet normalizes aliases (`"other"`, `"auto"`, `"default"` -> `"global"`), fetches `regions/<region>.json` dynamically from GitHub (`raw.githubusercontent.com`) with jsDelivr CDN mirror and 24h local disk cache (`CacheDir`), immediately caches a `global` fallback for 24h on explicit HTTP `404` (avoiding extra lookups for unknown regions), and supports optional `RegionConfigURL` / `RegionConfigJSON` overrides or built-in neutral global fallback.
3. **Single-Function Call -> Self-Contained HTML File:** Calling `filternet.RunToHTML(ctx, opts)` executes all forensic probes + Domestic vs International speedtests concurrently, renders a single offline-ready bilingual (`FA` / `EN`) interactive `.html` dashboard with embedded SVG throughput charts and `Print / Save as PDF` support, and returns its absolute file path.
4. **Single-Connection vs Multi-Connection Speedtest + Adaptive Upload:** Measures both **1-stream** (`SingleStreamMbps`) and **4-stream** (`MultiStreamMbps`) download throughput on Domestic and International routes to distinguish per-flow throttling from total line bandwidth, plus adaptive staged POST upload (`MeasureAdaptiveUpload`) that adapts payload size from slow ADSL (`96 KB`) up to fiber (`2 MB`, 1-stream & 2-stream). International upload uses `speed.cloudflare.com/__up`, and `regions/<region>.json` supports optional `domestic_upload` POST endpoints when available.
5. **VPN Tunnel Bypass Hooks (`SocketProtector` & `CustomDialContext`):**
   - On Android (`VpnService`), pass `opts.SocketProtector` so FilterNet probes measure the **raw ISP cellular/Wi-Fi path** cleanly without looping back into the active TUN interface.
   - Or pass `opts.CustomDialContext` to bind probes to Hiddify's `direct` outbound dialer directly.

---

## Quick Integration Example (One Call)

```go
package main

import (
	"context"
	"fmt"
	"path/filepath"
	"time"

	"github.com/v7lthronyx1/filternet/pkg/filternet"
)

func runDiagnosticsForHiddify(cacheDir, region string, protectFd func(fd uintptr) error) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	htmlPath, err := filternet.RunToHTML(ctx, filternet.Options{
		OutputHTMLPath:  filepath.Join(cacheDir, "filternet-report.html"),
		CacheDir:        cacheDir,
		Region:          region,
		Lang:            "fa",
		RedactIP:        true,
		SocketProtector: protectFd,
		OnProgress: func(p filternet.Progress) {
			fmt.Printf("[%d%%] %s: %s\n", p.Percent, p.Stage, p.Detail)
		},
	})
	return htmlPath, err
}
```

### Passing `sing-box` Direct Dialer (Optional)

If calling from inside `hiddify-core` where a direct `N.Dialer` already handles interface binding and Android socket protection:

```go
opts := filternet.Options{
	OutputHTMLPath: outPath,
	Lang:           "fa",
	RedactIP:       true,
	CustomDialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
		return directDialer.DialContext(ctx, network, addr)
	},
}
htmlFile, err := filternet.RunToHTML(ctx, opts)
```

---

## Standalone Go CLI (`cmd/filternet-go`)

Users without Hiddify can install or compile the standalone Go binary directly:

```bash
go install github.com/v7lthronyx1/filternet/cmd/filternet-go@latest
filternet-go -region ir -lang fa -redact -o filternet-report.html
```

Or bind probes to a raw ISP interface behind an active VPN:

```bash
filternet-go -region ir -i eth0 -redact -o report.html
```

---

## What the HTML Report Contains

- **Executive Plain-Language Verdict & Health Score (`0–100`)** distinguishing local router/antenna packet loss from ISP core censorship (`ISP_CORE_FILTERING_CONFIRMED`).
- **3-Way Fault Attribution Cards:** Tier 1 Gateway/Modem (`loss %`, `p50 ms`, `jitter ms`) vs Tier 2 Domestic Core (`region`-configured) vs Tier 3 International Route & DPI.
- **Domestic vs International Speedtest:** Live **1-connection & 4-connection** download benchmarks plus adaptive upload (`domestic_upload` when provided in region JSON + `speed.cloudflare.com/__up`) with embedded vector **SVG speed curve** + bandwidth gap ratio.
- **Smart Circumvention & Hiddify Stack Advisor:** Recommends working protocols (`vless-reality-xhttp`, `vless-reality-vision`, `tlshello` Fragment lengths) and dynamically selects the first reachable Bare-IP DoH (`1.1.1.1` H1/H2, `9.9.9.9` H2, `8.8.8.8`, `94.140.14.14`), flagging `Cloudflare1111H1Broken`, `FastlyAllStalled`, and `IntlSingleStreamRatio` when detected.
- **All 5 Forensic Matrices:** DNS (`53`/`TCP-53`/`5353`/`HTTPS Type 65`), Multi-Provider Encrypted DNS (incl. RFC 8484 HTTP/2 `9.9.9.9` & `1.1.1.1` H1/H2), `QUIC`/`DoQ` & Sequential `PortQuiz` (`443`/`853`/`2083`/`8443`/`51820`), Synthetic `404` SNI + Inline `HTTP 302`-in-TLS & `split_2b`/`rec_split_2`/`rec_split_5`, Fastly **6-POP `512 KB`** Full-GET Stalls (`5.5 KB`, `~41 KB`, `128 KB` & `256–512 KB`), and Cloud Provider Blackholes (`Hetzner`, `Vultr`, `Cloudflare`, `Linode`, `DigitalOcean`, `OVH`, `Azure`).
- **Offline Bilingual Switcher & Regulatory Export:** Live `فارسی / English` toggle, Cyber Forensic Dark/Light theme with embedded offline `Vazirmatn` + `JetBrains Mono` WOFF2 fonts (`~195 KB`, zero CDN), embedded Cyber-Prism SVG logo & favicon (`BrandLogoHTML()`, `BrandLogoDataURI()`, `EmbeddedFontCSS()`), fixed `390px` mobile stacked cards, 6-layer score breakdown, native `NotMeasured` Tier-1 gateway handling on mobile (suppressing `ISP_ACCESS_HOP_LOSS_DEGRADATION` when the gateway cannot be read), real `HiddifyOptions` JSON snippet keys (`remote-dns-address`, `direct-dns-address`, `block-quic`, `tls-tricks`, `mux`), `Reality SNI` pool, and `Print / Save as PDF` formatted cleanly for **195.cra.ir** evidence filing, signed with a SHA-256 report digest and attribution to **Aiden Azad (V7lthronyx)**.

### Live Forensic HTML Preview (Captured on Real MCI LAN `eth0`)

![FilterNet v2.1 Bilingual HTML Forensic Report](images/05_html_forensic_report.png)

### Direct ISP Filtering vs Clean Transit Comparison + E2E Bypass Proof

![Direct Iran MCI vs Clean Unfiltered Baseline Comparison](images/06_filtering_vs_clean_comparison.png)

![Live Multi-Path and E2E Reality Bypass Verification](images/07_live_e2e_terminal_verification.png)
