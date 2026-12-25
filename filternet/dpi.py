import base64
import concurrent.futures
import hashlib
import hmac
import json
import os
import shutil
import socket
import ssl
import struct
import subprocess
import time
from .dns_raw import build_dns_query, parse_dns_reply
from .net_os import bind_socket, detect_default_gateway, http_fetch_pinned, ping_burst_stats, pmtu_check


def mixed_case_sni(sni):
    return "".join(c.upper() if i % 2 == 0 else c.lower() for i, c in enumerate(sni))


def build_client_hello(sni, tls12=False, pad_to=0, grease_ech=False, alpn_protos=(b"h2", b"http/1.1"), extra_exts=b"", empty_session=False, pad_before_sni=0):
    rand_bytes = os.urandom(32)
    sess_id = b"" if empty_session else os.urandom(32)
    ciphers = b"\x13\x01\x13\x02\x13\x03\xc0\x2f\xc0\x2b\xc0\x30\xc0\x2c\xcc\xa9\xcc\xa8"
    pre_pad = struct.pack("!HH", 0x0015, pad_before_sni) + (b"\x00" * pad_before_sni) if pad_before_sni > 0 else b""
    sni_bytes = sni.encode("ascii")
    sni_entry = b"\x00" + struct.pack("!H", len(sni_bytes)) + sni_bytes
    sni_ext = struct.pack("!HH", 0x0000, len(sni_entry) + 2) + struct.pack("!H", len(sni_entry)) + sni_entry
    alpn_list = b"".join(bytes([len(p)]) + p for p in alpn_protos)
    alpn_ext = struct.pack("!HH", 0x0010, len(alpn_list) + 2) + struct.pack("!H", len(alpn_list)) + alpn_list
    sig_algs = b"\x04\x03\x08\x04\x04\x01\x05\x03\x08\x05\x05\x01"
    sig_ext = struct.pack("!HH", 0x000D, len(sig_algs) + 2) + struct.pack("!H", len(sig_algs)) + sig_algs
    groups = b"\x00\x1D\x00\x17\x00\x18"
    groups_ext = struct.pack("!HH", 0x000A, len(groups) + 2) + struct.pack("!H", len(groups)) + groups
    exts = pre_pad + sni_ext + alpn_ext + sig_ext + groups_ext
    if not tls12:
        ver_list = b"\x03\x04\x03\x03"
        exts += struct.pack("!HH", 0x002B, len(ver_list) + 1) + bytes([len(ver_list)]) + ver_list
        key_pub = os.urandom(32)
        ks_entry = struct.pack("!HH", 0x001D, len(key_pub)) + key_pub
        exts += struct.pack("!HH", 0x0033, len(ks_entry) + 2) + struct.pack("!H", len(ks_entry)) + ks_entry
    if extra_exts:
        exts += extra_exts
    if grease_ech:
        ech_payload = os.urandom(168)
        exts += struct.pack("!HH", 0xFE0D, len(ech_payload)) + ech_payload
    if pad_to > 0:
        cur_len = 2 + 32 + 1 + len(sess_id) + 2 + len(ciphers) + 2 + 2 + len(exts) + 4
        if cur_len < pad_to:
            pad_len = pad_to - cur_len
            exts += struct.pack("!HH", 0x0015, pad_len) + (b"\x00" * pad_len)
    body = (
        b"\x03\x03"
        + rand_bytes
        + bytes([len(sess_id)])
        + sess_id
        + struct.pack("!H", len(ciphers))
        + ciphers
        + b"\x01\x00"
        + struct.pack("!H", len(exts))
        + exts
    )
    return b"\x01" + len(body).to_bytes(3, "big") + body


def classify_tls_bytes(data):
    if not data:
        return "EOF_CLOSE"
    rtype = data[0]
    if rtype == 0x16 and len(data) > 5 and data[5] == 0x02:
        return "TLS_SERVER_HELLO"
    if rtype == 0x15 and len(data) >= 7:
        return f"TLS_ALERT_{data[5]}_{data[6]}"
    if data.startswith(b"HTTP/"):
        first_line = data.split(b"\r\n", 1)[0].decode("latin1", "replace")
        return f"RAW_HTTP_{first_line}"
    return f"DATA_{rtype:#x}"


def raw_tls_probe(ip, sni, source_ip=None, mode="normal", port=443, timeout=3.2, bind_iface=None):
    res = {"ok": False, "outcome": None, "tcp_ms": None, "tls_ms": None, "error": None}
    s = None
    t0 = time.monotonic()
    try:
        s = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
        s.settimeout(timeout)
        bind_socket(s, source_ip=source_ip, bind_iface=bind_iface)
        s.connect((ip, port))
        res["tcp_ms"] = round((time.monotonic() - t0) * 1000.0, 2)
        eff_sni = sni
        if mode == "tls12":
            hs = build_client_hello(sni, tls12=True)
        elif mode == "pad1800":
            hs = build_client_hello(sni, pad_to=1800)
        elif mode == "pad_before_sni":
            hs = build_client_hello(sni, pad_before_sni=3500)
        elif mode == "ech_grease":
            hs = build_client_hello(sni, grease_ech=True)
        elif mode == "sni_upper_mixed":
            eff_sni = mixed_case_sni(sni)
            hs = build_client_hello(eff_sni)
        elif mode == "sni_trailing_dot":
            eff_sni = sni.rstrip(".") + "."
            hs = build_client_hello(eff_sni)
        elif mode == "clean_sni_reality":
            eff_sni = "cloudflare.com"
            hs = build_client_hello(eff_sni)
        else:
            hs = build_client_hello(sni)
        t1 = time.monotonic()
        s.setsockopt(socket.IPPROTO_TCP, socket.TCP_NODELAY, 1)
        if mode in ("normal", "tls12", "pad1800", "pad_before_sni", "ech_grease", "sni_upper_mixed", "sni_trailing_dot", "clean_sni_reality"):
            s.sendall(b"\x16\x03\x01" + struct.pack("!H", len(hs)) + hs)
        elif mode == "split_5b":
            rec = b"\x16\x03\x01" + struct.pack("!H", len(hs)) + hs
            s.sendall(rec[:5])
            time.sleep(0.015)
            s.sendall(rec[5:])
        elif mode == "rec_hdr_split":
            rec = b"\x16\x03\x01" + struct.pack("!H", len(hs)) + hs
            idx = rec.find(eff_sni.encode("ascii"))
            cut = idx + max(1, len(eff_sni) // 2) if idx > 5 else len(rec) // 2
            s.sendall(rec[:2])
            time.sleep(0.015)
            s.sendall(rec[2:5])
            time.sleep(0.015)
            s.sendall(rec[5:cut])
            time.sleep(0.015)
            s.sendall(rec[cut:])
        elif mode == "split_midsni":
            rec = b"\x16\x03\x01" + struct.pack("!H", len(hs)) + hs
            idx = rec.find(eff_sni.encode("ascii"))
            cut = idx + max(1, len(eff_sni) // 2) if idx > 0 else len(rec) // 2
            s.sendall(rec[:cut])
            time.sleep(0.015)
            s.sendall(rec[cut:])
        elif mode == "split_1b_sni":
            rec = b"\x16\x03\x01" + struct.pack("!H", len(hs)) + hs
            idx = rec.find(eff_sni.encode("ascii"))
            if idx > 0:
                s.sendall(rec[:idx])
                time.sleep(0.010)
                for off in range(idx, idx + len(eff_sni)):
                    s.sendall(rec[off : off + 1])
                    time.sleep(0.010)
                s.sendall(rec[idx + len(eff_sni) :])
            else:
                s.sendall(rec)
        elif mode == "split_2b":
            rec = b"\x16\x03\x01" + struct.pack("!H", len(hs)) + hs
            for off in range(0, min(80, len(rec)), 2):
                s.sendall(rec[off : off + 2])
                time.sleep(0.002)
            if len(rec) > 80:
                s.sendall(rec[80:])
        elif mode == "rec_split_2":
            idx = hs.find(eff_sni.encode("ascii"))
            cut = idx + max(1, len(eff_sni) // 2) if idx > 0 else len(hs) // 2
            p1, p2 = hs[:cut], hs[cut:]
            s.sendall(b"\x16\x03\x01" + struct.pack("!H", len(p1)) + p1)
            s.sendall(b"\x16\x03\x01" + struct.pack("!H", len(p2)) + p2)
        elif mode == "rec_split_5":
            n = max(1, len(hs) // 5)
            for i in range(0, len(hs), n):
                c = hs[i : i + n]
                s.sendall(b"\x16\x03\x01" + struct.pack("!H", len(c)) + c)
        elif mode == "rec_split_10":
            n = max(1, len(hs) // 10)
            for i in range(0, len(hs), n):
                c = hs[i : i + n]
                s.sendall(b"\x16\x03\x01" + struct.pack("!H", len(c)) + c)
                time.sleep(0.015)
        data = s.recv(4096)
        res["tls_ms"] = round((time.monotonic() - t1) * 1000.0, 2)
        res["outcome"] = classify_tls_bytes(data)
        res["ok"] = res["outcome"] == "TLS_SERVER_HELLO"
    except ConnectionResetError as e:
        res["tls_ms"] = round((time.monotonic() - t0) * 1000.0, 2) if res["tcp_ms"] else None
        res["outcome"] = "TCP_RST_INJECTED"
        res["error"] = str(e)
    except TimeoutError as e:
        res["outcome"] = "TCP_TIMEOUT" if res["tcp_ms"] is None else "TLS_TIMEOUT"
        res["error"] = str(e)
    except OSError as e:
        res["outcome"] = f"OS_ERR_{e.errno}"
        res["error"] = str(e)
    finally:
        if s:
            try:
                s.close()
            except Exception:
                pass
    return res


def http_host_probe(ip, host, source_ip=None, timeout=2.5, bind_iface=None):
    res = {"ok": False, "status": None, "block_sig": None, "error": None}
    s = None
    try:
        s = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
        s.settimeout(timeout)
        bind_socket(s, source_ip=source_ip, bind_iface=bind_iface)
        s.connect((ip, 80))
        req = f"GET / HTTP/1.1\r\nHost: {host}\r\nUser-Agent: FilterNet/2.5.1\r\nConnection: close\r\n\r\n".encode("ascii")
        s.sendall(req)
        raw = s.recv(4096).decode("latin1", "replace")
        first = raw.split("\r\n", 1)[0]
        parts = first.split(" ", 2)
        if len(parts) >= 2 and parts[1].isdigit():
            res["status"] = int(parts[1])
            res["ok"] = True
        low = raw.lower()
        if "<title>zmn</title>" in low:
            res["block_sig"] = "ISP_HTTP_BLOCKPAGE_ZMN"
        elif "nsv1" in low or ("10.10.34." in low and "nsv2" not in low):
            res["block_sig"] = "ISP_HTTP_BLOCKPAGE_NSV1"
        elif "nsv2" in low or "mainpolicy" in low or "peyvandha" in low:
            res["block_sig"] = "ISP_HTTP_BLOCKPAGE_NSV2"
        elif res["status"] == 403:
            res["block_sig"] = "HTTP_403"
    except ConnectionResetError as e:
        res["block_sig"] = "TCP_RST_ON_HTTP"
        res["error"] = str(e)
    except Exception as e:
        res["error"] = f"{type(e).__name__}: {e}"
    finally:
        if s:
            try:
                s.close()
            except Exception:
                pass
    return res


def https_status_probe(ip, host, source_ip=None, timeout=3.5, bind_iface=None):
    res = {"ok": False, "status": None, "error": None}
    s = None
    try:
        ctx = ssl.create_default_context()
        ctx.check_hostname = False
        ctx.verify_mode = ssl.CERT_NONE
        s = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
        s.settimeout(timeout)
        bind_socket(s, source_ip=source_ip, bind_iface=bind_iface)
        s.connect((ip, 443))
        ws = ctx.wrap_socket(s, server_hostname=host)
        req = f"HEAD / HTTP/1.1\r\nHost: {host}\r\nUser-Agent: FilterNet/1.0\r\nConnection: close\r\n\r\n".encode("ascii")
        ws.sendall(req)
        raw = ws.recv(2048).decode("latin1", "replace")
        ws.close()
        first = raw.split("\r\n", 1)[0]
        parts = first.split(" ", 2)
        if len(parts) >= 2 and parts[1].isdigit():
            res["status"] = int(parts[1])
            res["ok"] = True
    except Exception as e:
        res["error"] = f"{type(e).__name__}: {e}"
        if s:
            try:
                s.close()
            except Exception:
                pass
    return res


def probe_tcp_port(ip, port, source_ip=None, timeout=2.5, bind_iface=None):
    s = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
    s.settimeout(timeout)
    bind_socket(s, source_ip=source_ip, bind_iface=bind_iface)
    t0 = time.monotonic()
    try:
        s.connect((ip, port))
        return {"ok": True, "ms": round((time.monotonic() - t0) * 1000.0, 2), "err": None}
    except Exception as e:
        return {"ok": False, "ms": round((time.monotonic() - t0) * 1000.0, 2), "err": f"{type(e).__name__}: {e}"}
    finally:
        s.close()


def dot_handshake_probe(ip, sni, source_ip=None, timeout=3.0, bind_iface=None):
    res = {"tcp_ok": False, "tls_ok": False, "ms": None, "err": None}
    ctx = ssl.create_default_context()
    ctx.check_hostname = False
    ctx.verify_mode = ssl.CERT_NONE
    s = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
    s.settimeout(timeout)
    bind_socket(s, source_ip=source_ip, bind_iface=bind_iface)
    t0 = time.monotonic()
    try:
        s.connect((ip, 853))
        res["tcp_ok"] = True
        ws = ctx.wrap_socket(s, server_hostname=sni)
        res["tls_ok"] = True
        res["ms"] = round((time.monotonic() - t0) * 1000.0, 2)
        ws.close()
    except Exception as e:
        res["ms"] = round((time.monotonic() - t0) * 1000.0, 2)
        res["err"] = f"{type(e).__name__}: {e}"
        try:
            s.close()
        except Exception:
            pass
    return res


def doh_probe(ip, host_hdr, source_ip=None, timeout=4.0, bind_iface=None):
    path = "/resolve?name=example.com&type=A" if (host_hdr == "dns.google" or ip == "8.8.8.8") else "/dns-query?name=example.com&type=A"
    r = http_fetch_pinned(
        ip,
        host_hdr,
        path,
        port=443,
        https=True,
        headers={"Accept": "application/dns-json"},
        timeout=timeout,
        source_ip=source_ip,
        bind_iface=bind_iface,
    )
    return {"ok": r["http_code"] == 200, "http_code": str(r["http_code"]) if r["http_code"] else None, "err": r["err"]}


def doh_wire_probe(ip, source_ip=None, timeout=4.0, bind_iface=None, use_curl_h2=False):
    wire = build_dns_query("x.com", rtype_code=1, txid=0x1234)
    enc = base64.urlsafe_b64encode(wire).rstrip(b"=").decode("ascii")
    if use_curl_h2:
        curl_bin = shutil.which("curl")
        if not curl_bin:
            return {"ok": False, "http_code": None, "err": "HTTP2_CURL_MISSING"}
        cmd = [
            curl_bin,
            "-sS",
            "--http2",
            "--max-time",
            str(max(1, int(timeout))),
            "-o",
            "/dev/null",
            "-w",
            "%{http_code}",
            "-H",
            "Accept: application/dns-message",
            f"https://{ip}/dns-query?dns={enc}",
        ]
        if bind_iface:
            cmd.extend(["--interface", bind_iface])
        elif source_ip:
            cmd.extend(["--interface", source_ip])
        try:
            proc = subprocess.run(cmd, capture_output=True, text=True, timeout=timeout + 2.0)
            code = proc.stdout.strip()
            ok = proc.returncode == 0 and code == "200"
            return {"ok": ok, "http_code": code if code and code != "000" else None, "err": None if ok else (proc.stderr.strip()[:80] or f"rc={proc.returncode}")}
        except Exception as e:
            return {"ok": False, "http_code": None, "err": f"{type(e).__name__}: {e}"}
    r = http_fetch_pinned(
        ip,
        ip,
        f"/dns-query?dns={enc}",
        port=443,
        https=True,
        headers={"Accept": "application/dns-message"},
        timeout=timeout,
        source_ip=source_ip,
        bind_iface=bind_iface,
    )
    ok = r["http_code"] == 200 and r["bytes"] >= 12
    return {"ok": ok, "http_code": str(r["http_code"]) if r["http_code"] else None, "err": r["err"]}


def ntp_probe(ip, source_ip=None, bind_iface=None):
    pkt = b"\x1b" + (47 * b"\x00")
    s = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
    s.settimeout(2.2)
    bind_socket(s, source_ip=source_ip, bind_iface=bind_iface)
    t0 = time.monotonic()
    try:
        s.sendto(pkt, (ip, 123))
        data, _ = s.recvfrom(256)
        return {"ok": len(data) >= 48, "ms": round((time.monotonic() - t0) * 1000.0, 2)}
    except Exception as e:
        return {"ok": False, "err": f"{type(e).__name__}: {e}"}
    finally:
        s.close()


def resolve_portquiz_ip(source_ip=None, bind_iface=None):
    wire = build_dns_query("portquiz.net", rtype_code=1, txid=0x2468)
    enc = base64.urlsafe_b64encode(wire).rstrip(b"=").decode("ascii")
    for ip in ("1.1.1.1", "8.8.8.8", "94.140.14.14"):
        r = http_fetch_pinned(
            ip,
            ip,
            f"/dns-query?dns={enc}",
            port=443,
            https=True,
            headers={"Accept": "application/dns-message"},
            timeout=2.0,
            source_ip=source_ip,
            bind_iface=bind_iface,
        )
        if r.get("http_code") == 200 and r.get("body"):
            parsed = parse_dns_reply(r["body"] if isinstance(r["body"], (bytes, bytearray)) else r["body"].encode("latin1"))
            for cand in parsed.get("ips", []):
                try:
                    socket.inet_aton(cand)
                    return cand
                except OSError:
                    pass
    r = http_fetch_pinned(
        "1.1.1.1",
        "1.1.1.1",
        "/dns-query?name=portquiz.net&type=A",
        port=443,
        https=True,
        headers={"Accept": "application/dns-json"},
        timeout=2.0,
        source_ip=source_ip,
        bind_iface=bind_iface,
    )
    if r.get("http_code") == 200 and r.get("body"):
        try:
            data = json.loads(r["body"])
            for ans in data.get("Answer", []):
                ip = str(ans.get("data", "")).strip()
                if ans.get("type") == 1 and ip:
                    socket.inet_aton(ip)
                    return ip
        except Exception:
            pass
    return "13.216.200.40"


def _aes128_encrypt_block(key, block):
    sbox = (
        0x63,0x7C,0x77,0x7B,0xF2,0x6B,0x6F,0xC5,0x30,0x01,0x67,0x2B,0xFE,0xD7,0xAB,0x76,
        0xCA,0x82,0xC9,0x7D,0xFA,0x59,0x47,0xF0,0xAD,0xD4,0xA2,0xAF,0x9C,0xA4,0x72,0xC0,
        0xB7,0xFD,0x93,0x26,0x36,0x3F,0xF7,0xCC,0x34,0xA5,0xE5,0xF1,0x71,0xD8,0x31,0x15,
        0x04,0xC7,0x23,0xC3,0x18,0x96,0x05,0x9A,0x07,0x12,0x80,0xE2,0xEB,0x27,0xB2,0x75,
        0x09,0x83,0x2C,0x1A,0x1B,0x6E,0x5A,0xA0,0x52,0x3B,0xD6,0xB3,0x29,0xE3,0x2F,0x84,
        0x53,0xD1,0x00,0xED,0x20,0xFC,0xB1,0x5B,0x6A,0xCB,0xBE,0x39,0x4A,0x4C,0x58,0xCF,
        0xD0,0xEF,0xAA,0xFB,0x43,0x4D,0x33,0x85,0x45,0xF9,0x02,0x7F,0x50,0x3C,0x9F,0xA8,
        0x51,0xA3,0x40,0x8F,0x92,0x9D,0x38,0xF5,0xBC,0xB6,0xDA,0x21,0x10,0xFF,0xF3,0xD2,
        0xCD,0x0C,0x13,0xEC,0x5F,0x97,0x44,0x17,0xC4,0xA7,0x7E,0x3D,0x64,0x5D,0x19,0x73,
        0x60,0x81,0x4F,0xDC,0x22,0x2A,0x90,0x88,0x46,0xEE,0xB8,0x14,0xDE,0x5E,0x0B,0xDB,
        0xE0,0x32,0x3A,0x0A,0x49,0x06,0x24,0x5C,0xC2,0xD3,0xAC,0x62,0x91,0x95,0xE4,0x79,
        0xE7,0xC8,0x37,0x6D,0x8D,0xD5,0x4E,0xA9,0x6C,0x56,0xF4,0xEA,0x65,0x7A,0xAE,0x08,
        0xBA,0x78,0x25,0x2E,0x1C,0xA6,0xB4,0xC6,0xE8,0xDD,0x74,0x1F,0x4B,0xBD,0x8B,0x8A,
        0x70,0x3E,0xB5,0x66,0x48,0x03,0xF6,0x0E,0x61,0x35,0x57,0xB9,0x86,0xC1,0x1D,0x9E,
        0xE1,0xF8,0x98,0x11,0x69,0xD9,0x8E,0x94,0x9B,0x1E,0x87,0xE9,0xCE,0x55,0x28,0xDF,
        0x8C,0xA1,0x89,0x0D,0xBF,0xE6,0x42,0x68,0x41,0x99,0x2D,0x0F,0xB0,0x54,0xBB,0x16,
    )
    rcon = (0x01, 0x02, 0x04, 0x08, 0x10, 0x20, 0x40, 0x80, 0x1B, 0x36)
    w = list(key)
    for i in range(4, 44):
        t = w[(i - 1) * 4 : i * 4]
        if i % 4 == 0:
            t = [sbox[t[1]] ^ rcon[i // 4 - 1], sbox[t[2]], sbox[t[3]], sbox[t[0]]]
        w.extend(w[(i - 4) * 4 + j] ^ t[j] for j in range(4))
    s = [block[i] ^ w[i] for i in range(16)]
    xt = lambda a: ((a << 1) ^ 0x1B) & 0xFF if a & 0x80 else (a << 1)
    for r in range(1, 11):
        s = [sbox[b] for b in s]
        s = [
            s[0], s[5], s[10], s[15],
            s[4], s[9], s[14], s[3],
            s[8], s[13], s[2], s[7],
            s[12], s[1], s[6], s[11],
        ]
        if r < 10:
            ns = []
            for c in range(0, 16, 4):
                a, b, c0, d = s[c], s[c + 1], s[c + 2], s[c + 3]
                u = a ^ b ^ c0 ^ d
                ns.extend([a ^ u ^ xt(a ^ b), b ^ u ^ xt(b ^ c0), c0 ^ u ^ xt(c0 ^ d), d ^ u ^ xt(d ^ a)])
            s = ns
        rk = w[r * 16 : (r + 1) * 16]
        s = [s[i] ^ rk[i] for i in range(16)]
    return bytes(s)


def _ghash_mul(x, y):
    z = 0
    v = y
    for i in range(127, -1, -1):
        if (x >> i) & 1:
            z ^= v
        lsb = v & 1
        v >>= 1
        if lsb:
            v ^= 0xE1 << 120
    return z


def _aes128_gcm_seal(key, iv, aad, pt):
    h = int.from_bytes(_aes128_encrypt_block(key, b"\x00" * 16), "big")
    j0 = iv + b"\x00\x00\x00\x01"
    ct = bytearray()
    ctr = 2
    for off in range(0, len(pt), 16):
        blk = pt[off : off + 16]
        ks = _aes128_encrypt_block(key, iv + struct.pack("!I", ctr))
        ct.extend(blk[i] ^ ks[i] for i in range(len(blk)))
        ctr += 1
    aad_p = aad + b"\x00" * ((-len(aad)) % 16)
    ct_p = bytes(ct) + b"\x00" * ((-len(ct)) % 16)
    msg = aad_p + ct_p + struct.pack("!QQ", len(aad) * 8, len(ct) * 8)
    y = 0
    for off in range(0, len(msg), 16):
        y = _ghash_mul(y ^ int.from_bytes(msg[off : off + 16], "big"), h)
    s0 = int.from_bytes(_aes128_encrypt_block(key, j0), "big")
    return bytes(ct) + (y ^ s0).to_bytes(16, "big")


def _hkdf_expand_label(secret, label, length):
    full_label = b"tls13 " + label
    info = struct.pack("!H", length) + bytes([len(full_label)]) + full_label + b"\x00"
    out = b""
    t = b""
    c = 1
    while len(out) < length:
        t = hmac.new(secret, t + info + bytes([c]), hashlib.sha256).digest()
        out += t
        c += 1
    return out[:length]


def _build_quic_initial_packet(sni, alpn=b"h3"):
    dcid = os.urandom(8)
    scid = os.urandom(8)
    tp_bytes = (
        b"\x04\x04\x80\x10\x00\x00"
        b"\x05\x02\x44\x00"
        b"\x06\x02\x44\x00"
        b"\x08\x01\x04"
        + b"\x0f"
        + bytes([len(scid)])
        + scid
    )
    tp_ext = struct.pack("!HH", 0x0039, len(tp_bytes)) + tp_bytes
    ch_body_plus = build_client_hello(
        sni,
        tls12=False,
        alpn_protos=(alpn,) if alpn else (b"h3",),
        extra_exts=tp_ext,
        empty_session=True,
    )
    frame_len = len(ch_body_plus)
    crypto_frame = b"\x06\x00" + bytes([0x40 | ((frame_len >> 8) & 0x3F), frame_len & 0xFF]) + ch_body_plus
    pad_needed = max(0, 1200 - (1 + 4 + 1 + len(dcid) + 1 + len(scid) + 1 + 2 + 4 + len(crypto_frame) + 16))
    payload = crypto_frame + b"\x00" * pad_needed
    pkt_len_field = len(payload) + 4 + 16
    hdr = (
        b"\xc3"
        + struct.pack("!I", 1)
        + bytes([len(dcid)])
        + dcid
        + bytes([len(scid)])
        + scid
        + b"\x00"
        + bytes([0x40 | ((pkt_len_field >> 8) & 0x3F), pkt_len_field & 0xFF])
        + b"\x00\x00\x00\x00"
    )
    salt = bytes.fromhex("38762cf7f55934b34d179ae6a4c80cadccbb7f0a")
    initial_secret = hmac.new(salt, dcid, hashlib.sha256).digest()
    client_secret = _hkdf_expand_label(initial_secret, b"client in", 32)
    key = _hkdf_expand_label(client_secret, b"quic key", 16)
    iv = _hkdf_expand_label(client_secret, b"quic iv", 12)
    hp_key = _hkdf_expand_label(client_secret, b"quic hp", 16)
    enc = _aes128_gcm_seal(key, iv, hdr, payload)
    mask = _aes128_encrypt_block(hp_key, enc[:16])
    hdr_b = bytearray(hdr)
    hdr_b[0] ^= mask[0] & 0x0F
    for i in range(4):
        hdr_b[-4 + i] ^= mask[1 + i]
    return bytes(hdr_b) + enc


def quic_udp_probe(ip, sni, alpn=b"h3", port=443, source_ip=None, timeout=2.5, bind_iface=None):
    pkt = _build_quic_initial_packet(sni, alpn=alpn)
    s = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
    s.settimeout(timeout)
    bind_socket(s, source_ip=source_ip, bind_iface=bind_iface)
    t0 = time.monotonic()
    try:
        s.sendto(pkt, (ip, port))
        data, _ = s.recvfrom(2048)
        return {"ok": len(data) > 0, "bytes": len(data), "ms": round((time.monotonic() - t0) * 1000.0, 2), "err": None}
    except Exception as e:
        return {"ok": False, "bytes": 0, "ms": round((time.monotonic() - t0) * 1000.0, 2), "err": f"{type(e).__name__}: {e}"}
    finally:
        s.close()


def run_root_cause_checks(source_ip=None, bind_iface=None, gw_ip=None):
    gw = gw_ip or detect_default_gateway()
    with concurrent.futures.ThreadPoolExecutor(max_workers=6) as ex:
        f_gw = ex.submit(ping_burst_stats, gw, 8, 1.0, source_ip, bind_iface) if gw else None
        f_ir_ping = ex.submit(ping_burst_stats, "arvancloud.ir", 8, 1.5, source_ip, bind_iface)
        f_ir_tcp = ex.submit(probe_tcp_port, "arvancloud.ir", 443, source_ip, 2.5, bind_iface)
        f_ir_aparat = ex.submit(probe_tcp_port, "aparat.com", 443, source_ip, 2.5, bind_iface)
        f_ext_cf = ex.submit(ping_burst_stats, "1.1.1.1", 8, 1.5, source_ip, bind_iface)
        f_ext_hetz = ex.submit(raw_tls_probe, "78.46.170.2", "fsn1-speed.hetzner.com", source_ip, "normal", 443, 3.0, bind_iface)
        tier1 = f_gw.result() if f_gw else {"target": None, "ok": False, "loss_pct": None, "p50_ms": None, "stdev_ms": None, "err": "gateway unknown"}
        ir_ping = f_ir_ping.result()
        ir_tcp = f_ir_tcp.result()
        ir_aparat = f_ir_aparat.result()
        ext_cf = f_ext_cf.result()
        ext_hetz = f_ext_hetz.result()
    ir_ok = ir_tcp.get("ok") or ir_aparat.get("ok")
    tier1_loss = tier1.get("loss_pct")
    local_real_loss = tier1.get("target") and tier1_loss is not None and (
        (20.0 <= tier1_loss < 100.0) or (tier1_loss >= 20.0 and not ir_ok)
    )
    if local_real_loss:
        verdict = "ANTENNA_OR_LOCAL_LINK_ISSUE"
    elif not ir_ok or (ir_ping.get("loss_pct") is not None and ir_ping["loss_pct"] >= 30.0):
        verdict = "DOMESTIC_BACKBONE_CONGESTION"
    elif ext_cf.get("loss_pct", 100.0) >= 25.0 and ir_ok:
        verdict = "INTERNATIONAL_TRANSIT_THROTTLING"
    else:
        verdict = "ISP_CORE_FILTERING_CONFIRMED"
    return {
        "gateway": tier1,
        "domestic_ping": ir_ping,
        "domestic_arvan_tcp": ir_tcp,
        "domestic_aparat_tcp": ir_aparat,
        "foreign_cf_ping": ext_cf,
        "foreign_hetzner_tls": ext_hetz,
        "verdict": verdict,
    }


def _probe_portquiz_seq(pq_ip, ports, source_ip=None, timeout=2.5, bind_iface=None):
    out = {}
    for port in ports:
        out[f"portquiz_{port}"] = probe_tcp_port(pq_ip, port, source_ip, timeout, bind_iface)
    return out


def run_protocol_checks(source_ip=None, bind_iface=None):
    pq_ip = resolve_portquiz_ip(source_ip=source_ip, bind_iface=bind_iface)
    tasks = {
        "dot_1111": (dot_handshake_probe, ("1.1.1.1", "cloudflare-dns.com", source_ip, 3.0, bind_iface)),
        "dot_adguard": (dot_handshake_probe, ("94.140.14.14", "dns.adguard-dns.com", source_ip, 3.0, bind_iface)),
        "doq_adguard_853": (quic_udp_probe, ("94.140.14.14", "dns.adguard-dns.com", b"doq", 853, source_ip, 2.5, bind_iface)),
        "quic_cf_443": (quic_udp_probe, ("104.16.132.229", "cloudflare.com", b"h3", 443, source_ip, 2.5, bind_iface)),
        "doh_ip_1111": (doh_probe, ("1.1.1.1", "1.1.1.1", source_ip, 4.0, bind_iface)),
        "doh_ip_1111_h2": (doh_wire_probe, ("1.1.1.1", source_ip, 4.0, bind_iface, True)),
        "doh_ip_8888": (doh_wire_probe, ("8.8.8.8", source_ip, 4.0, bind_iface, False)),
        "doh_ip_9999": (doh_wire_probe, ("9.9.9.9", source_ip, 4.0, bind_iface, True)),
        "doh_ip_adguard": (doh_wire_probe, ("94.140.14.14", source_ip, 4.0, bind_iface, False)),
        "doh_domain_cf": (doh_probe, ("104.16.248.249", "cloudflare-dns.com", source_ip, 4.0, bind_iface)),
        "doh_domain_google": (doh_probe, ("8.8.8.8", "dns.google", source_ip, 4.0, bind_iface)),
        "ntp_google": (ntp_probe, ("216.239.35.4", source_ip, bind_iface)),
        "ntp_cloudflare": (ntp_probe, ("162.159.200.1", source_ip, bind_iface)),
        "pmtu_1500_ok": (pmtu_check, ("1.1.1.1", 1472, source_ip, bind_iface)),
    }
    with concurrent.futures.ThreadPoolExecutor(max_workers=6) as ex:
        f_pq = ex.submit(_probe_portquiz_seq, pq_ip, (443, 853, 2083, 8443, 51820), source_ip, 2.5, bind_iface)
        futs = {k: ex.submit(fn, *args) for k, (fn, args) in tasks.items()}
        out = f_pq.result()
        for k, fut in futs.items():
            out[k] = fut.result()
        return out


def run_dpi_checks(source_ip=None, bind_iface=None):
    return {
        "synthetic_hetzner_404": raw_tls_probe("78.46.170.2", "probe-test-404.pages.dev", source_ip=source_ip, mode="normal", bind_iface=bind_iface),
        "synthetic_vultr_404": raw_tls_probe("108.61.210.117", "probe-test-404.pages.dev", source_ip=source_ip, mode="normal", bind_iface=bind_iface),
        "synthetic_hetzner_ctrl": raw_tls_probe("78.46.170.2", "fsn1-speed.hetzner.com", source_ip=source_ip, mode="normal", bind_iface=bind_iface),
        "http_nsv2_404": http_host_probe("78.46.170.2", "probe-test-404.pages.dev", source_ip=source_ip, bind_iface=bind_iface),
        "x_normal": raw_tls_probe("104.16.132.229", "x.com", source_ip=source_ip, mode="normal", bind_iface=bind_iface),
        "x_ech_grease": raw_tls_probe("104.16.132.229", "x.com", source_ip=source_ip, mode="ech_grease", bind_iface=bind_iface),
        "x_split_2b": raw_tls_probe("104.16.132.229", "x.com", source_ip=source_ip, mode="split_2b", bind_iface=bind_iface),
        "x_split_5b": raw_tls_probe("104.16.132.229", "x.com", source_ip=source_ip, mode="split_5b", bind_iface=bind_iface),
        "x_rec_hdr_split": raw_tls_probe("104.16.132.229", "x.com", source_ip=source_ip, mode="rec_hdr_split", bind_iface=bind_iface),
        "x_rec_split_2": raw_tls_probe("104.16.132.229", "x.com", source_ip=source_ip, mode="rec_split_2", bind_iface=bind_iface),
        "x_rec_split_5": raw_tls_probe("104.16.132.229", "x.com", source_ip=source_ip, mode="rec_split_5", bind_iface=bind_iface),
        "x_rec_split_10": raw_tls_probe("104.16.132.229", "x.com", source_ip=source_ip, mode="rec_split_10", bind_iface=bind_iface),
        "x_sni_mixed_case": raw_tls_probe("104.16.132.229", "x.com", source_ip=source_ip, mode="sni_upper_mixed", bind_iface=bind_iface),
        "x_clean_sni_reality": raw_tls_probe("104.16.132.229", "x.com", source_ip=source_ip, mode="clean_sni_reality", bind_iface=bind_iface),
        "cf_clean_rec_split_2": raw_tls_probe("104.16.132.229", "cloudflare.com", source_ip=source_ip, mode="rec_split_2", bind_iface=bind_iface),
        "do_spaces_normal": raw_tls_probe("5.101.109.44", "fra1.digitaloceanspaces.com", source_ip=source_ip, mode="normal", bind_iface=bind_iface),
        "do_spaces_split_2b": raw_tls_probe("5.101.109.44", "fra1.digitaloceanspaces.com", source_ip=source_ip, mode="split_2b", bind_iface=bind_iface),
        "do_spaces_rec_hdr_split": raw_tls_probe("5.101.109.44", "fra1.digitaloceanspaces.com", source_ip=source_ip, mode="rec_hdr_split", bind_iface=bind_iface),
        "do_spaces_sni_mixed": raw_tls_probe("5.101.109.44", "fra1.digitaloceanspaces.com", source_ip=source_ip, mode="sni_upper_mixed", bind_iface=bind_iface),
        "cloudflare_tls": raw_tls_probe("104.16.132.229", "cloudflare.com", source_ip=source_ip, mode="normal", bind_iface=bind_iface),
        "cloudflare_https": https_status_probe("104.16.132.229", "cloudflare.com", source_ip=source_ip, bind_iface=bind_iface),
    }


def run_cloud_checks(source_ip=None, bind_iface=None):
    cloud_targets = [
        ("Hetzner-FSN1", "78.46.170.2", "fsn1-speed.hetzner.com"),
        ("Vultr-FRA", "108.61.210.117", "fra-de-ping.vultr.com"),
        ("Linode-Akamai", "184.86.103.140", "api.linode.com"),
        ("DO-FRA-Spaces", "5.101.109.44", "fra1.digitaloceanspaces.com"),
        ("OVH-Proof", "141.95.207.211", "proof.ovh.net"),
        ("Microsoft-150.171.109.71", "150.171.109.71", "microsoft.com"),
    ]
    with concurrent.futures.ThreadPoolExecutor(max_workers=6) as ex:
        futs = {label: ex.submit(raw_tls_probe, ip, sni, source_ip, "normal", 443, 3.0, bind_iface) for label, ip, sni in cloud_targets}
        return {label: fut.result() for label, fut in futs.items()}
