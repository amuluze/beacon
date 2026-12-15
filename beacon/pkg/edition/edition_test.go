package edition

import "testing"

// TestNewPolicySelectsBuildEdition 锁定默认构建与 enterprise 构建的版本策略：
// 默认 Community 只允许单 Agent、Unix Socket；Enterprise 构建在未加载授权前
// 只提供多机传输能力，不授予任何付费 capability。
func TestNewPolicySelectsBuildEdition(t *testing.T) {
	policy := NewPolicy()
	if policy == nil {
		t.Fatal("NewPolicy returned nil")
	}

	switch policy.Edition() {
	case Community:
		if got := policy.MaxAgents(); got != 1 {
			t.Fatalf("community MaxAgents = %d, want 1", got)
		}
		if !policy.AllowTransport(TransportSocket, false) {
			t.Fatal("community must allow the unix socket transport")
		}
		if policy.AllowTransport(TransportTCP, false) || policy.AllowTransport(TransportTCP, true) {
			t.Fatal("community must reject the TCP transport")
		}
		if !policy.AllowAgent("agent-a", false, 0) {
			t.Fatal("community must allow the first agent")
		}
		if policy.AllowAgent("agent-b", false, 1) {
			t.Fatal("community must reject a second new agent")
		}
		if !policy.AllowAgent("agent-a", true, 1) {
			t.Fatal("community must allow a known agent to reconnect")
		}
	case Enterprise:
		if got := policy.MaxAgents(); got != UnlimitedAgents {
			t.Fatalf("enterprise MaxAgents = %d, want %d", got, UnlimitedAgents)
		}
		if !policy.AllowTransport(TransportTCP, false) {
			t.Fatal("enterprise must allow the TCP transport")
		}
		if !policy.AllowAgent("agent-b", false, 1) {
			t.Fatal("enterprise must allow additional agents")
		}
	default:
		t.Fatalf("unknown edition %q", policy.Edition())
	}
}
