package main

import "testing"

func TestUpgradeSettings(t *testing.T) {
	for _, k := range []string{"PASSPHRASE", "ICE_SERVERS"} {
		t.Setenv("CINELINK_"+k, "legacy")
		t.Setenv("FILM2GETHER_"+k, "")
		if setting(k) != "legacy" {
			t.Fatal(k, "lost fallback")
		}
		t.Setenv("FILM2GETHER_"+k, "new")
		if setting(k) != "new" {
			t.Fatal(k, "lost priority")
		}
	}
}
