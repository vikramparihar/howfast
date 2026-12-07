package main

import "testing"

func TestClientKey(t *testing.T) {
	cases := []struct {
		name string
		ip   string
		want string
	}{
		{"ipv4 unchanged", "203.0.113.7", "203.0.113.7"},
		{"ipv4-mapped ipv6 is ipv4", "::ffff:203.0.113.7", "203.0.113.7"},
		{"ipv6 grouped by /64", "2405:8100:1234:5678:aaaa:bbbb:cccc:dddd", "2405:8100:1234:5678::/64"},
		{"second address in same /64 shares key", "2405:8100:1234:5678:1111:2222:3333:4444", "2405:8100:1234:5678::/64"},
		{"different /64 gets its own key", "2405:8100:1234:5679::1", "2405:8100:1234:5679::/64"},
		{"unparseable value passes through", "not-an-ip", "not-an-ip"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := clientKey(tc.ip); got != tc.want {
				t.Fatalf("clientKey(%q) = %q, want %q", tc.ip, got, tc.want)
			}
		})
	}
}
