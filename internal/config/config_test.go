package config

import (
	"testing"
)

func TestConfigValidate_LoopbackOnly(t *testing.T) {
	cfg := Default(t.TempDir())
	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected default config to be valid, got: %v", err)
	}

	invalidAddrs := []string{
		"0.0.0.0:8787",
		"[::]:8787",
		"192.168.0.69:8787",
		"100.64.0.1:8787",
		"localhost:8787", // must be explicit loopback IP
		"127.0.0.1",      // missing port
	}
	for _, addr := range invalidAddrs {
		c := Default(t.TempDir())
		c.ListenAddr = addr
		if err := c.Validate(); err == nil {
			t.Errorf("expected listen_addr %q to be rejected", addr)
		}
	}
}

func TestConfigValidate_StateDir(t *testing.T) {
	c := Default("")
	if err := c.Validate(); err == nil {
		t.Error("expected empty state_dir to be rejected")
	}
	c = Default("relative/state")
	if err := c.Validate(); err == nil {
		t.Error("expected relative state_dir to be rejected")
	}
}

func TestConfigValidate_AllowedOrigins(t *testing.T) {
	c := Default(t.TempDir())
	c.AllowedOrigins = []string{
		"https://hp.tailnet.ts.net",
		"https://hp.tailnet.ts.net:8443",
		"https://[::1]",
		"https://[::1]:8443",
		"https://[fd7a:115c:a1e0::1]:443",
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("expected canonical https/IPv6 origins to pass: %v", err)
	}

	badProd := []string{
		"http://hp.tailnet.ts.net",
		"https://hp.tailnet.ts.net/",
		"https://hp.tailnet.ts.net/app",
		"https://hp.tailnet.ts.net?x=1",
		"https://hp.tailnet.ts.net#frag",
		"https://user:pass@hp.tailnet.ts.net",
		"https:hp.tailnet.ts.net",
		"https://:443",
		"https://example.com:",
		"https://example.com:0",
		"https://example.com:65536",
		"https://example.com:99999",
		"https://example.com:abc",
		"https://[not-ip]:443",
		"://invalid",
	}
	for _, orig := range badProd {
		c2 := Default(t.TempDir())
		c2.AllowedOrigins = []string{orig}
		if err := c2.Validate(); err == nil {
			t.Errorf("expected prod allowed_origin %q to be rejected", orig)
		}
	}
}
