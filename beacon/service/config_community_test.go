//go:build !enterprise

package service

import "testing"

// TestCommunityConfigTemplate keeps the Community configs aligned with the
// transport policy: Unix Socket only, no TLS.
func TestCommunityConfigTemplate(t *testing.T) {
	t.Setenv("BEACON_PUBLIC_BASE_URL", "https://beacon.example.com")

	for _, path := range []string{
		"../configs/config.toml",
		"../configs/config.dev.toml",
	} {
		t.Run(path, func(t *testing.T) {
			cfg, err := NewConfig(path)
			if err != nil {
				t.Fatalf("NewConfig(%s): %v", path, err)
			}
			if cfg.Control.UnixSocket == "" {
				t.Fatal("Control.UnixSocket is empty")
			}
			if cfg.AgentInstall.ControlSocket == "" {
				t.Fatal("AgentInstall.ControlSocket is empty")
			}
			if cfg.Control.TLS.Enable || cfg.AgentInstall.TLSEnable {
				t.Fatal("Community config must not enable TLS")
			}
		})
	}
}
