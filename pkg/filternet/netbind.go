package filternet

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type ProbeNet struct {
	InterfaceName     string
	SourceIP          net.IP
	SocketProtector   func(fd uintptr) error
	CustomDialContext func(ctx context.Context, network, addr string) (net.Conn, error)
}

type HTTPFetchResult struct {
	OK          bool    `json:"ok"`
	HTTPCode    int     `json:"http_code"`
	Bytes       int64   `json:"bytes"`
	ElapsedMs   float64 `json:"elapsed_ms"`
	Mbps        float64 `json:"mbps"`
	BodyPreview []byte  `json:"-"`
	Err         string  `json:"err,omitempty"`
}

func NewProbeNet(ifaceOrIP, explicitSourceIP string, protector func(uintptr) error, customDial func(context.Context, string, string) (net.Conn, error)) (*ProbeNet, error) {
	pn := &ProbeNet{
		SocketProtector:   protector,
		CustomDialContext: customDial,
	}
	if explicitSourceIP != "" {
		parsed := net.ParseIP(strings.TrimSpace(explicitSourceIP))
		if parsed == nil || parsed.To4() == nil {
			return nil, fmt.Errorf("invalid IPv4 source IP: %s", explicitSourceIP)
		}
		pn.SourceIP = parsed.To4()
	}
	trimmed := strings.TrimSpace(ifaceOrIP)
	if trimmed != "" {
		if ip := net.ParseIP(trimmed); ip != nil && ip.To4() != nil {
			pn.SourceIP = ip.To4()
		} else {
			pn.InterfaceName = trimmed
			if pn.SourceIP == nil {
				resolved, err := resolveInterfaceIPv4(trimmed)
				if err != nil {
					return nil, err
				}
				pn.SourceIP = resolved
			}
		}
	}
	return pn, nil
}

func resolveInterfaceIPv4(name string) (net.IP, error) {
	ifi, err := net.InterfaceByName(name)
	if err != nil {
		return nil, fmt.Errorf("interface %q not found: %w", name, err)
	}
	addrs, err := ifi.Addrs()
	if err != nil {
		return nil, fmt.Errorf("interface %q addrs error: %w", name, err)
	}
	for _, a := range addrs {
		var ip net.IP
		switch v := a.(type) {
		case *net.IPNet:
			ip = v.IP
		case *net.IPAddr:
			ip = v.IP
		}
		if ip != nil && ip.To4() != nil {
			return ip.To4(), nil
		}
	}
	return nil, fmt.Errorf("no IPv4 address on interface %q", name)
}

func (pn *ProbeNet) controlFunc(bindDevice bool) func(network, address string, c syscall.RawConn) error {
	if pn.InterfaceName == "" && pn.SocketProtector == nil {
		return nil
	}
	return func(_, _ string, rc syscall.RawConn) error {
		var ctrlErr error
		if err := rc.Control(func(fd uintptr) {
			if bindDevice && pn.InterfaceName != "" {
				if bErr := bindSocketToDevice(fd, pn.InterfaceName); bErr != nil && pn.SourceIP == nil {
					ctrlErr = bErr
					return
				}
			}
			if pn.SocketProtector != nil {
				if pErr := pn.SocketProtector(fd); pErr != nil {
					ctrlErr = pErr
				}
			}
		}); err != nil {
			return err
		}
		return ctrlErr
	}
}

func (pn *ProbeNet) DialTCP(ctx context.Context, ip string, port int, timeout time.Duration, bindLocal bool) (net.Conn, float64, error) {
	network := "tcp4"
	isV6 := false
	if parsed := net.ParseIP(ip); parsed != nil && parsed.To4() == nil {
		network = "tcp6"
		isV6 = true
	}
	addr := net.JoinHostPort(ip, strconv.Itoa(port))
	dctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	t0 := time.Now()
	if pn.CustomDialContext != nil {
		c, err := pn.CustomDialContext(dctx, network, addr)
		return c, round2(float64(time.Since(t0).Microseconds()) / 1000.0), err
	}
	d := &net.Dialer{
		Timeout: timeout,
	}
	if bindLocal {
		if pn.SourceIP != nil && ((isV6 && pn.SourceIP.To4() == nil) || (!isV6 && pn.SourceIP.To4() != nil)) {
			d.LocalAddr = &net.TCPAddr{IP: pn.SourceIP}
		}
		d.Control = pn.controlFunc(true)
	} else if pn.SocketProtector != nil {
		d.Control = pn.controlFunc(false)
	}
	c, err := d.DialContext(dctx, network, addr)
	return c, round2(float64(time.Since(t0).Microseconds()) / 1000.0), err
}

func (pn *ProbeNet) DialUDP(ctx context.Context, ip string, port int, timeout time.Duration, bindLocal bool) (net.Conn, error) {
	network := "udp4"
	isV6 := false
	if parsed := net.ParseIP(ip); parsed != nil && parsed.To4() == nil {
		network = "udp6"
		isV6 = true
	}
	addr := net.JoinHostPort(ip, strconv.Itoa(port))
	dctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	if pn.CustomDialContext != nil {
		c, err := pn.CustomDialContext(dctx, network, addr)
		if err == nil {
			_ = c.SetDeadline(time.Now().Add(timeout))
		}
		return c, err
	}
	d := &net.Dialer{
		Timeout: timeout,
	}
	if bindLocal {
		if pn.SourceIP != nil && ((isV6 && pn.SourceIP.To4() == nil) || (!isV6 && pn.SourceIP.To4() != nil)) {
			d.LocalAddr = &net.UDPAddr{IP: pn.SourceIP}
		}
		d.Control = pn.controlFunc(true)
	} else if pn.SocketProtector != nil {
		d.Control = pn.controlFunc(false)
	}
	c, err := d.DialContext(dctx, network, addr)
	if err == nil {
		_ = c.SetDeadline(time.Now().Add(timeout))
	}
	return c, err
}

func (pn *ProbeNet) FetchHTTPPinned(
	ctx context.Context,
	pinnedIP string,
	hostHeader string,
	path string,
	port int,
	useTLS bool,
	insecureTLS bool,
	method string,
	body io.Reader,
	headers map[string]string,
	maxBytes int64,
	timeout time.Duration,
) HTTPFetchResult {
	return pn.fetchHTTPPinnedProto(ctx, pinnedIP, hostHeader, path, port, useTLS, insecureTLS, false, method, body, headers, maxBytes, timeout)
}

func (pn *ProbeNet) FetchHTTPPinnedH2(
	ctx context.Context,
	pinnedIP string,
	hostHeader string,
	path string,
	port int,
	useTLS bool,
	insecureTLS bool,
	method string,
	body io.Reader,
	headers map[string]string,
	maxBytes int64,
	timeout time.Duration,
) HTTPFetchResult {
	return pn.fetchHTTPPinnedProto(ctx, pinnedIP, hostHeader, path, port, useTLS, insecureTLS, true, method, body, headers, maxBytes, timeout)
}

func (pn *ProbeNet) fetchHTTPPinnedProto(
	ctx context.Context,
	pinnedIP string,
	hostHeader string,
	path string,
	port int,
	useTLS bool,
	insecureTLS bool,
	allowHTTP2 bool,
	method string,
	body io.Reader,
	headers map[string]string,
	maxBytes int64,
	timeout time.Duration,
) HTTPFetchResult {
	res := HTTPFetchResult{}
	if method == "" {
		method = http.MethodGet
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	scheme := "http"
	if useTLS {
		scheme = "https"
	}
	targetHost := hostHeader
	if (useTLS && port != 443) || (!useTLS && port != 80) {
		targetHost = net.JoinHostPort(hostHeader, strconv.Itoa(port))
	}
	u := fmt.Sprintf("%s://%s%s", scheme, targetHost, path)
	fctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	tlsCfg := &tls.Config{
		ServerName:         hostHeader,
		InsecureSkipVerify: insecureTLS,
		MinVersion:         tls.VersionTLS12,
	}
	if allowHTTP2 {
		tlsCfg.NextProtos = []string{"h2", "http/1.1"}
	}
	tr := &http.Transport{
		DisableKeepAlives: !allowHTTP2,
		ForceAttemptHTTP2: allowHTTP2,
		DialContext: func(dctx context.Context, network, addr string) (net.Conn, error) {
			target := pinnedIP
			if target == "" {
				h, _, splitErr := net.SplitHostPort(addr)
				if splitErr != nil {
					h = addr
				}
				target = h
			}
			conn, _, err := pn.DialTCP(dctx, target, port, timeout, true)
			return conn, err
		},
		TLSClientConfig: tlsCfg,
	}
	defer tr.CloseIdleConnections()

	client := &http.Client{
		Transport: tr,
		Timeout:   timeout,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	req, err := http.NewRequestWithContext(fctx, method, u, body)
	if err != nil {
		res.Err = CompactNetErr(err)
		return res
	}
	req.Host = hostHeader
	req.Header.Set("User-Agent", "Mozilla/5.0 FilterNet/2.4")
	if !allowHTTP2 {
		req.Header.Set("Connection", "close")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	t0 := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		res.ElapsedMs = round2(float64(time.Since(t0).Microseconds()) / 1000.0)
		res.Err = CompactNetErr(err)
		return res
	}
	defer resp.Body.Close()
	res.HTTPCode = resp.StatusCode

	var preview []byte
	buf := make([]byte, 32*1024)
	var total int64
	var readErr error
	for {
		n, rErr := resp.Body.Read(buf)
		if n > 0 {
			if int64(len(preview)) < 65536 {
				take := n
				if int64(len(preview))+int64(take) > 65536 {
					take = int(65536 - len(preview))
				}
				preview = append(preview, buf[:take]...)
			}
			total += int64(n)
			if maxBytes > 0 && total >= maxBytes {
				break
			}
		}
		if rErr != nil {
			if rErr != io.EOF {
				readErr = rErr
			}
			break
		}
	}
	elapsed := time.Since(t0).Seconds()
	if elapsed < 0.001 {
		elapsed = 0.001
	}
	res.Bytes = total
	res.BodyPreview = preview
	res.ElapsedMs = round2(elapsed * 1000.0)
	res.Mbps = round2((float64(total) * 8.0) / (elapsed * 1_000_000.0))
	if readErr != nil {
		res.Err = CompactNetErr(readErr)
	} else {
		res.OK = true
	}
	return res
}

func isConnRefusedErr(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, syscall.ECONNREFUSED) {
		return true
	}
	low := strings.ToLower(err.Error())
	return strings.Contains(low, "connection refused") || strings.Contains(low, "actively refused")
}

func CompactNetErr(err error) string {
	if err == nil {
		return ""
	}
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() {
		return "TIMEOUT"
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "TIMEOUT"
	}
	if errors.Is(err, syscall.ECONNRESET) {
		return "TCP_RST_INJECTED"
	}
	if isConnRefusedErr(err) {
		return "CONN_REFUSED"
	}
	if errors.Is(err, io.EOF) {
		return "EOF_CLOSE"
	}
	var opErr *net.OpError
	if errors.As(err, &opErr) && opErr.Err != nil {
		inner := opErr.Err.Error()
		low := strings.ToLower(inner)
		if strings.Contains(low, "timeout") {
			return "TIMEOUT"
		}
		if strings.Contains(low, "connection reset") {
			return "TCP_RST_INJECTED"
		}
		if strings.Contains(low, "connection refused") || strings.Contains(low, "actively refused") {
			return "CONN_REFUSED"
		}
		return inner
	}
	msg := err.Error()
	low := strings.ToLower(msg)
	if strings.Contains(low, "i/o timeout") || strings.Contains(low, "context deadline exceeded") || strings.Contains(low, "timeout") {
		return "TIMEOUT"
	}
	if strings.Contains(low, "connection reset") {
		return "TCP_RST_INJECTED"
	}
	if strings.Contains(low, "connection refused") || strings.Contains(low, "actively refused") {
		return "CONN_REFUSED"
	}
	if idx := strings.Index(msg, "->"); idx >= 0 {
		if colon := strings.Index(msg[idx:], ": "); colon >= 0 {
			return strings.TrimSpace(msg[idx+colon+2:])
		}
	}
	return msg
}

func RedactIP(value string) string {
	s := strings.TrimSpace(value)
	if s == "" {
		return s
	}
	ip := net.ParseIP(s)
	if ip == nil {
		return s
	}
	if ip.IsLoopback() {
		return s
	}
	if v4 := ip.To4(); v4 != nil {
		return fmt.Sprintf("%d.%d.x.x", v4[0], v4[1])
	}
	parts := strings.Split(ip.String(), ":")
	if len(parts) >= 2 {
		return parts[0] + ":" + parts[1] + ":xxxx::xxxx"
	}
	return "xxxx::xxxx"
}

func DetectActiveInterfaces() []string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	var out []string
	for _, ifi := range ifaces {
		if ifi.Flags&net.FlagLoopback != 0 || ifi.Flags&net.FlagUp == 0 {
			continue
		}
		if strings.HasPrefix(ifi.Name, "br-") || strings.HasPrefix(ifi.Name, "docker") || strings.HasPrefix(ifi.Name, "veth") {
			continue
		}
		addrs, err := ifi.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			if ipn, ok := a.(*net.IPNet); ok && ipn.IP.To4() != nil {
				out = append(out, fmt.Sprintf("%s: %s", ifi.Name, ipn.IP.To4().String()))
				break
			}
		}
	}
	return out
}

func isValidGatewayIP(ip, srcIP net.IP) bool {
	if ip == nil {
		return false
	}
	v4 := ip.To4()
	if v4 == nil || v4.IsUnspecified() || v4.IsLoopback() {
		return false
	}
	if srcIP != nil {
		if sv4 := srcIP.To4(); sv4 != nil && v4.Equal(sv4) {
			return false
		}
	}
	return true
}

func findInterfaceForIP(srcIP net.IP) (string, int) {
	if srcIP == nil {
		return "", 0
	}
	target := srcIP.To4()
	if target == nil {
		return "", 0
	}
	ifaces, err := net.Interfaces()
	if err != nil {
		return "", 0
	}
	for _, ifi := range ifaces {
		addrs, err := ifi.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			var ip net.IP
			switch v := a.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			if ip != nil && ip.To4() != nil && ip.To4().Equal(target) {
				return ifi.Name, ifi.Index
			}
		}
	}
	return "", 0
}

func parseWindowsMIBForwardTable(buf []byte, wantIfIdx uint32, srcIP net.IP) string {
	if len(buf) < 4 {
		return ""
	}
	numEntries := binary.LittleEndian.Uint32(buf[0:4])
	const rowSize = 56
	maxRows := uint32((len(buf) - 4) / rowSize)
	if numEntries > maxRows {
		numEntries = maxRows
	}
	bestIfGW := ""
	bestIfMetric := uint32(0xffffffff)
	bestAnyGW := ""
	bestAnyMetric := uint32(0xffffffff)
	for i := uint32(0); i < numEntries; i++ {
		off := 4 + int(i)*rowSize
		dest := binary.LittleEndian.Uint32(buf[off : off+4])
		mask := binary.LittleEndian.Uint32(buf[off+4 : off+8])
		if dest != 0 || mask != 0 {
			continue
		}
		gw := net.IPv4(buf[off+12], buf[off+13], buf[off+14], buf[off+15])
		if !isValidGatewayIP(gw, srcIP) {
			continue
		}
		ifIdx := binary.LittleEndian.Uint32(buf[off+16 : off+20])
		metric := binary.LittleEndian.Uint32(buf[off+36 : off+40])
		if wantIfIdx > 0 && ifIdx == wantIfIdx {
			if bestIfGW == "" || metric < bestIfMetric {
				bestIfGW = gw.String()
				bestIfMetric = metric
			}
		}
		if bestAnyGW == "" || metric < bestAnyMetric {
			bestAnyGW = gw.String()
			bestAnyMetric = metric
		}
	}
	if bestIfGW != "" {
		return bestIfGW
	}
	return bestAnyGW
}

func parseWindowsRoutePrint(output string, srcIP net.IP) string {
	var wantSrc string
	if srcIP != nil && srcIP.To4() != nil {
		wantSrc = srcIP.To4().String()
	}
	bestSrcGW := ""
	bestSrcMetric := int(^uint(0) >> 1)
	bestAnyGW := ""
	bestAnyMetric := int(^uint(0) >> 1)
	for _, rawLine := range strings.Split(output, "\n") {
		fields := strings.Fields(rawLine)
		if len(fields) < 4 || fields[0] != "0.0.0.0" || fields[1] != "0.0.0.0" {
			continue
		}
		gw := net.ParseIP(fields[2])
		if !isValidGatewayIP(gw, srcIP) {
			continue
		}
		ifaceIP := fields[3]
		metric := bestAnyMetric - 1
		if len(fields) >= 5 {
			if m, err := strconv.Atoi(fields[4]); err == nil && m >= 0 {
				metric = m
			}
		}
		if wantSrc != "" && ifaceIP == wantSrc {
			if bestSrcGW == "" || metric < bestSrcMetric {
				bestSrcGW = gw.To4().String()
				bestSrcMetric = metric
			}
		}
		if bestAnyGW == "" || metric < bestAnyMetric {
			bestAnyGW = gw.To4().String()
			bestAnyMetric = metric
		}
	}
	if bestSrcGW != "" {
		return bestSrcGW
	}
	return bestAnyGW
}

func parseDarwinRouteGet(output string) string {
	for _, rawLine := range strings.Split(output, "\n") {
		trimmed := strings.TrimSpace(rawLine)
		if strings.HasPrefix(trimmed, "gateway:") {
			val := strings.TrimSpace(strings.TrimPrefix(trimmed, "gateway:"))
			if gw := net.ParseIP(val); isValidGatewayIP(gw, nil) {
				return gw.To4().String()
			}
		}
	}
	return ""
}

func parseProcNetRoute(r io.Reader) string {
	sc := bufio.NewScanner(r)
	first := true
	for sc.Scan() {
		if first {
			first = false
			continue
		}
		fields := strings.Fields(sc.Text())
		if len(fields) >= 3 && fields[1] == "00000000" && fields[2] != "00000000" {
			raw, decErr := hex.DecodeString(fields[2])
			if decErr == nil && len(raw) == 4 {
				gw := net.IPv4(raw[3], raw[2], raw[1], raw[0])
				if isValidGatewayIP(gw, nil) {
					return gw.String()
				}
			}
		}
	}
	return ""
}

func DetectGatewayForSource(srcIP net.IP) string {
	return detectGatewayForSourceOS(srcIP)
}

func DetectDefaultGateway() string {
	return detectDefaultGatewayOS()
}

func round2(v float64) float64 {
	return float64(int64(v*100+0.5)) / 100.0
}
