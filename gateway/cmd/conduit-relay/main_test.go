package main

import (
	"testing"
	"time"
)

func TestEnvironmentAndFlagPrecedence(t *testing.T) {
	env := map[string]string{
		"CONDUIT_RELAY_TRUST_PROXY":    "172.30.0.2/32",
		"CONDUIT_RELAY_IP_MAX_UNAUTH":  "3",
		"CONDUIT_RELAY_PUMP_BYTE_RATE": "65536",
		"CONDUIT_RELAY_OPEN_TIMEOUT":   "22s",
		"CONDUIT_RELAY_IP_RATE":        "invalid",
	}
	get := func(key string) string { return env[key] }
	if _, _, err := parseConfig(nil, get); err == nil {
		t.Fatal("accepted invalid env")
	}
	addr, c, err := parseConfig([]string{"-ip-rate=1.5"}, get)
	if err != nil || addr != "127.0.0.1:18430" || c.TrustProxy != "172.30.0.2/32" || c.IPRate != 1.5 || c.IPMaxUnauth != 3 || c.PumpByteRate != 65536 || c.OpenTimeout != 22*time.Second || c.MaxActive != 64 {
		t.Fatal(c, err)
	}
	delete(env, "CONDUIT_RELAY_IP_RATE")
	_, c, err = parseConfig([]string{"-trust-proxy=loopback"}, get)
	if err != nil || c.TrustProxy != "loopback" {
		t.Fatal(c, err)
	}
	for _, arg := range []string{"-ip-rate=0", "-auth-timeout=0s", "-max-active=0", "-msg-burst=-1", "-byte-rate=NaN", "-ping-interval=45s"} {
		if _, _, err := parseConfig([]string{arg}, get); err == nil {
			t.Error(arg)
		}
	}
}
