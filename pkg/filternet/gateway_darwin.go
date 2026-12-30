package filternet

import (
	"net"
	"os/exec"
)

func detectGatewayForSourceOS(srcIP net.IP) string {
	if srcIP != nil {
		if ifName, _ := findInterfaceForIP(srcIP); ifName != "" {
			out, err := exec.Command("route", "-n", "get", "-ifscope", ifName, "default").Output()
			if err == nil {
				if gw := parseDarwinRouteGet(string(out)); gw != "" {
					return gw
				}
			}
		}
	}
	return detectDefaultGatewayOS()
}

func detectDefaultGatewayOS() string {
	out, err := exec.Command("route", "-n", "get", "default").Output()
	if err != nil {
		return ""
	}
	return parseDarwinRouteGet(string(out))
}
