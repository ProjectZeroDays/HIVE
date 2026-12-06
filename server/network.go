package server

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"os/exec"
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

	torInstalled := execLookPath("tor")
	dnsInstalled := execLookPath("dnscrypt-proxy")
	tailscaleInstalled := execLookPath("tailscale")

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
		"tailscale": networkComponentStatus{
			Enabled:      s.m.pg.GetBool("network_tailscale_enabled", false),
			Installed:    tailscaleInstalled,
			Running:      backendState != "Stopped" && backendState != "",
			BackendState: backendState,
			AuthURL:      authURL,
		},
	})
}

func execLookPath(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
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
