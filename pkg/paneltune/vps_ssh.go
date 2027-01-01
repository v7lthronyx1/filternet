package paneltune

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

type VPSTuneOptions struct {
	ApplySysctl   bool `json:"apply_sysctl"`
	ApplyPanels   bool `json:"apply_panels"`
	PinFastlyHost bool `json:"pin_fastly_host"`
	RestartPanels bool `json:"restart_panels"`
	RebindPort443 bool `json:"rebind_port_443"`
}

type SSHOptions struct {
	Host    string `json:"host"`
	User    string `json:"user"`
	Port    int    `json:"port"`
	KeyPath string `json:"key_path"`
	DryRun  bool   `json:"dry_run"`
}

func BuildVPSTuneScript(plan TunePlan, opts VPSTuneOptions) string {
	planBytes, _ := json.Marshal(plan)
	planB64 := base64.StdEncoding.EncodeToString(planBytes)
	applySysctl := "0"
	if opts.ApplySysctl {
		applySysctl = "1"
	}
	applyPanels := "0"
	if opts.ApplyPanels {
		applyPanels = "1"
	}
	pinFastly := "0"
	if opts.PinFastlyHost && plan.FastlyHealthyPOP != "" {
		pinFastly = "1"
	}
	restartPanels := "0"
	if opts.RestartPanels {
		restartPanels = "1"
	}
	rebind443 := "0"
	if opts.RebindPort443 && plan.ForcePort443 {
		rebind443 = "1"
	}

	pyPatch := `
import base64, json, os, shutil, sqlite3, sys
plan = json.loads(base64.b64decode(os.environ["FN_PLAN_B64"]).decode("utf-8"))
bdir = os.environ["FN_BACKUP_DIR"]
rebind443 = os.environ.get("FN_REBIND_443", "0") == "1"
sni = plan.get("recommended_reality_sni") or "cloudflare.com"
healthy = [x for x in (plan.get("healthy_reality_snis") or []) if x]
blocked = {x.lower() for x in (plan.get("blocked_reality_snis") or []) if x}
if sni not in healthy:
    healthy = [sni] + healthy
names = []
for x in healthy:
    if x.lower() not in blocked and x not in names:
        names.append(x)
if not names:
    names = [sni]
primary = plan.get("primary_doh") or ""

def has_global_ipv6():
    if not os.path.isfile("/proc/net/if_inet6"):
        return False
    with open("/proc/net/if_inet6", "r", encoding="utf-8") as f:
        for line in f:
            parts = line.split()
            if len(parts) >= 4 and parts[3] == "00":
                return True
    return False

ipv6_ready = bool(plan.get("prefer_ipv6_direct")) and has_global_ipv6()

def patch_xray_obj(cfg):
    changed = False
    first_rebound = False
    for inb in cfg.get("inbounds") or []:
        if str(inb.get("protocol", "")).lower() == "vless":
            if ipv6_ready and inb.get("listen") in (None, "", "0.0.0.0"):
                inb["listen"] = "::"
                changed = True
            ss = inb.get("streamSettings") or {}
            if str(ss.get("security", "")).lower() == "reality":
                rs = ss.setdefault("realitySettings", {})
                if rs.get("dest") != sni + ":443":
                    rs["dest"] = sni + ":443"
                    changed = True
                rs["serverNames"] = names
                changed = True
                if rebind443 and plan.get("force_port_443") and not first_rebound:
                    if inb.get("port") != 443:
                        inb["port"] = 443
                        changed = True
                    first_rebound = True
            so = ss.setdefault("sockopt", {})
            if plan.get("enable_tcp_fast_open") and not so.get("tcpFastOpen"):
                so["tcpFastOpen"] = True
                changed = True
            inb["streamSettings"] = ss
    if plan.get("fragment_enabled"):
        frag = {
            "tag": "fragment",
            "protocol": "freedom",
            "settings": {
                "domainStrategy": "UseIPv4",
                "fragment": {
                    "packets": plan.get("fragment_packets") or "tlshello",
                    "length": plan.get("fragment_length") or "10-20",
                    "interval": plan.get("fragment_interval") or "10-20",
                },
            },
        }
        obs = cfg.setdefault("outbounds", [])
        replaced = False
        for i, ob in enumerate(obs):
            if ob.get("tag") == "fragment":
                obs[i] = frag
                replaced = True
                break
        if not replaced:
            obs.append(frag)
        changed = True
    primary = plan.get("primary_doh") or ""
    if primary:
        dns = cfg.setdefault("dns", {})
        servers = [primary] + [x for x in (plan.get("fallback_doh") or []) if x and x != primary]
        for t in (plan.get("clean_tcp53") or []):
            if t:
                servers.append("tcp://" + t)
        dns["servers"] = servers
        changed = True
    return changed

def patch_json_file(path, label):
    if not os.path.isfile(path):
        return False
    shutil.copy2(path, os.path.join(bdir, label + ".bak.json"))
    with open(path, "r", encoding="utf-8") as f:
        cfg = json.load(f)
    if patch_xray_obj(cfg):
        with open(path, "w", encoding="utf-8") as f:
            json.dump(cfg, f, indent=2)
        print("PATCHED:" + label + ":" + path)
        return True
    return False

patch_json_file("/var/lib/marzban/xray_config.json", "marzban")
patch_json_file("/usr/local/etc/xray/config.json", "xray")

sb_path = "/etc/sing-box/config.json"
if os.path.isfile(sb_path):
    shutil.copy2(sb_path, os.path.join(bdir, "sing-box.bak.json"))
    with open(sb_path, "r", encoding="utf-8") as f:
        sb = json.load(f)
    sb_changed = False
    for inb in sb.get("inbounds") or []:
        if ipv6_ready and inb.get("listen") in (None, "", "0.0.0.0"):
            inb["listen"] = "::"
            sb_changed = True
        tlso = inb.get("tls") or {}
        real = tlso.get("reality") or {}
        if real.get("enabled"):
            tlso["server_name"] = sni
            real["handshake"] = {"server": sni, "server_port": 443}
            sb_changed = True
    for ob in sb.get("outbounds") or []:
        if ob.get("type") == "direct" and plan.get("fragment_enabled"):
            ob["tls_fragment"] = {
                "enabled": True,
                "size": plan.get("fragment_length") or "10-20",
                "sleep": plan.get("fragment_interval") or "10-20",
            }
            sb_changed = True
        if ob.get("type") in ("vless", "trojan", "vmess") and plan.get("enable_mux"):
            ob["multiplex"] = {
                "enabled": True,
                "protocol": "h2mux",
                "max_connections": int(plan.get("mux_concurrency") or 4),
                "padding": True,
            }
            sb_changed = True
        elif ob.get("type") in ("vless", "trojan", "vmess") and not plan.get("enable_mux") and plan.get("relay_carrier_mode") == "icmp-wireguard":
            mp = ob.get("multiplex")
            if isinstance(mp, dict) and mp.get("enabled"):
                mp["enabled"] = False
                sb_changed = True
    if primary:
        dns = sb.setdefault("dns", {})
        servers = [{"tag": "filternet-doh-primary", "address": primary}]
        for idx, fb in enumerate(plan.get("fallback_doh") or []):
            if fb and fb != primary:
                servers.append({"tag": "filternet-doh-fb-" + str(idx + 1), "address": fb})
        dns["servers"] = servers
        sb_changed = True
    if sb_changed:
        with open(sb_path, "w", encoding="utf-8") as f:
            json.dump(sb, f, indent=2)
        print("PATCHED:sing-box:" + sb_path)

xui_db = "/etc/x-ui/x-ui.db"
if os.path.isfile(xui_db):
    shutil.copy2(xui_db, os.path.join(bdir, "x-ui.db.bak"))
    conn = sqlite3.connect(xui_db)
    cur = conn.cursor()
    touched = False
    for row_id, proto, stream_raw in cur.execute("SELECT id, protocol, stream_settings FROM inbounds").fetchall():
        if str(proto).lower() == "vless" and stream_raw:
            ss = json.loads(stream_raw)
            if str(ss.get("security", "")).lower() == "reality":
                rs = ss.setdefault("realitySettings", {})
                rs["dest"] = sni + ":443"
                rs["serverNames"] = names
                so = ss.setdefault("sockopt", {})
                if plan.get("enable_tcp_fast_open"):
                    so["tcpFastOpen"] = True
                cur.execute("UPDATE inbounds SET stream_settings=? WHERE id=?", (json.dumps(ss, indent=2), row_id))
                touched = True
    tpl_row = cur.execute("SELECT id, value FROM settings WHERE key='xrayTemplateConfig'").fetchone()
    if tpl_row and tpl_row[1]:
        cfg = json.loads(tpl_row[1])
        if patch_xray_obj(cfg):
            cur.execute("UPDATE settings SET value=? WHERE id=?", (json.dumps(cfg, indent=2), tpl_row[0]))
            touched = True
    if touched:
        conn.commit()
        print("PATCHED:3x-ui:" + xui_db)
    conn.close()
`

	sb := []string{
		"#!/usr/bin/env bash",
		"set -euo pipefail",
		fmt.Sprintf("FN_PLAN_B64=%q", planB64),
		fmt.Sprintf("FN_APPLY_SYSCTL=%q", applySysctl),
		fmt.Sprintf("FN_APPLY_PANELS=%q", applyPanels),
		fmt.Sprintf("FN_PIN_FASTLY=%q", pinFastly),
		fmt.Sprintf("FN_RESTART_PANELS=%q", restartPanels),
		fmt.Sprintf("FN_REBIND_443=%q", rebind443),
		fmt.Sprintf("FN_FASTLY_IP=%q", plan.FastlyHealthyPOP),
		`FN_BACKUP_DIR="/var/backups/filternet-$(date -u +%Y%m%d-%H%M%S)"`,
		`export FN_PLAN_B64 FN_BACKUP_DIR FN_REBIND_443`,
		`mkdir -p "$FN_BACKUP_DIR"`,
		`echo "FilterNet Backup Dir: $FN_BACKUP_DIR"`,
		`if [ "$FN_APPLY_SYSCTL" = "1" ]; then`,
		`  sed -i 's/^[[:space:]]*net\.ipv4\.tcp_mtu_probing[[:space:]]*=[[:space:]]*1/net.ipv4.tcp_mtu_probing = 0/g' /etc/sysctl.d/*.conf 2>/dev/null || true`,
		`  cat <<'SYSCTL' > /etc/sysctl.d/99-filternet-v3.conf`,
		`net.core.default_qdisc = fq`,
		`net.ipv4.tcp_congestion_control = bbr`,
		`net.ipv4.tcp_fastopen = 3`,
		`net.ipv4.tcp_mtu_probing = 0`,
		`net.ipv4.tcp_base_mss = 1024`,
		`net.ipv4.tcp_slow_start_after_idle = 0`,
		`net.core.rmem_max = 33554432`,
		`net.core.wmem_max = 33554432`,
		`SYSCTL`,
		`  sysctl --system >/dev/null 2>&1 || sysctl -p /etc/sysctl.d/99-filternet-v3.conf`,
		`  echo "SYSCTL: BBR + fq + TCP Fast Open + tcp_mtu_probing=0 applied"`,
		`fi`,
		`if [ "$FN_PIN_FASTLY" = "1" ] && [ -n "$FN_FASTLY_IP" ]; then`,
		`  cp /etc/hosts "$FN_BACKUP_DIR/hosts.bak"`,
		`  sed -i '/filternet-fastly-pin/d' /etc/hosts`,
		`  printf "%s deb.debian.org files.pythonhosted.org pypi.org filternet-fastly-pin.invalid\n" "$FN_FASTLY_IP" >> /etc/hosts`,
		`  echo "HOSTS: pinned Fastly POP $FN_FASTLY_IP"`,
		`fi`,
		`if [ "$FN_APPLY_PANELS" = "1" ]; then`,
		`  if [ -d /opt/hiddify-manager/hiddify-panel ]; then`,
		`    cd /opt/hiddify-manager/hiddify-panel`,
		fmt.Sprintf("    python3 -m hiddifypanel set-setting -k tls_fragment_enable -v %t || true", plan.FragmentEnabled),
		fmt.Sprintf("    python3 -m hiddifypanel set-setting -k tls_fragment_size -v %s || true", nonEmptyStr(plan.FragmentLength, "10-20")),
		fmt.Sprintf("    python3 -m hiddifypanel set-setting -k tls_fragment_sleep -v %s || true", nonEmptyStr(plan.FragmentInterval, "10-20")),
		fmt.Sprintf("    python3 -m hiddifypanel set-setting -k mux_enable -v %t || true", plan.EnableMux),
		`    if [ "$FN_RESTART_PANELS" = "1" ]; then`,
		`      if command -v hiddify >/dev/null 2>&1; then hiddify apply || true; elif [ -x /opt/hiddify-manager/apply_configs.sh ]; then /opt/hiddify-manager/apply_configs.sh || true; fi`,
		`    fi`,
		`    echo "PATCHED:hiddify-manager"`,
		`  fi`,
		`  python3 - <<'PYEOF'` + pyPatch + `PYEOF`,
		`  if [ "$FN_RESTART_PANELS" = "1" ]; then`,
		`    if command -v marzban >/dev/null 2>&1; then marzban restart || true; fi`,
		`    if systemctl is-active --quiet x-ui; then systemctl restart x-ui || true; fi`,
		`    if systemctl is-active --quiet xray; then systemctl restart xray || true; fi`,
		`    if systemctl is-active --quiet sing-box; then systemctl restart sing-box || true; fi`,
		`  fi`,
		`fi`,
		`echo "FilterNet VPS Auto-Tune completed. Backup: $FN_BACKUP_DIR"`,
	}
	return strings.Join(sb, "\n") + "\n"
}

func RunVPSTuneOverSSH(ctx context.Context, opts SSHOptions, script string) (string, error) {
	host := strings.TrimSpace(opts.Host)
	if host == "" {
		return "", fmt.Errorf("SSH host is required")
	}
	user := nonEmptyStr(opts.User, "root")
	port := opts.Port
	if port <= 0 {
		port = 22
	}
	args := []string{
		"-o", "BatchMode=yes",
		"-o", "ConnectTimeout=12",
		"-o", "StrictHostKeyChecking=accept-new",
		"-p", strconv.Itoa(port),
	}
	if strings.TrimSpace(opts.KeyPath) != "" {
		args = append(args, "-i", strings.TrimSpace(opts.KeyPath))
	}
	remote := user + "@" + host
	if opts.DryRun {
		args = append(args, remote, "uname -a && ls -d /opt/hiddify-manager /var/lib/marzban /etc/x-ui /usr/local/etc/xray /etc/sing-box 2>/dev/null || true")
		cmd := exec.CommandContext(ctx, "ssh", args...)
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	args = append(args, remote, "bash -s")
	cmd := exec.CommandContext(ctx, "ssh", args...)
	cmd.Stdin = strings.NewReader(script)
	out, err := cmd.CombinedOutput()
	return string(out), err
}
