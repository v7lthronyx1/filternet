import base64
import hashlib
import hmac
import io
import json
import pathlib
import socket
import struct
import tempfile
import tokenize
import unittest
from contextlib import redirect_stdout
from unittest.mock import patch
from filternet import APP_NAME, AUTHOR, BRAND, REPO_URL, __version__
from filternet.cli import _redact_report_copy, build_parser, main, summarize_findings
from filternet.config_gen import (
    PROTOCOL_ORDER,
    allocate_ports,
    build_user_bundle,
    create_deployment_state,
    export_bundle_to_dir,
)
from filternet.crypto_pure import (
    derive_reality_public,
    generate_reality_keypair,
    generate_ss2022_psk,
    generate_wireguard_keypair,
    x25519,
    x25519_base,
)
from filternet.dns_raw import build_dns_query, classify_dns_verdict, encode_dns_name, parse_dns_reply
from filternet.dpi import _aes128_gcm_seal, _build_quic_initial_packet, _hkdf_expand_label, build_client_hello, classify_tls_bytes
from filternet.fastly import pick_healthy_mirrors
from filternet.hosts_mgr import apply_pins, read_managed_pins, revert_pins
from filternet.net_os import redact_ip
from filternet.qr import encode_qr_matrix, render_qr_ascii
from filternet.server_mgr import (
    add_users,
    deploy_vps,
    export_users,
    list_users,
    remove_user,
    server_status,
    uninstall_server,
)
from filternet.vps_audit import classify_vps_provider, inspect_vps, is_clean_sni_name
from filternet.wg_conf import prepare_wg_config

REPO_ROOT = pathlib.Path(__file__).resolve().parent.parent


class TestFilterNetOffline(unittest.TestCase):
    def test_brand_metadata(self):
        self.assertEqual(APP_NAME, "FilterNet")
        self.assertEqual(BRAND, "V7lthronyx")
        self.assertEqual(AUTHOR, "Aiden Azad")
        self.assertEqual(__version__, "3.0.0")
        self.assertIn("v7lthronyx1/filternet", REPO_URL)

    def test_no_comments_in_code_or_configs(self):
        targets = []
        for folder in ("filternet", "scripts", "configs", "tests"):
            base = REPO_ROOT / folder
            if base.exists():
                targets.extend(sorted(p for p in base.rglob("*") if p.is_file() and "__pycache__" not in p.parts))
        for root_file in ("install.sh", "install.ps1"):
            rp = REPO_ROOT / root_file
            if rp.exists():
                targets.append(rp)
        for p in targets:
            if p.suffix == ".py":
                with p.open("rb") as f:
                    toks = [t for t in tokenize.tokenize(f.readline) if t.type == tokenize.COMMENT and t.start[0] > 1]
                    self.assertEqual(toks, [], f"Comment found in {p}: {toks}")
            else:
                for idx, line in enumerate(p.read_text(encoding="utf-8").splitlines(), 1):
                    if idx == 1 and line.startswith("#!"):
                        continue
                    self.assertFalse(line.lstrip().startswith("#"), f"Comment found in {p}:{idx}: {line}")

    def test_net_os_redact_ip(self):
        self.assertEqual(redact_ip("203.0.113.45"), "203.0.x.x")
        self.assertEqual(redact_ip("192.168.1.50"), "192.168.x.x")
        self.assertEqual(redact_ip("127.0.0.1"), "127.0.0.1")
        masked = _redact_report_copy({"source_ip": "203.0.113.45", "gateway": {"target": "192.168.1.1"}, "root_cause": {"gateway": {"target": "192.168.1.1"}}})
        self.assertEqual(masked["source_ip"], "203.0.x.x")
        self.assertEqual(masked["gateway"]["target"], "192.168.x.x")
        self.assertEqual(masked["root_cause"]["gateway"]["target"], "192.168.x.x")

    def test_dns_wire_roundtrip_and_verdict(self):
        q = build_dns_query("example.com", rtype_code=1, txid=0x1234)
        self.assertEqual(q[:2], b"\x12\x34")
        qname = encode_dns_name("example.com")
        header = struct.pack("!HHHHHH", 0x1234, 0x8180, 1, 2, 0, 0)
        question = qname + struct.pack("!HH", 1, 1)
        ans_a = b"\xc0\x0c" + struct.pack("!HHIH", 1, 1, 120, 4) + socket.inet_aton("10.10.34.36")
        ans_https = b"\xc0\x0c" + struct.pack("!HHIH", 65, 1, 120, 3) + b"\x00\x01\x00"
        parsed = parse_dns_reply(header + question + ans_a + ans_https)
        self.assertTrue(parsed["ok"])
        self.assertEqual(parsed["ips"], ["10.10.34.36"])
        self.assertEqual(parsed["https_rr"], 1)
        self.assertTrue(classify_dns_verdict(parsed).startswith("SINKHOLE"))

        safe = {"ok": True, "ips": ["216.239.38.120"]}
        self.assertTrue(classify_dns_verdict(safe).startswith("FORCED_SAFESEARCH"))
        priv = {"ok": True, "ips": ["10.110.10.1"]}
        self.assertTrue(classify_dns_verdict(priv).startswith("PRIVATE_HIJACK"))
        clean = {"ok": True, "ips": ["104.16.132.229"]}
        self.assertEqual(classify_dns_verdict(clean), "OK (104.16.132.229)")

    def test_client_hello_and_tls_classifier(self):
        ch_norm = build_client_hello("x.com")
        self.assertEqual(ch_norm[0], 0x01)
        self.assertIn(b"x.com", ch_norm)

        ch_ech = build_client_hello("x.com", grease_ech=True)
        self.assertIn(b"\xfe\x0d", ch_ech)

        ch_pad = build_client_hello("x.com", pad_to=1800)
        self.assertGreaterEqual(len(ch_pad), 1750)

        self.assertEqual(classify_tls_bytes(b""), "EOF_CLOSE")
        self.assertEqual(classify_tls_bytes(b"\x16\x03\x03\x00\x05\x02\x00"), "TLS_SERVER_HELLO")
        self.assertEqual(classify_tls_bytes(b"\x15\x03\x03\x00\x02\x02\x32"), "TLS_ALERT_2_50")
        self.assertEqual(classify_tls_bytes(b"HTTP/1.1 403 Forbidden\r\n"), "RAW_HTTP_HTTP/1.1 403 Forbidden")

    def test_quic_initial_packet_and_crypto(self):
        dcid = bytes.fromhex("8394c8f03e515708")
        salt = bytes.fromhex("38762cf7f55934b34d179ae6a4c80cadccbb7f0a")
        init_sec = hmac.new(salt, dcid, hashlib.sha256).digest()
        csec = _hkdf_expand_label(init_sec, b"client in", 32)
        self.assertEqual(_hkdf_expand_label(csec, b"quic key", 16).hex(), "1f369613dd76d5467730efcbe3b1a22d")
        self.assertEqual(_hkdf_expand_label(csec, b"quic iv", 12).hex(), "fa044b2f42a3fd3b46fb255c")
        self.assertEqual(_hkdf_expand_label(csec, b"quic hp", 16).hex(), "9f50449e04a0e810283a1e9933adedd2")

        k = bytes.fromhex("feffe9928665731c6d6a8f9467308308")
        iv = bytes.fromhex("cafebabefacedbaddecaf888")
        pt = bytes.fromhex("d9313225f88406e5a55909c5aff5269a86a7a9531534f7da2e4c303d8a318a721c3c0c95956809532fcf0e2449a6b525b16aedf5aa0de657ba637b391aafd255")
        ct_tag = _aes128_gcm_seal(k, iv, b"", pt)
        self.assertEqual(ct_tag[-16:].hex(), "4d5c2af327cd64a62cf35abd2ba6fab4")

        pkt = _build_quic_initial_packet("cloudflare.com", alpn=b"h3")
        self.assertGreaterEqual(len(pkt), 1200)

    def test_fastly_41kb_stall_detection(self):
        def fake_full(ip, **_kwargs):
            if ip in ("151.101.130.132", "146.75.118.132"):
                return {"rc": 28, "http_code": 200, "bytes": 41200, "mbps": 0.4, "stalled": True, "stall_stage": "mid_41kb", "err": "stalled"}
            return {"rc": 0, "http_code": 200, "bytes": 327680, "mbps": 12.0, "stalled": False, "stall_stage": "ok", "err": None}

        with patch("filternet.fastly.probe_fastly_debian_full", side_effect=fake_full), patch(
            "filternet.fastly.http_fetch_pinned",
            return_value={"ok": True, "http_code": 200, "bytes": 1000, "mbps": 5.0, "err": None},
        ):
            res = pick_healthy_mirrors()
            self.assertIsNotNone(res)
            self.assertEqual(res["deb.debian.org"], "151.101.18.132")

    def test_wg_conf_prepare(self):
        raw = (
            "[Interface]\n"
            "PrivateKey = PRIVKEY123\n"
            "Address = 10.14.0.2/16\n"
            "DNS = 162.252.172.57\n\n"
            "[Peer]\n"
            "PublicKey = PUBKEY456\n"
            "AllowedIPs = 0.0.0.0/0\n"
            "Endpoint = de-fra.example.net:51820\n"
        )
        res = prepare_wg_config(raw, mtu=1280, keepalive=25, drop_dns=True, resolve_fn=lambda _h: ["89.187.187.73"])
        out = res["text"]
        self.assertNotIn("162.252.172.57", out)
        self.assertIn("MTU = 1280", out)
        self.assertIn("PersistentKeepalive = 25", out)
        self.assertIn("Endpoint = 89.187.187.73:51820", out)
        self.assertIn("PrivateKey = PRIVKEY123", out)

    def test_hosts_mgr_apply_and_revert(self):
        with tempfile.TemporaryDirectory() as td:
            hosts_file = pathlib.Path(td) / "hosts"
            apt_file = pathlib.Path(td) / "99-filternet-ipv4"
            hosts_file.write_text("127.0.0.1 localhost\n151.101.18.132 deb.debian.org\n", encoding="utf-8")

            apply_pins(
                {"deb.debian.org": "146.75.118.132", "pypi.org": "151.101.0.223"},
                hosts_path=hosts_file,
                install_apt_ipv4=True,
                apt_conf_path=apt_file,
            )
            self.assertTrue((pathlib.Path(td) / "hosts.filternet.bak").exists())
            pins = read_managed_pins(hosts_path=hosts_file)
            self.assertEqual(pins, [("deb.debian.org", "146.75.118.132"), ("pypi.org", "151.101.0.223")])
            self.assertIn("127.0.0.1 localhost", hosts_file.read_text(encoding="utf-8"))

            revert_pins(hosts_path=hosts_file, apt_conf_path=apt_file)
            self.assertEqual(read_managed_pins(hosts_path=hosts_file), [])
            self.assertIn("127.0.0.1 localhost", hosts_file.read_text(encoding="utf-8"))

    def test_x25519_rfc7748_and_keys(self):
        a_priv = bytes.fromhex("77076d0a7318a57d3c16c17251b26645df4c2f87ebc0992ab177fba51db92c2a")
        a_pub = x25519_base(a_priv)
        self.assertEqual(a_pub.hex(), "8520f0098930a754748b7ddcb43ef75a0dbf3a0d26381af4eba4a98eaa9b4e6a")
        b_priv = bytes.fromhex("5dab087e624a8a4b79e17f8b83800ee66f3bb1292618b6fd1c2f8b27ff88e0eb")
        b_pub = x25519_base(b_priv)
        self.assertEqual(b_pub.hex(), "de9edb7d7b7dc1b4d35b61c2ece435373f8343c85b78674dadfc7e146f882b4f")
        self.assertEqual(x25519(a_priv, b_pub).hex(), "4a5d9d5ba4ce2de1728e3bf480350f25e07e21c947d19e3376f09b3c1e161742")

        kp = generate_reality_keypair()
        self.assertEqual(derive_reality_public(kp["private_key"]), kp["public_key"])
        wg = generate_wireguard_keypair()
        self.assertEqual(len(wg["public_key"]), 44)
        self.assertTrue(wg["public_key"].endswith("="))
        self.assertEqual(len(base64.b64decode(generate_ss2022_psk("2022-blake3-aes-128-gcm"))), 16)
        self.assertEqual(len(base64.b64decode(generate_ss2022_psk("2022-blake3-aes-256-gcm"))), 32)

    def test_qr_encoder_and_renderer(self):
        m = encode_qr_matrix("vless://00000000-0000-4000-8000-000000000000@198.51.100.10:443?security=reality&sni=www.microsoft.com&pbk=abc123&sid=01234567#V7-user1")
        n = len(m)
        self.assertGreaterEqual(n, 33)
        self.assertEqual(len(m[0]), n)
        for r in range(7):
            for c in range(7):
                expected = 1 if (r in (0, 6) or c in (0, 6) or (2 <= r <= 4 and 2 <= c <= 4)) else 0
                self.assertEqual(m[r][c], expected)
        self.assertEqual(m[n - 8][8], 1)
        ascii_qr = render_qr_ascii(m, invert=True, ansi=False)
        self.assertIn("\u2588", ascii_qr)

    def test_vps_audit_classification_and_sni(self):
        self.assertFalse(is_clean_sni_name("x.com"))
        self.assertFalse(is_clean_sni_name("sub.wikipedia.org"))
        self.assertFalse(is_clean_sni_name("my-app.pages.dev"))
        self.assertFalse(is_clean_sni_name("example.ir"))
        self.assertTrue(is_clean_sni_name("speed.cloudflare.com"))
        from filternet.vps_audit import IRAN_FILTERING_PROFILES
        self.assertIn("iran-adsl-tci", IRAN_FILTERING_PROFILES)
        do_risk = classify_vps_provider("DigitalOcean, LLC")
        self.assertEqual(do_risk["risk"], "high")
        self.assertEqual(do_risk["recommended_profile"], "iran-cdn-rescue")
        vu_risk = classify_vps_provider("The Constant Company (Vultr)")
        self.assertEqual(vu_risk["risk"], "low")
        aud = inspect_vps(public_ip="198.51.100.20", provider="DigitalOcean", scan_snis=False, lookup_asn=False, check_ports=False)
        self.assertEqual(aud["recommended_profile"], "iran-cdn-rescue")
        self.assertTrue(aud["warnings"])

    def test_config_gen_all_11_protocols_and_multiuser(self):
        state = create_deployment_state(
            server_ip="198.51.100.50",
            domain="cdn.example.net",
            sni="www.microsoft.com",
            protocols="all",
            profile="iran-strict-2026",
            users=["ali", "sara", "reza"],
        )
        self.assertEqual(state["protocols"], list(PROTOCOL_ORDER))
        self.assertEqual(len(state["users"]), 3)
        ports = allocate_ports(PROTOCOL_ORDER)
        self.assertEqual(len(ports), 11)
        self.assertEqual(ports["vless-reality-vision"], 443)
        self.assertEqual(ports["hysteria2"], 443)

        b = build_user_bundle(state, state["users"][0])
        self.assertEqual(len(b["uris"]), 11)
        self.assertTrue(b["uris"]["vless-reality-vision"].startswith("vless://"))
        self.assertTrue(b["uris"]["vmess-ws"].startswith("vmess://"))
        self.assertTrue(b["uris"]["trojan-tls"].startswith("trojan://"))
        self.assertTrue(b["uris"]["ss2022"].startswith("ss://"))
        self.assertTrue(b["uris"]["hysteria2"].startswith("hy2://"))
        self.assertTrue(b["uris"]["tuic"].startswith("tuic://"))
        self.assertTrue(b["uris"]["wireguard"].startswith("wireguard://"))
        self.assertEqual(b["xray_json"]["dns"]["servers"][0], "https://1.1.1.1/dns-query")
        self.assertEqual(b["xray_json"]["outbounds"][0]["streamSettings"]["sockopt"]["dialerProxy"], "fragment")
        self.assertIn("geosite:ir", json.dumps(b["xray_json"]))
        self.assertIsNotNone(b["singbox_json"])
        self.assertIsNotNone(b["clash_meta_yaml"])
        self.assertIn("DOMAIN-SUFFIX,ir,DIRECT", b["clash_meta_yaml"])
        self.assertIn("PersistentKeepalive = 25", b["wireguard_conf"])

        with tempfile.TemporaryDirectory() as td:
            written = export_bundle_to_dir(state, td)
            self.assertTrue(any(p.endswith("state.json") for p in written))
            self.assertTrue((pathlib.Path(td) / "server" / "xray" / "config.json").exists())
            self.assertTrue((pathlib.Path(td) / "clients" / "sara" / "xray-client.json").exists())

    def test_server_mgr_dry_run_lifecycle(self):
        with tempfile.TemporaryDirectory() as td:
            res = deploy_vps(
                server_ip="203.0.113.42",
                sni="speed.cloudflare.com",
                protocols="vless-reality-vision,hysteria2,wireguard",
                count=2,
                prefix="member",
                state_dir=td,
                dry_run=True,
            )
            self.assertTrue(res["dry_run"])
            self.assertEqual(len(res["state"]["users"]), 2)
            self.assertTrue((pathlib.Path(td) / "systemd" / "filternet-xray.service").exists())

            added = add_users(usernames=["nima", "hana"], state_dir=td, dry_run=True)
            self.assertEqual(added["added"], ["nima", "hana"])

            listed = list_users(state_dir=td)
            self.assertEqual(listed["users"], ["member1", "member2", "nima", "hana"])

            rem = remove_user("member2", state_dir=td, dry_run=True)
            self.assertTrue(rem["removed"])
            self.assertEqual(list_users(state_dir=td)["users"], ["member1", "nima", "hana"])

            exported = export_users(username="nima", state_dir=td)
            self.assertEqual(len(exported), 1)
            self.assertIn("vless-reality-vision", exported[0]["uris"])

            st = server_status(state_dir=td)
            self.assertTrue(st["deployed"])
            self.assertEqual(st["user_count"], 3)

            un = uninstall_server(state_dir=td, dry_run=True)
            self.assertTrue(un["uninstalled"])

    def test_cli_gen_server_and_dns_targets(self):
        parser = build_parser()
        args = parser.parse_args(["probe", "--quick", "--json", "--redact"])
        self.assertEqual(args.cmd, "probe")
        self.assertTrue(args.quick)
        self.assertTrue(args.json)
        self.assertTrue(args.redact)

        with tempfile.TemporaryDirectory() as td:
            out_toml = pathlib.Path(td) / "dnscrypt.toml"
            rc = main(["dns-config", "--target", "crossplatform", "-o", str(out_toml)])
            self.assertEqual(rc, 0)
            txt = out_toml.read_text(encoding="utf-8")
            self.assertIn("127.0.0.1:53", txt)
            self.assertIn("sdns://", txt)

            out_mob = pathlib.Path(td) / "doh.mobileconfig"
            self.assertEqual(main(["dns-config", "--target", "apple", "-o", str(out_mob)]), 0)
            self.assertIn("https://1.1.1.1/dns-query", out_mob.read_text(encoding="utf-8"))

            gen_dir = pathlib.Path(td) / "genout"
            buf = io.StringIO()
            with redirect_stdout(buf):
                rc_g = main(["gen", "--ip", "198.51.100.77", "--protocols", "vless-reality-vision,wireguard", "--count", "2", "-o", str(gen_dir), "--redact"])
            self.assertEqual(rc_g, 0)
            self.assertIn("198.51.x.x", buf.getvalue())
            self.assertNotIn("198.51.100.77", buf.getvalue())
            self.assertTrue((gen_dir / "all-uris.txt").exists())

            buf_a = io.StringIO()
            with redirect_stdout(buf_a):
                rc_a = main(["server", "audit", "--ip", "198.51.100.77", "--provider", "Vultr", "--no-sni-scan", "--json"])
            self.assertEqual(rc_a, 0)
            self.assertEqual(json.loads(buf_a.getvalue())["provider_risk"]["risk"], "low")

    def test_plain_language_summary_findings(self):
        doc_bad = {
            "udp53_8844_probe": {"ok": True, "ips": ["10.10.34.36"]},
            "doh_ip_1111": {"ok": True},
            "doh_domain_cf": {"ok": False},
            "fastly": {
                "151.101.18.132_20k": {"bytes": 5552},
                "146.75.118.132_20k": {"bytes": 20480},
                "151.101.130.132_full": {"bytes": 41200, "stalled": True},
                "146.75.118.132_full": {"rc": 0, "bytes": 280000, "stalled": False},
            },
            "pmtu_1500_ok": True,
        }
        tips = summarize_findings(doc_rep=doc_bad)
        joined = " ".join(tips)
        self.assertIn("dns-config", joined)
        self.assertIn("hosts-pin apply", joined)

        probe_rec = {
            "root_cause": {"verdict": "ISP_CORE_FILTERING_CONFIRMED"},
            "dns": {
                "udp53_8844_x": {"ok": True, "ips": ["10.10.34.35"]},
                "tcp53_1111_x": {"ok": True, "ips": ["104.244.42.129"]},
            },
            "protocols": {
                "portquiz_443": {"ok": True},
                "portquiz_8443": {"ok": False},
                "portquiz_2083": {"ok": False},
                "doh_ip_1111": {"ok": True},
                "doh_domain_cf": {"ok": False},
                "quic_cf_443": {"ok": False},
                "doq_adguard_853": {"ok": False},
            },
            "dpi": {
                "x_normal": {"ok": False, "outcome": "RAW_HTTP_HTTP/1.1 302 found"},
                "x_split_2b": {"ok": False},
                "x_rec_split_2": {"ok": True},
                "synthetic_hetzner_404": {"ok": False},
                "synthetic_hetzner_ctrl": {"ok": True},
            },
            "fastly": {
                "151.101.18.132_20k": {"bytes": 20480},
                "146.75.118.132_20k": {"bytes": 20480},
            },
        }
        probe_tips = " ".join(summarize_findings(probe_rep=probe_rec))
        self.assertIn("rec_split_2", probe_tips)
        self.assertIn("keyword filtering", probe_tips)
        self.assertIn("QUIC/DoQ", probe_tips)
        self.assertIn("ISP core filtering", probe_tips)
        self.assertIn("HTTP 302", probe_tips)
        self.assertIn("TCP/53", probe_tips)
        self.assertIn("8443/2083/51820", probe_tips)

        v6_collapse = {
            "udp53_8844_probe": {"ok": True, "ips": ["10.10.34.36"]},
            "doh_ip_1111": {"ok": False},
            "doh_ip_9999": {"ok": True},
            "doh_ip_8888": {"ok": True},
            "doh_domain_cf": {"ok": False},
            "fastly": {
                "151.101.18.132_full": {"bytes": 0, "stalled": True},
                "151.101.130.132_full": {"bytes": 0, "stalled": True},
                "151.101.66.132_full": {"bytes": 6337, "stalled": True},
                "146.75.118.132_full": {"bytes": 245618, "stalled": True},
                "151.101.2.132_full": {"bytes": 111039, "stalled": True},
                "151.101.194.132_full": {"bytes": 321457, "stalled": True},
            },
            "pmtu_1500_ok": True,
        }
        v6_tips = " ".join(summarize_findings(doc_rep=v6_collapse))
        self.assertIn("All 6 tested Fastly POPs stalled", v6_tips)
        self.assertIn("9.9.9.9", v6_tips)
        self.assertNotIn("healthy POP: .", v6_tips)

    def test_irancell_aggressive_dpi_modes_and_antifrag(self):
        from filternet.dpi import build_client_hello, mixed_case_sni
        self.assertEqual(mixed_case_sni("x.com"), "X.CoM")
        padded = build_client_hello("x.com", pad_before_sni=3500)
        self.assertGreaterEqual(padded.find(b"x.com"), 3500)
        irancell_probe = {
            "root_cause": {"verdict": "ISP_CORE_FILTERING_CONFIRMED"},
            "dns": {
                "udp53_8844_x": {"ok": True, "ips": ["10.10.34.35"]},
                "tcp53_1111_x": {"ok": True, "ips": ["172.66.0.227"]},
            },
            "protocols": {
                "portquiz_443": {"ok": True},
                "doh_ip_1111": {"ok": False},
                "doh_domain_cf": {"ok": False},
                "quic_cf_443": {"ok": False},
                "doq_adguard_853": {"ok": False},
            },
            "dpi": {
                "cloudflare_tls": {"ok": True, "outcome": "TLS_SERVER_HELLO"},
                "cf_clean_rec_split_2": {"ok": False, "outcome": "TCP_RST_INJECTED"},
                "x_normal": {"ok": False, "outcome": "RAW_HTTP_HTTP/1.1 302 found"},
                "x_split_2b": {"ok": True, "outcome": "TLS_SERVER_HELLO"},
                "x_split_5b": {"ok": True, "outcome": "TLS_SERVER_HELLO"},
                "x_rec_hdr_split": {"ok": True, "outcome": "TLS_SERVER_HELLO"},
                "x_rec_split_2": {"ok": False, "outcome": "TCP_RST_INJECTED"},
                "x_sni_mixed_case": {"ok": True, "outcome": "TLS_SERVER_HELLO"},
                "synthetic_hetzner_404": {"ok": False, "outcome": "RAW_HTTP_HTTP/1.1 302 found"},
                "synthetic_hetzner_ctrl": {"ok": True, "outcome": "TLS_SERVER_HELLO"},
            },
            "fastly": {
                "146.75.118.132_full": {"bytes": 0, "stalled": True},
                "151.101.2.132_full": {"bytes": 524288, "stalled": False},
            },
        }
        tips = " ".join(summarize_findings(probe_rep=irancell_probe))
        self.assertIn("Anti-Fragmentation RST trap", tips)
        self.assertIn("tlshello,1-5,5-15", tips)
        self.assertIn("Case-sensitive SNI filter", tips)

    def test_v26_sni_end_shift_hdr_mid_sni_and_diff(self):
        from filternet.dpi import build_client_hello
        hs_end = build_client_hello("x.com", pad_before_sni=512, sni_at_end=True)
        idx_sni = hs_end.find(b"x.com")
        idx_ks = hs_end.find(b"\x00\x33")
        self.assertGreater(idx_sni, 500)
        self.assertGreater(idx_sni, idx_ks)
        with tempfile.TemporaryDirectory() as td:
            p1 = pathlib.Path(td) / "old.json"
            p2 = pathlib.Path(td) / "new.json"
            p1.write_text(json.dumps({
                "report_id": "FN-OLD",
                "summary": {
                    "root_cause_verdict": "CLEAN_UNFILTERED_CONNECTION",
                    "health_score": 100,
                    "dpi_profile": "CLEAN_PATH",
                    "dpi_fingerprint": [],
                    "working_evasions": ["rec_split_2"],
                    "fastly_stalled_count": 0,
                    "cloud_blocked_count": 0,
                },
                "speedtest": {"domestic": {"download_mbps": 50.0}, "international": {"download_mbps": 45.0}},
            }), encoding="utf-8")
            p2.write_text(json.dumps({
                "report_id": "FN-NEW",
                "summary": {
                    "root_cause_verdict": "ISP_CORE_FILTERING_CONFIRMED",
                    "health_score": 25,
                    "dpi_profile": "ANTI_FRAG_RST_GUARD",
                    "dpi_fingerprint": ["ANTI_FRAG_RST_TRAP_ON_CDN"],
                    "working_evasions": ["hdr_mid_sni"],
                    "fastly_stalled_count": 4,
                    "cloud_blocked_count": 2,
                },
                "speedtest": {"domestic": {"download_mbps": 48.0}, "international": {"download_mbps": 12.0}},
            }), encoding="utf-8")
            buf = io.StringIO()
            with redirect_stdout(buf):
                rc = main(["diff", str(p1), str(p2)])
            out = buf.getvalue()
            self.assertEqual(rc, 0)
            self.assertIn("100 -> 25 (-75)", out)
            self.assertIn("ANTI_FRAG_RST_TRAP_ON_CDN", out)
            self.assertIn("hdr_mid_sni", out)


if __name__ == "__main__":
    unittest.main()
