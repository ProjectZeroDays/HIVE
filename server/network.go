package server

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type networkComponentStatus struct {
	Enabled       bool   `json:"enabled"`
	Installed     bool   `json:"installed"`
	Running       bool   `json:"running"`
	SocksAddress  string `json:"socks_address,omitempty"`
	ListenAddress string `json:"listen_address,omitempty"`
	BackendState  string `json:"backend_state,omitempty"`
	AuthURL       string `json:"auth_url,omitempty"`
}

type TransportSettings struct {
	TorEnabled              bool
	TorOnionEnabled         bool
	DNSCryptEnabled         bool
	DNSCryptResolver        string
	RequireReverseDNS       bool
	RequireNoLogging        bool
	RequireDNSSEC           bool
	CloudflareTunnelEnabled bool
	TailscaleEnabled        bool
	GlobalProxy             string
}

type NetworkConflict struct {
	Code   string   `json:"code"`
	Fields []string `json:"fields"`
	Title  string   `json:"title"`
	Reason string   `json:"reason"`
}

type DNSCryptResolverProfile struct {
	Name         string `json:"name"`
	ServerName   string `json:"server_name"`
	Transport    string `json:"transport"`
	ReverseDNS   bool   `json:"reverse_dns"`
	NoLogging    bool   `json:"no_logging"`
	DNSSEC       bool   `json:"dnssec"`
	OnionSupport bool   `json:"onion_support"`
	RelaySupport bool   `json:"relay_support"`
}

var dnsCryptResolverProfiles = map[string]DNSCryptResolverProfile{
	"cloudflare": {
		Name: "Cloudflare", ServerName: "cloudflare", Transport: "DNSCrypt / HTTPS",
		ReverseDNS: false, NoLogging: true, DNSSEC: true, RelaySupport: true,
	},
	"quad9": {
		Name: "Quad9", ServerName: "quad9-dnscrypt-ip4-filter-prc", Transport: "DNSCrypt",
		ReverseDNS: false, NoLogging: true, DNSSEC: true, RelaySupport: true,
	},
}

func ValidateTransportSettings(s TransportSettings) []NetworkConflict {
	var conflicts []NetworkConflict

	if s.TorEnabled && s.TailscaleEnabled {
		conflicts = append(conflicts, NetworkConflict{
			Code: "TOR_TAILSCALE_CONFLICT", Fields: []string{"tor_enabled", "tailscale_enabled"},
			Title:  "Tor and Tailscale cannot both be route providers",
			Reason: "Both tools replace the outbound route. Combining them makes route ownership ambiguous and can bypass or contradict the selected isolation mode.",
		})
	}
	if s.TorEnabled && strings.TrimSpace(s.GlobalProxy) != "" {
		conflicts = append(conflicts, NetworkConflict{
			Code: "TOR_PROXY_CONFLICT", Fields: []string{"tor_enabled", "global_proxy"},
			Title:  "Tor and a global proxy cannot be combined",
			Reason: "Tor and an upstream proxy are competing route providers. HIVE requires one explicit outbound route to avoid split or accidental bypass behavior.",
		})
	}
	if s.DNSCryptEnabled && (s.TorEnabled || s.TorOnionEnabled) {
		conflicts = append(conflicts, NetworkConflict{
			Code: "DNSCRYPT_TOR_CONFLICT", Fields: []string{"dnscrypt_enabled", "tor_enabled", "tor_onion_enabled"},
			Title:  "DNSCrypt and Tor/Onion routes cannot run together in this mode",
			Reason: "Public DNSCrypt/DoH resolvers are clearnet DNS providers. Combining them with Tor/onion resolution can leak DNS metadata or fail to resolve onion names through the Tor route.",
		})
	}
	if s.CloudflareTunnelEnabled && (s.TorEnabled || s.TorOnionEnabled) {
		conflicts = append(conflicts, NetworkConflict{
			Code: "TUNNEL_TOR_CONFLICT", Fields: []string{"cloudflare_tunnel_enabled", "tor_enabled", "tor_onion_enabled"},
			Title:  "Cloudflare Tunnel conflicts with Tor/Onion isolation",
			Reason: "A Cloudflare quick tunnel exposes HIVE through a public clearnet edge endpoint. This conflicts with a Tor/onion isolation posture.",
		})
	}
	if s.DNSCryptEnabled {
		profile, ok := dnsCryptResolverProfiles[strings.ToLower(strings.TrimSpace(s.DNSCryptResolver))]
		if !ok {
			conflicts = append(conflicts, NetworkConflict{
				Code: "DNSCRYPT_RESOLVER_UNKNOWN", Fields: []string{"dnscrypt_enabled", "dnscrypt_resolver"},
				Title:  "The selected DNSCrypt resolver is not recognized",
				Reason: "Unknown public resolvers cannot be admitted because HIVE cannot verify their transport and privacy capabilities.",
			})
		} else {
			missing := []string{}
			if s.RequireReverseDNS && !profile.ReverseDNS {
				missing = append(missing, "reverse DNS/PTR")
			}
			if s.RequireNoLogging && !profile.NoLogging {
				missing = append(missing, "no-logging")
			}
			if s.RequireDNSSEC && !profile.DNSSEC {
				missing = append(missing, "DNSSEC")
			}
			if len(missing) > 0 {
				conflicts = append(conflicts, NetworkConflict{
					Code:   "DNSCRYPT_CAPABILITY_MISMATCH",
					Fields: []string{"dnscrypt_enabled", "dnscrypt_resolver", "dnscrypt_require_reverse_dns", "dnscrypt_require_nolog", "dnscrypt_require_dnssec"},
					Title:  "DNSCrypt resolver does not meet every selected requirement",
					Reason: fmt.Sprintf("%s does not advertise the selected capabilities: %s.", profile.Name, strings.Join(missing, ", ")),
				})
			}
		}
	}
	return conflicts
}

func tcpReachable(address string, timeout time.Duration) bool {
	if address == "" {
		return false
	}
	conn, err := net.DialTimeout("tcp", address, timeout)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

func (s *Server) networkStatus(w http.ResponseWriter, r *http.Request) {
	torAddress := settingString(s.m.pg, "network_tor_socks_address", "127.0.0.1:9050")
	dnsAddress := settingString(s.m.pg, "network_dnscrypt_listen_address", "127.0.0.1:5353")
	tunnelURL := settingString(s.m.pg, "network_cloudflare_tunnel_url", "")
	resolver := settingString(s.m.pg, "network_dnscrypt_resolver", "cloudflare")
	profile, profileKnown := dnsCryptResolverProfiles[resolver]

	torInstalled := execLookPath("tor")
	dnsInstalled := execLookPath("dnscrypt-proxy")
	tailscaleInstalled := execLookPath("tailscale")
	cloudflaredInstalled := execLookPath("cloudflared")
	s.networkMu.Lock()
	dnsRunning := s.dnscryptRunning
	tunnelRunning := s.cloudflaredRunning
	s.networkMu.Unlock()
	if dnsRunning {
		dnsRunning = tcpReachable(dnsAddress, 300*time.Millisecond)
	}
	if tunnelRunning {
		tunnelRunning = tunnelURL != ""
	}

	backendState := "Stopped"
	authURL := ""
	if tailscaleInstalled {
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		output, err := exec.CommandContext(ctx, "tailscale", "status", "--json").CombinedOutput()
		if err == nil {
			var status struct {
				BackendState string `json:"BackendState"`
				AuthURL      string `json:"AuthURL"`
			}
			if json.Unmarshal(output, &status) == nil {
				if strings.TrimSpace(status.BackendState) != "" {
					backendState = status.BackendState
				}
				authURL = strings.TrimSpace(status.AuthURL)
			}
		}
	}

	writeJSON(w, 200, map[string]any{
		"tor": networkComponentStatus{
			Enabled:      s.m.pg.GetBool("network_tor_enabled", false),
			Installed:    torInstalled,
			Running:      tcpReachable(torAddress, 300*time.Millisecond),
			SocksAddress: torAddress,
		},
		"dnscrypt": networkComponentStatus{
			Enabled:       s.m.pg.GetBool("network_dnscrypt_enabled", false),
			Installed:     dnsInstalled,
			Running:       tcpReachable(dnsAddress, 300*time.Millisecond),
			ListenAddress: dnsAddress,
		},
		"cloudflare": networkComponentStatus{
			Enabled:   s.m.pg.GetBool("network_cloudflare_tunnel_enabled", false),
			Installed: cloudflaredInstalled,
			Running:   tunnelRunning,
			AuthURL:   tunnelURL,
		},
		"tailscale": networkComponentStatus{
			Enabled:      s.m.pg.GetBool("network_tailscale_enabled", false),
			Installed:    tailscaleInstalled,
			Running:      backendState != "Stopped" && backendState != "",
			BackendState: backendState,
			AuthURL:      authURL,
		},
		"dnscrypt_resolver":       profile,
		"dnscrypt_resolver_known": profileKnown,
	})
}

func execLookPath(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

func (s *Server) reconcileNetworkComponents() error {
	tunnelEnabled := s.m.pg.GetBool("network_cloudflare_tunnel_enabled", false)
	dnsEnabled := s.m.pg.GetBool("network_dnscrypt_enabled", false)
	state := TransportSettings{
		TorEnabled:              s.m.pg.GetBool("network_tor_enabled", false),
		TorOnionEnabled:         s.m.pg.GetBool("network_tor_onion_enabled", false),
		DNSCryptEnabled:         dnsEnabled,
		DNSCryptResolver:        settingString(s.m.pg, "network_dnscrypt_resolver", "cloudflare"),
		RequireReverseDNS:       s.m.pg.GetBool("network_dnscrypt_require_reverse_dns", false),
		RequireNoLogging:        s.m.pg.GetBool("network_dnscrypt_require_nolog", true),
		RequireDNSSEC:           s.m.pg.GetBool("network_dnscrypt_require_dnssec", true),
		CloudflareTunnelEnabled: tunnelEnabled,
		TailscaleEnabled:        s.m.pg.GetBool("network_tailscale_enabled", false),
		GlobalProxy:             s.m.GlobalProxy(),
	}
	if conflicts := ValidateTransportSettings(state); len(conflicts) > 0 {
		return fmt.Errorf("persisted network settings conflict: %s", conflicts[0].Code)
	}

	if tunnelEnabled {
		if err := s.startCloudflareTunnel(); err != nil {
			return err
		}
	} else {
		s.stopCloudflareTunnel()
	}
	if dnsEnabled {
		if err := s.startDNSCrypt(); err != nil {
			s.stopCloudflareTunnel()
			return err
		}
	} else {
		s.stopDNSCrypt()
	}
	return nil
}

func (s *Server) stopCloudflareTunnel() {
	s.networkMu.Lock()
	cancel := s.cloudflaredCancel
	s.cloudflaredCancel = nil
	s.cloudflaredRunning = false
	s.networkMu.Unlock()
	if cancel != nil {
		cancel()
	}
	_ = s.m.pg.SetSetting("network_cloudflare_tunnel_url", "")
}

func (s *Server) startCloudflareTunnel() error {
	s.networkMu.Lock()
	if s.cloudflaredRunning && s.cloudflaredCancel != nil {
		s.networkMu.Unlock()
		return nil
	}
	s.networkMu.Unlock()

	binary, err := exec.LookPath("cloudflared")
	if err != nil {
		return fmt.Errorf("Cloudflare Tunnel is not installed")
	}
	ctx, cancel := context.WithCancel(s.ctx)
	cmd := exec.CommandContext(ctx, binary, "tunnel", "--no-autoupdate", "--url", "http://127.0.0.1:8787")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		return err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		cancel()
		return err
	}
	if err := cmd.Start(); err != nil {
		cancel()
		return err
	}
	s.networkMu.Lock()
	s.cloudflaredCancel = cancel
	s.cloudflaredRunning = true
	s.networkMu.Unlock()

	pattern := regexp.MustCompile(`https://[a-zA-Z0-9-]+\.trycloudflare\.com`)
	scan := func(r io.Reader) {
		scanner := bufio.NewScanner(r)
		for scanner.Scan() {
			if match := pattern.FindString(scanner.Text()); match != "" {
				_ = s.m.pg.SetSetting("network_cloudflare_tunnel_url", match)
			}
		}
	}
	go scan(stdout)
	go scan(stderr)
	go func() {
		_ = cmd.Wait()
		s.networkMu.Lock()
		s.cloudflaredRunning = false
		s.cloudflaredCancel = nil
		s.networkMu.Unlock()
	}()
	return nil
}

func (s *Server) stopDNSCrypt() {
	s.networkMu.Lock()
	cancel := s.dnscryptCancel
	s.dnscryptCancel = nil
	s.dnscryptRunning = false
	s.networkMu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (s *Server) startDNSCrypt() error {
	s.networkMu.Lock()
	if s.dnscryptRunning && s.dnscryptCancel != nil {
		s.networkMu.Unlock()
		return nil
	}
	s.networkMu.Unlock()

	binary, err := exec.LookPath("dnscrypt-proxy")
	if err != nil {
		return fmt.Errorf("DNSCrypt-Proxy is not installed")
	}
	address := strings.TrimSpace(settingString(s.m.pg, "network_dnscrypt_listen_address", "127.0.0.1:5353"))
	if address == "" {
		address = "127.0.0.1:5353"
	}
	host, port, err := net.SplitHostPort(address)
	if err != nil || host == "" || port == "" {
		return fmt.Errorf("DNSCrypt listen address must use host:port format")
	}
	resolver := settingString(s.m.pg, "network_dnscrypt_resolver", "cloudflare")
	profile, ok := dnsCryptResolverProfiles[resolver]
	if !ok {
		return fmt.Errorf("the selected DNSCrypt resolver is not recognized")
	}

	runtimeDir := filepath.Join(s.m.dir, "runtime", "network")
	if err := os.MkdirAll(runtimeDir, 0o755); err != nil {
		return err
	}
	configPath := filepath.Join(runtimeDir, "dnscrypt-proxy.toml")
	config := fmt.Sprintf(`listen_addresses = ['%s:%s']
server_names = ['%s']
require_dnssec = %t
require_nolog = %t
require_nofilter = false
timeout = 5000
keepalive = 30
cache = true

[sources]
  [sources.'public-resolvers']
  urls = ['https://raw.githubusercontent.com/DNSCrypt/dnscrypt-resolvers/master/v3/public-resolvers.md', 'https://download.dnscrypt.info/resolvers-list/v3/public-resolvers.md']
  cache_file = '%s'
  minisign_key = 'RWQf6LRCGA9i53mlYecO4IzT51TGPpvWucNSCh1CBM0QTaLn73Y7GFO3'
  refresh_delay = 72
`,
		host, port, profile.ServerName,
		s.m.pg.GetBool("network_dnscrypt_require_dnssec", true),
		s.m.pg.GetBool("network_dnscrypt_require_nolog", true),
		filepath.Join(runtimeDir, "public-resolvers.md"),
	)
	if err := os.WriteFile(configPath, []byte(config), 0o600); err != nil {
		return err
	}

	ctx, cancel := context.WithCancel(s.ctx)
	cmd := exec.CommandContext(ctx, binary, "-config", configPath)
	if err := cmd.Start(); err != nil {
		cancel()
		return err
	}
	s.networkMu.Lock()
	s.dnscryptCancel = cancel
	s.dnscryptRunning = true
	s.networkMu.Unlock()
	go func() {
		_ = cmd.Wait()
		s.networkMu.Lock()
		s.dnscryptRunning = false
		s.dnscryptCancel = nil
		s.networkMu.Unlock()
	}()
	return nil
}

func (s *Server) tailscaleLogin(w http.ResponseWriter, r *http.Request) {
	tailscale, err := exec.LookPath("tailscale")
	if err != nil {
		writeErr(w, 400, "Tailscale is not installed; run setup.py --install-tailscale")
		return
	}
	acceptDNS := s.m.pg.GetBool("network_tailscale_accept_dns", true)
	acceptRoutes := s.m.pg.GetBool("network_tailscale_accept_routes", false)
	args := []string{"up"}
	if acceptDNS {
		args = append(args, "--accept-dns=true")
	} else {
		args = append(args, "--accept-dns=false")
	}
	if acceptRoutes {
		args = append(args, "--accept-routes=true")
	} else {
		args = append(args, "--accept-routes=false")
	}

	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	output, commandErr := exec.CommandContext(ctx, tailscale, args...).CombinedOutput()
	text := strings.TrimSpace(string(output))
	if commandErr != nil && text == "" {
		writeErr(w, 500, "Tailscale login failed: "+commandErr.Error())
		return
	}

	re := regexp.MustCompile(`https://login\.tailscale\.com/[^\s]+`)
	authURL := ""
	if match := re.FindString(text); match != "" {
		authURL = strings.TrimRight(match, ".,)")
	}
	message := "Tailscale login command completed"
	if authURL != "" {
		message = "Open the Tailscale authorization page"
	}
	writeJSON(w, 200, map[string]any{
		"auth_url":      authURL,
		"backend_state": "NeedsLogin",
		"message":       message,
	})
}
