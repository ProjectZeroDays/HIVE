package server

import (
	"testing"
)

func TestValidateTransportSettingsRejectsDNSCryptTor(t *testing.T) {
	conflicts := ValidateTransportSettings(TransportSettings{
		DNSCryptEnabled:  true,
		DNSCryptResolver: "cloudflare",
		RequireNoLogging: true,
		RequireDNSSEC:    true,
		TorEnabled:       true,
	})
	if !hasNetworkConflict(conflicts, "DNSCRYPT_TOR_CONFLICT") {
		t.Fatalf("expected DNSCRYPT_TOR_CONFLICT, got %#v", conflicts)
	}
}

func TestValidateTransportSettingsRejectsTunnelTor(t *testing.T) {
	conflicts := ValidateTransportSettings(TransportSettings{
		CloudflareTunnelEnabled: true,
		TorOnionEnabled:         true,
	})
	if !hasNetworkConflict(conflicts, "TUNNEL_TOR_CONFLICT") {
		t.Fatalf("expected TUNNEL_TOR_CONFLICT, got %#v", conflicts)
	}
}

func TestValidateTransportSettingsRejectsResolverMismatch(t *testing.T) {
	conflicts := ValidateTransportSettings(TransportSettings{
		DNSCryptEnabled:   true,
		DNSCryptResolver:  "cloudflare",
		RequireReverseDNS: true,
	})
	if !hasNetworkConflict(conflicts, "DNSCRYPT_CAPABILITY_MISMATCH") {
		t.Fatalf("expected DNSCRYPT_CAPABILITY_MISMATCH, got %#v", conflicts)
	}
}

func TestValidateTransportSettingsAllowsCompatibleCloudflareDNS(t *testing.T) {
	conflicts := ValidateTransportSettings(TransportSettings{
		DNSCryptEnabled:  true,
		DNSCryptResolver: "cloudflare",
		RequireNoLogging: true,
		RequireDNSSEC:    true,
	})
	if len(conflicts) != 0 {
		t.Fatalf("expected compatible settings, got %#v", conflicts)
	}
}

func hasNetworkConflict(conflicts []NetworkConflict, code string) bool {
	for _, conflict := range conflicts {
		if conflict.Code == code {
			return true
		}
	}
	return false
}

func TestValidateTransportSettingsRejectsOnionTailscale(t *testing.T) {
	conflicts := ValidateTransportSettings(TransportSettings{
		TorOnionEnabled:  true,
		TailscaleEnabled: true,
	})
	if !hasNetworkConflict(conflicts, "TOR_TAILSCALE_CONFLICT") {
		t.Fatalf("expected TOR_TAILSCALE_CONFLICT for onion+tailscale, got %#v", conflicts)
	}
}

func TestValidateTransportSettingsRejectsOnionGlobalProxy(t *testing.T) {
	conflicts := ValidateTransportSettings(TransportSettings{
		TorOnionEnabled: true,
		GlobalProxy:     "http://127.0.0.1:8080",
	})
	if !hasNetworkConflict(conflicts, "TOR_PROXY_CONFLICT") {
		t.Fatalf("expected TOR_PROXY_CONFLICT for onion+proxy, got %#v", conflicts)
	}
}

func TestValidateTransportSettingsOnionAloneIsAllowed(t *testing.T) {
	conflicts := ValidateTransportSettings(TransportSettings{
		TorOnionEnabled: true,
	})
	if len(conflicts) != 0 {
		t.Fatalf("expected no conflicts for onion alone, got %#v", conflicts)
	}
}
