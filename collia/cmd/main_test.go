package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIsColliaDaemonCommand(t *testing.T) {
	tests := []struct {
		name string
		argv []string
		want bool
	}{
		{name: "systemd daemon", argv: []string{"/usr/sbin/collia", "daemon", "-c", "/etc/collia/config.yml"}, want: true},
		{name: "relative daemon", argv: []string{"collia", "daemon"}, want: true},
		{name: "run subcommand", argv: []string{"/usr/sbin/collia", "run"}, want: false},
		{name: "remove subcommand", argv: []string{"/usr/sbin/collia", "remove"}, want: false},
		{name: "shell wrapper", argv: []string{"bash", "-c", "/usr/sbin/collia daemon -c /etc/collia/config.yml"}, want: false},
		{name: "single arg", argv: []string{"collia"}, want: false},
		{name: "empty", argv: nil, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isColliaDaemonCommand(tt.argv); got != tt.want {
				t.Fatalf("isColliaDaemonCommand(%q) = %v, want %v", tt.argv, got, tt.want)
			}
		})
	}
}

// 重复安装时以 systemd 单元文件是否存在判定「已安装」，据此走幂等分支。
func TestUnitFileExists(t *testing.T) {
	path := filepath.Join(t.TempDir(), "collia.service")
	if unitFileExists(path) {
		t.Fatal("missing unit file reported as existing")
	}
	if err := os.WriteFile(path, []byte("[Unit]\n"), 0o600); err != nil {
		t.Fatalf("write unit file: %v", err)
	}
	if !unitFileExists(path) {
		t.Fatal("existing unit file not detected")
	}
}

func TestScanConfig(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want string
	}{
		{"short flag", []string{"-c", "/tmp/a.yml"}, "/tmp/a.yml"},
		{"long flag", []string{"--config", "/tmp/b.yml"}, "/tmp/b.yml"},
		{"long equals", []string{"--config=/tmp/c.yml"}, "/tmp/c.yml"},
		{"short equals", []string{"-c=/tmp/d.yml"}, "/tmp/d.yml"},
		{"missing value", []string{"--config"}, ""},
		{"unknown only", []string{"--verbose"}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := scanConfig(tc.args); got != tc.want {
				t.Fatalf("scanConfig(%q) = %q, want %q", tc.args, got, tc.want)
			}
		})
	}
}

func TestConfigFromArgsFallsBackToDefault(t *testing.T) {
	if got := configFromArgs(nil); got != defaultCfg {
		t.Fatalf("configFromArgs(nil) = %q, want %q", got, defaultCfg)
	}
	if got := configFromArgs([]string{"-c", "/tmp/x.yml"}); got != "/tmp/x.yml" {
		t.Fatalf("configFromArgs explicit = %q", got)
	}
}

func TestColliaServiceStopWithoutStartIsSafe(t *testing.T) {
	svc := &colliaService{}
	svc.Stop()
}
