package limautil

import (
	"testing"
)

func TestParseIPAddress(t *testing.T) {
	tests := []struct {
		name       string
		jsonOutput string
		want       string
	}{
		{
			name: "single address",
			jsonOutput: `[
				{
					"ifindex": 2,
					"ifname": "eth0",
					"flags": ["BROADCAST","MULTICAST","UP","LOWER_UP"],
					"mtu": 1500,
					"qdisc": "fq_codel",
					"operstate": "UP",
					"group": "default",
					"txqlen": 1000,
					"link_type": "ether",
					"address": "52:54:00:12:34:56",
					"broadcast": "ff:ff:ff:ff:ff:ff",
					"addr_info": [
						{
							"family": "inet",
							"local": "192.168.5.15",
							"prefixlen": 24,
							"scope": "global",
							"dynamic": true,
							"label": "eth0",
							"valid_life_per": 86315,
							"preferred_life_per": 86315
						}
					]
				}
			]`,
			want: "192.168.5.15",
		},
		{
			name: "multiple addresses",
			jsonOutput: `[
				{
					"ifindex": 3,
					"ifname": "col0",
					"addr_info": [
						{
							"family": "inet",
							"local": "192.168.106.2",
							"prefixlen": 24,
							"scope": "global",
							"label": "col0"
						},
						{
							"family": "inet",
							"local": "192.168.106.3",
							"prefixlen": 24,
							"scope": "global",
							"label": "col0:1"
						}
					]
				}
			]`,
			want: "192.168.106.2",
		},
		{
			name:       "empty array",
			jsonOutput: `[]`,
			want:       "",
		},
		{
			name:       "invalid json",
			jsonOutput: `invalid`,
			want:       "",
		},
		{
			name: "no addr_info",
			jsonOutput: `[
				{
					"ifindex": 2,
					"ifname": "eth0",
					"addr_info": []
				}
			]`,
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := parseIPAddress([]byte(tt.jsonOutput)); got != tt.want {
				t.Errorf("parseIPAddress() = %v, want %v", got, tt.want)
			}
		})
	}
}
