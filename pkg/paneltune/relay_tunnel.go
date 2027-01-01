package paneltune

import (
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net"
	"strings"
)

type ICMPTunnelConfig struct {
	RelayPublicIP   string `json:"relay_public_ip"`
	ExitPublicIP    string `json:"exit_public_ip"`
	TunnelRelayIP   string `json:"tunnel_relay_ip"`
	TunnelExitIP    string `json:"tunnel_exit_ip"`
	UDP2RawPort     int    `json:"udp2raw_port"`
	WireGuardPort   int    `json:"wireguard_port"`
	MTU             int    `json:"mtu"`
	SharedPassword  string `json:"shared_password,omitempty"`
	RelayPrivateKey string `json:"relay_private_key,omitempty"`
	RelayPublicKey  string `json:"relay_public_key,omitempty"`
	ExitPrivateKey  string `json:"exit_private_key,omitempty"`
	ExitPublicKey   string `json:"exit_public_key,omitempty"`
}

type ICMPTunnelBundle struct {
	Config      ICMPTunnelConfig `json:"config"`
	ExitScript  string           `json:"exit_script"`
	RelayScript string           `json:"relay_script"`
}

func generateWGKeyPair() (string, string, error) {
	priv, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return "", "", err
	}
	return base64.StdEncoding.EncodeToString(priv.Bytes()), base64.StdEncoding.EncodeToString(priv.PublicKey().Bytes()), nil
}

func isValidIPv4(s string) bool {
	ip := net.ParseIP(strings.TrimSpace(s))
	return ip != nil && ip.To4() != nil
}

func BuildICMPTunnelScripts(cfg ICMPTunnelConfig) (*ICMPTunnelBundle, error) {
	cfg.RelayPublicIP = strings.TrimSpace(cfg.RelayPublicIP)
	cfg.ExitPublicIP = strings.TrimSpace(cfg.ExitPublicIP)
	if !isValidIPv4(cfg.RelayPublicIP) {
		return nil, fmt.Errorf("invalid relay_public_ip: %q", cfg.RelayPublicIP)
	}
	if !isValidIPv4(cfg.ExitPublicIP) {
		return nil, fmt.Errorf("invalid exit_public_ip: %q", cfg.ExitPublicIP)
	}
	if strings.TrimSpace(cfg.TunnelRelayIP) == "" {
		cfg.TunnelRelayIP = "10.254.0.1"
	}
	if strings.TrimSpace(cfg.TunnelExitIP) == "" {
		cfg.TunnelExitIP = "10.254.0.2"
	}
	if !isValidIPv4(cfg.TunnelRelayIP) || !isValidIPv4(cfg.TunnelExitIP) {
		return nil, fmt.Errorf("tunnel_relay_ip and tunnel_exit_ip must be valid IPv4 addresses")
	}
	if cfg.UDP2RawPort <= 0 || cfg.UDP2RawPort > 65535 {
		cfg.UDP2RawPort = 4096
	}
	if cfg.WireGuardPort <= 0 || cfg.WireGuardPort > 65535 {
		cfg.WireGuardPort = 51820
	}
	if cfg.MTU < 576 || cfg.MTU > 1420 {
		cfg.MTU = 1320
	}
	if strings.TrimSpace(cfg.SharedPassword) == "" {
		buf := make([]byte, 24)
		if _, err := rand.Read(buf); err != nil {
			return nil, err
		}
		cfg.SharedPassword = hex.EncodeToString(buf)
	}
	if cfg.RelayPrivateKey == "" || cfg.RelayPublicKey == "" {
		priv, pub, err := generateWGKeyPair()
		if err != nil {
			return nil, err
		}
		cfg.RelayPrivateKey, cfg.RelayPublicKey = priv, pub
	}
	if cfg.ExitPrivateKey == "" || cfg.ExitPublicKey == "" {
		priv, pub, err := generateWGKeyPair()
		if err != nil {
			return nil, err
		}
		cfg.ExitPrivateKey, cfg.ExitPublicKey = priv, pub
	}

	commonInstall := []string{
		"#!/usr/bin/env bash",
		"set -euo pipefail",
		"if ! command -v wg >/dev/null 2>&1 || ! command -v iptables >/dev/null 2>&1; then",
		"  apt-get update -y && DEBIAN_FRONTEND=noninteractive apt-get install -y wireguard-tools iptables curl tar",
		"fi",
		"if [ ! -x /usr/local/bin/udp2raw ]; then",
		"  TMPD=$(mktemp -d)",
		`  trap 'rm -rf "$TMPD"' EXIT`,
		`  curl -fsSL https://github.com/wangyu-/udp2raw/releases/latest/download/udp2raw_binaries.tar.gz -o "$TMPD/udp2raw.tar.gz"`,
		`  tar -xzf "$TMPD/udp2raw.tar.gz" -C "$TMPD"`,
		`  ARCH=$(uname -m)`,
		`  if [ "$ARCH" = "aarch64" ] || [ "$ARCH" = "arm64" ]; then`,
		`    install -m 0755 "$TMPD/udp2raw_arm64" /usr/local/bin/udp2raw`,
		`  else`,
		`    install -m 0755 "$TMPD/udp2raw_amd64" /usr/local/bin/udp2raw`,
		`  fi`,
		"fi",
		"cat <<'SYSCTL' > /etc/sysctl.d/99-filternet-icmp-wg.conf",
		"net.ipv4.ip_forward = 1",
		"net.core.default_qdisc = fq",
		"net.ipv4.tcp_congestion_control = bbr",
		"net.ipv4.tcp_mtu_probing = 0",
		"net.ipv4.tcp_base_mss = 1024",
		"net.ipv4.tcp_slow_start_after_idle = 0",
		"SYSCTL",
		"sysctl --system >/dev/null 2>&1 || sysctl -p /etc/sysctl.d/99-filternet-icmp-wg.conf",
	}

	exitLines := append([]string(nil), commonInstall...)
	exitLines = append(exitLines,
		"mkdir -p /etc/wireguard",
		"cat <<'WG' > /etc/wireguard/wg0.conf",
		"[Interface]",
		fmt.Sprintf("Address = %s/30", cfg.TunnelExitIP),
		fmt.Sprintf("ListenPort = %d", cfg.WireGuardPort),
		fmt.Sprintf("MTU = %d", cfg.MTU),
		fmt.Sprintf("PrivateKey = %s", cfg.ExitPrivateKey),
		"SaveConfig = false",
		"",
		"[Peer]",
		fmt.Sprintf("PublicKey = %s", cfg.RelayPublicKey),
		fmt.Sprintf("AllowedIPs = %s/32", cfg.TunnelRelayIP),
		"WG",
		"chmod 600 /etc/wireguard/wg0.conf",
		"cat <<'UNIT' > /etc/systemd/system/filternet-icmp-carrier.service",
		"[Unit]",
		"Description=FilterNet udp2raw ICMP carrier (exit)",
		"After=network-online.target",
		"Wants=network-online.target",
		"",
		"[Service]",
		"Type=simple",
		fmt.Sprintf("ExecStart=/usr/local/bin/udp2raw -s -l 0.0.0.0:%d -r 127.0.0.1:%d --raw-mode icmp -a -k %s --cipher-mode xor --auth-mode simple", cfg.UDP2RawPort, cfg.WireGuardPort, cfg.SharedPassword),
		"Restart=always",
		"RestartSec=2",
		"",
		"[Install]",
		"WantedBy=multi-user.target",
		"UNIT",
		"cat <<'HEAL' > /usr/local/sbin/filternet-icmp-fw-heal.sh",
		"#!/usr/bin/env bash",
		"set -euo pipefail",
		fmt.Sprintf("iptables -C INPUT -s %s/32 -p icmp --icmp-type echo-request -j DROP 2>/dev/null || iptables -I INPUT 1 -s %s/32 -p icmp --icmp-type echo-request -j DROP", cfg.RelayPublicIP, cfg.RelayPublicIP),
		"iptables -C FORWARD -p tcp --tcp-flags SYN,RST SYN -j TCPMSS --clamp-mss-to-pmtu 2>/dev/null || iptables -I FORWARD 1 -p tcp --tcp-flags SYN,RST SYN -j TCPMSS --clamp-mss-to-pmtu",
		"HEAL",
		"chmod 755 /usr/local/sbin/filternet-icmp-fw-heal.sh",
		"cat <<'HSVC' > /etc/systemd/system/filternet-icmp-fw-heal.service",
		"[Unit]",
		"Description=FilterNet ICMP firewall guard (exit)",
		"",
		"[Service]",
		"Type=oneshot",
		"ExecStart=/usr/local/sbin/filternet-icmp-fw-heal.sh",
		"HSVC",
		"cat <<'HTMR' > /etc/systemd/system/filternet-icmp-fw-heal.timer",
		"[Unit]",
		"Description=FilterNet ICMP firewall guard timer",
		"",
		"[Timer]",
		"OnBootSec=15s",
		"OnUnitActiveSec=60s",
		"",
		"[Install]",
		"WantedBy=timers.target",
		"HTMR",
		"systemctl daemon-reload",
		"systemctl enable --now filternet-icmp-carrier.service",
		"systemctl enable --now wg-quick@wg0",
		"systemctl enable --now filternet-icmp-fw-heal.timer",
		"/usr/local/sbin/filternet-icmp-fw-heal.sh",
		fmt.Sprintf("echo \"EXIT_ICMP_WG_READY %s <-> %s\"", cfg.TunnelExitIP, cfg.TunnelRelayIP),
	)

	relayLines := append([]string(nil), commonInstall...)
	relayLines = append(relayLines,
		"mkdir -p /etc/wireguard",
		"cat <<'WG' > /etc/wireguard/wg0.conf",
		"[Interface]",
		fmt.Sprintf("Address = %s/30", cfg.TunnelRelayIP),
		fmt.Sprintf("MTU = %d", cfg.MTU),
		fmt.Sprintf("PrivateKey = %s", cfg.RelayPrivateKey),
		"SaveConfig = false",
		"",
		"[Peer]",
		fmt.Sprintf("PublicKey = %s", cfg.ExitPublicKey),
		fmt.Sprintf("Endpoint = 127.0.0.1:%d", cfg.UDP2RawPort),
		fmt.Sprintf("AllowedIPs = %s/32", cfg.TunnelExitIP),
		"PersistentKeepalive = 15",
		"WG",
		"chmod 600 /etc/wireguard/wg0.conf",
		"cat <<'UNIT' > /etc/systemd/system/filternet-icmp-carrier.service",
		"[Unit]",
		"Description=FilterNet udp2raw ICMP carrier (relay)",
		"After=network-online.target",
		"Wants=network-online.target",
		"",
		"[Service]",
		"Type=simple",
		fmt.Sprintf("ExecStart=/usr/local/bin/udp2raw -c -l 127.0.0.1:%d -r %s:%d --raw-mode icmp -a -k %s --cipher-mode xor --auth-mode simple", cfg.UDP2RawPort, cfg.ExitPublicIP, cfg.UDP2RawPort, cfg.SharedPassword),
		"Restart=always",
		"RestartSec=2",
		"",
		"[Install]",
		"WantedBy=multi-user.target",
		"UNIT",
		"cat <<'HEAL' > /usr/local/sbin/filternet-icmp-fw-heal.sh",
		"#!/usr/bin/env bash",
		"set -euo pipefail",
		"iptables -C FORWARD -p tcp --tcp-flags SYN,RST SYN -j TCPMSS --clamp-mss-to-pmtu 2>/dev/null || iptables -I FORWARD 1 -p tcp --tcp-flags SYN,RST SYN -j TCPMSS --clamp-mss-to-pmtu",
		fmt.Sprintf("if ! ping -c 4 -W 2 %s >/dev/null 2>&1; then", cfg.TunnelExitIP),
		"  systemctl restart filternet-icmp-carrier.service",
		"fi",
		"HEAL",
		"chmod 755 /usr/local/sbin/filternet-icmp-fw-heal.sh",
		"cat <<'HSVC' > /etc/systemd/system/filternet-icmp-fw-heal.service",
		"[Unit]",
		"Description=FilterNet ICMP carrier health guard (relay)",
		"",
		"[Service]",
		"Type=oneshot",
		"ExecStart=/usr/local/sbin/filternet-icmp-fw-heal.sh",
		"HSVC",
		"cat <<'HTMR' > /etc/systemd/system/filternet-icmp-fw-heal.timer",
		"[Unit]",
		"Description=FilterNet ICMP carrier health timer",
		"",
		"[Timer]",
		"OnBootSec=20s",
		"OnUnitActiveSec=60s",
		"",
		"[Install]",
		"WantedBy=timers.target",
		"HTMR",
		"systemctl daemon-reload",
		"systemctl enable --now filternet-icmp-carrier.service",
		"systemctl enable --now wg-quick@wg0",
		"systemctl enable --now filternet-icmp-fw-heal.timer",
		fmt.Sprintf("echo \"RELAY_ICMP_WG_READY %s <-> %s\"", cfg.TunnelRelayIP, cfg.TunnelExitIP),
	)

	return &ICMPTunnelBundle{
		Config:      cfg,
		ExitScript:  strings.Join(exitLines, "\n") + "\n",
		RelayScript: strings.Join(relayLines, "\n") + "\n",
	}, nil
}
