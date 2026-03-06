package limautil

import (
	"bytes"
	"encoding/json"
)

// network interface for shared network in the virtual machine.
const NetInterface = "col0"

// network metric for the route
const NetMetric = 300

// IPAddress returns the ip address for profile.
// It returns the PTP address if networking is enabled or falls back to 127.0.0.1.
// It is guaranteed to return a value.
//
// TODO: unnecessary round-trip is done to get instance details from Lima.
func IPAddress(profileID string) string {
	const fallback = "127.0.0.1"
	instance, err := getInstance(profileID)
	if err != nil {
		return fallback
	}

	if len(instance.Network) > 0 {
		for _, n := range instance.Network {
			if n.Interface == NetInterface {
				return getIPAddress(profileID, n.Interface)
			}
		}
	}

	return fallback
}

// InternalIPAddress returns the internal IP address for the profile.
func InternalIPAddress(profileID string) string {
	return getIPAddress(profileID, "eth0")
}

func getIPAddress(profileID, interfaceName string) string {
	var buf bytes.Buffer
	cmd := Limactl("shell", profileID, "ip", "-j", "-4", "addr", "show", interfaceName)
	cmd.Stderr = nil
	cmd.Stdout = &buf

	if err := cmd.Run(); err != nil {
		return ""
	}

	return parseIPAddress(buf.Bytes())
}

func parseIPAddress(jsonOutput []byte) string {
	var info []struct {
		AddrInfo []struct {
			Local string `json:"local"`
		} `json:"addr_info"`
	}
	if err := json.Unmarshal(jsonOutput, &info); err != nil {
		return ""
	}
	if len(info) > 0 && len(info[0].AddrInfo) > 0 {
		return info[0].AddrInfo[0].Local
	}
	return ""
}
