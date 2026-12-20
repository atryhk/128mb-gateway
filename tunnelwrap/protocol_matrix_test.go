package main

import "testing"

// quic/auto 无完整凭据对（quick 形态）立即强制 http2，不等
// watchdog 降级；成对固定隧道保留操作员的显式传输选择。
func TestTunnelProtocolForMatrix(t *testing.T) {
	for _, tc := range []struct {
		proto, token, domain, want string
	}{
		{"quic", "", "", "http2"},
		{"auto", "", "", "http2"},
		{"quic", "tok", "", "http2"},
		{"quic", "", "fixed.example.com", "http2"},
		{"quic", "tok", "x.trycloudflare.com", "http2"},
		{"quic", "tok", "fixed.example.com", "quic"},
		{"auto", "tok", "fixed.example.com", "auto"},
		{"http2", "", "", "http2"},
		{"http2", "tok", "fixed.example.com", "http2"},
	} {
		if got := tunnelProtocolFor(tc.proto, tc.token, tc.domain); got != tc.want {
			t.Errorf("tunnelProtocolFor(%q,%q,%q)=%q want %q",
				tc.proto, tc.token, tc.domain, got, tc.want)
		}
	}
}
