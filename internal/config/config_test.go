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
