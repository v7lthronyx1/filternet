# Contributing

Pull requests, bug reports, and multi-ISP probe results are welcome at [github.com/v7lthronyx1/filternet](https://github.com/v7lthronyx1/filternet).

## Testing Locally

Run the offline Python and Go test suites (zero external dependencies):
```bash
python -m unittest discover -s tests -v
go vet ./pkg/... ./cmd/...
go test -race -p 1 ./pkg/... ./cmd/...
bash scripts/build-desktop.sh dist
```

## Guidelines

1. Keep `filternet/` pure Python 3.9+ standard library (`dependencies = []` in `pyproject.toml`) and keep `go.mod` free of external Go dependencies (`CGO_ENABLED=0`).
2. Do not add code comments in `pkg/`, `cmd/`, `filternet/`, `scripts/`, `configs/`, `tests/`, `install.sh` (line-1 shebang allowed), or `install.ps1` — enforced by `TestNoCommentsInGoCode` and `test_no_comments_in_code_or_configs`.
3. Do not hardcode country-specific `.ir` or sanctioned provider domains in Go files (`TestNoSanctionedDomainsInGoCode`); use dynamic `regions/<region>.json` files instead.
4. Never commit real WireGuard `PrivateKey` values, `*.conf` profiles, `*.ovpn` files, `*.pcapng` captures, `cache.json`, `dist/` binaries, local LAN/gateway IPs, or subscriber public IPs.
5. Keep cross-platform paths and commands OS-aware via `filternet.net_os.get_os()` and Go `runtime.GOOS`.
6. Document any new ISP probe findings with exact target IP, port, protocol, and observed error/outcome.
