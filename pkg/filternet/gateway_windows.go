package filternet

import (
	"encoding/binary"
	"net"
	"os/exec"
	"syscall"
	"unsafe"
)

var (
	modIPhlpAPI           = syscall.NewLazyDLL("iphlpapi.dll")
	procGetIPForwardTable = modIPhlpAPI.NewProc("GetIpForwardTable")
	procGetBestRoute      = modIPhlpAPI.NewProc("GetBestRoute")
)

func queryWindowsForwardTable(wantIfIdx uint32, srcIP net.IP) string {
	size := uint32(4096)
	for attempt := 0; attempt < 3; attempt++ {
		buf := make([]byte, size)
		r1, _, _ := procGetIPForwardTable.Call(
			uintptr(unsafe.Pointer(&buf[0])),
			uintptr(unsafe.Pointer(&size)),
			0,
		)
		if r1 == 0 {
			return parseWindowsMIBForwardTable(buf, wantIfIdx, srcIP)
		}
		if r1 != 122 || size == 0 || size > 4*1024*1024 {
			return ""
		}
	}
	return ""
}

func queryWindowsBestRoute(srcIP net.IP) string {
	var srcDWORD uint32
	if srcIP != nil {
		if v4 := srcIP.To4(); v4 != nil {
			srcDWORD = binary.LittleEndian.Uint32(v4)
		}
	}
	destDWORD := binary.LittleEndian.Uint32([]byte{1, 1, 1, 1})
	var row [14]uint32
	r1, _, _ := procGetBestRoute.Call(
		uintptr(destDWORD),
		uintptr(srcDWORD),
		uintptr(unsafe.Pointer(&row[0])),
	)
	if r1 != 0 {
		return ""
	}
	var b [4]byte
	binary.LittleEndian.PutUint32(b[:], row[3])
	gw := net.IPv4(b[0], b[1], b[2], b[3])
	if isValidGatewayIP(gw, srcIP) {
		return gw.String()
	}
	return ""
}

func detectGatewayForSourceOS(srcIP net.IP) string {
	var wantIfIdx uint32
	if srcIP != nil {
		if _, idx := findInterfaceForIP(srcIP); idx > 0 {
			wantIfIdx = uint32(idx)
		}
	}
	if gw := queryWindowsForwardTable(wantIfIdx, srcIP); gw != "" {
		return gw
	}
	if gw := queryWindowsBestRoute(srcIP); gw != "" {
		return gw
	}
	out, err := exec.Command("route", "print", "-4", "0.0.0.0").Output()
	if err == nil {
		if gw := parseWindowsRoutePrint(string(out), srcIP); gw != "" {
			return gw
		}
	}
	return ""
}

func detectDefaultGatewayOS() string {
	return detectGatewayForSourceOS(nil)
}
