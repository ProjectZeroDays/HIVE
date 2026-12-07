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
