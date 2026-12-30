package filternet

import (
	"net"
	"os"
	"os/exec"
	"strings"
)

func detectGatewayForSourceOS(srcIP net.IP) string {
	if srcIP != nil {
		out, err := exec.Command("ip", "-4", "route", "get", "1.1.1.1", "from", srcIP.String()).Output()
		if err == nil {
			fields := strings.Fields(string(out))
			for i := 0; i < len(fields)-1; i++ {
				if fields[i] == "via" {
					if gw := net.ParseIP(fields[i+1]); isValidGatewayIP(gw, srcIP) {
						return gw.To4().String()
					}
				}
			}
		}
	}
	return detectDefaultGatewayOS()
}

func detectDefaultGatewayOS() string {
	f, err := os.Open("/proc/net/route")
	if err != nil {
		return ""
	}
	defer f.Close()
	return parseProcNetRoute(f)
}
