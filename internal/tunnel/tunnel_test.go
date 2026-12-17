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

func TestQuickRouteRecovery(t *testing.T) {
	var route quickRoute
	const url = "https://one-two-three-four.trycloudflare.com"
	for _, step := range []struct{ line, want string }{
		{"| " + url + " |", ""},
		{"Registered tunnel connection connIndex=0 protocol=http2", url},
		{"Registered tunnel connection connIndex=1", url},
		{"Connection terminated connIndex=0", url},
		{"Retrying connection in 1s connIndex=0", url},
		{"Failed to serve tunnel connection connIndex=1", ""},
		{"Retrying connection in 2s connIndex=1", ""},
		{"Registered tunnel connection connIndex=1", url},
		{"Connection terminated", ""},
		{"Registered tunnel connection", url},
		{"Connection terminated connIndex=0", ""},
	} {
		if got := route.observe(step.line); got != step.want {
			t.Errorf("%q returned %q, want %q", step.line, got, step.want)
		}
	}
	var next quickRoute
	if next.observe("Registered tunnel connection connIndex=0") != "" {
		t.Fatal("reused old hostname")
	}
	if next.observe("| "+url+" |") != url {
		t.Fatal("registration before URL lost")
	}
}
