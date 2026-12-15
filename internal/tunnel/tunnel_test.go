package tunnel

import "testing"

func TestQuickTunnelDiscovery(t *testing.T) {
	const origin = "https://one-two-three-four.trycloudflare.com"
	for _, test := range []struct{ line, want string }{
		{"2026-12-14T00:00:00Z INF |  " + origin + "      |", origin},
		{origin + "/", origin},
		{`failed to request quick Tunnel: Post "https://api.trycloudflare.com/tunnel": connect: connection refused`, ""},
		{"INF | https://api.trycloudflare.com |", ""},
		{"ERR previous origin " + origin, ""},
		{"INF | " + origin + "/path |", ""},
	} {
		if got := discover("cloudflared", test.line); got != test.want {
			t.Errorf("discover(%q) = %q, want %q", test.line, got, test.want)
		}
	}
}
