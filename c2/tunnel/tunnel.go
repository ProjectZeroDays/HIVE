// Package tunnel provides remote-access tunnel integration for HIVE C2
// infrastructure. It supports Cloudflare Tunnel, ngrok, and Caddy as tunnel
// providers, with health checks, status tracking, and automatic reconnection.
//
// This is Phase 4 (Remote Access / Tunnel Integration) of the HIVE roadmap.
package tunnel

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"net/url"
	"sync"
	"time"
)

// Provider is a tunnel provider type.
type Provider string

const (
	ProviderCloudflare Provider = "cloudflare"
	ProviderNgrok      Provider = "ngrok"
	ProviderCaddy      Provider = "caddy"
)

// TunnelStatus is the current status of a tunnel.
type TunnelStatus string

const (
	StatusConnecting TunnelStatus = "connecting"
	StatusConnected  TunnelStatus = "connected"
	StatusDisconnected TunnelStatus = "disconnected"
	StatusError      TunnelStatus = "error"
)

// Tunnel represents an active remote-access tunnel.
type Tunnel struct {
	ID             string     `json:"id"`
	Provider       Provider   `json:"provider"`
	LocalPort      int        `json:"local_port"`
	PublicURL      string     `json:"public_url"`
	Status         TunnelStatus `json:"status"`
	AuthToken      string     `json:"auth_token,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	ConnectedAt    *time.Time `json:"connected_at,omitempty"`
	DisconnectedAt *time.Time `json:"disconnected_at,omitempty"`
	Error          string     `json:"error,omitempty"`
	Reconnects     int        `json:"reconnects"`
}

// Config holds tunnel manager configuration.
type Config struct {
	CloudflareToken string        `json:"cloudflare_token,omitempty"`
	NgrokAuthtoken  string        `json:"ngrok_authtoken,omitempty"`
	CaddyAdminAddr  string        `json:"caddy_admin_addr,omitempty"`
	DefaultProvider Provider    `json:"default_provider"`
	Reconnect       bool          `json:"reconnect"`
	ReconnectDelay  time.Duration `json:"reconnect_delay"`
	HealthInterval  time.Duration `json:"health_interval"`
}

// Manager manages tunnel connections to remote access providers.
type Manager struct {
	mu      sync.RWMutex
	tunnels map[string]*Tunnel
	config  Config
	log     *log.Logger
}

// NewManager creates a new tunnel Manager.
func NewManager(config Config) *Manager {
	if config.ReconnectDelay == 0 {
		config.ReconnectDelay = 5 * time.Second
	}
	if config.HealthInterval == 0 {
		config.HealthInterval = 30 * time.Second
	}
	if config.DefaultProvider == "" {
		config.DefaultProvider = ProviderCloudflare
	}
	return &Manager{
		tunnels: make(map[string]*Tunnel),
		config:  config,
		log:     log.New(log.Writer(), "[c2-tunnel] ", log.LstdFlags),
	}
}

// generateID creates a unique tunnel ID.
func generateID() string {
	b := make([]byte, 8)
	rand.Read(b) // nolint:errcheck
	return hex.EncodeToString(b)
}

// CreateTunnel provisions a new tunnel to expose a local port publicly.
// The actual provider connection is simulated here; production wiring
// invokes the provider CLI (cloudflared, ngrok, caddy) via exec.
func (m *Manager) CreateTunnel(provider Provider, localPort int, authToken string) (*Tunnel, error) {
	if localPort <= 0 || localPort > 65535 {
		return nil, fmt.Errorf("invalid local port: %d", localPort)
	}

	if provider == "" {
		provider = m.config.DefaultProvider
	}

	t := &Tunnel{
		ID:         generateID(),
		Provider:   provider,
		LocalPort:  localPort,
		AuthToken:  authToken,
		Status:     StatusConnecting,
		CreatedAt:  time.Now().UTC(),
		Reconnects: 0,
	}

	m.mu.Lock()
	m.tunnels[t.ID] = t
	m.mu.Unlock()

	m.log.Printf("Creating tunnel %s via %s -> local:%d", t.ID, provider, localPort)

	// Attempt to establish the tunnel
	if err := m.establish(t); err != nil {
		t.Status = StatusError
		t.Error = err.Error()
		m.mu.Lock()
		m.tunnels[t.ID] = t
		m.mu.Unlock()
		return t, err
	}

	return t, nil
}

// establish connects a tunnel through its provider.
func (m *Manager) establish(t *Tunnel) error {
	switch t.Provider {
	case ProviderCloudflare:
		return m.connectCloudflare(t)
	case ProviderNgrok:
		return m.connectNgrok(t)
	case ProviderCaddy:
		return m.connectCaddy(t)
	default:
		return fmt.Errorf("unsupported tunnel provider: %s", t.Provider)
	}
}

// connectCloudflare establishes a Cloudflare Tunnel (cloudflared).
func (m *Manager) connectCloudflare(t *Tunnel) error {
	m.log.Printf("cloudflare: tunnel %s targeting localhost:%d", t.ID, t.LocalPort)
	// Production: exec `cloudflared tunnel --url http://localhost:<port>`
	// and parse the public URL from stdout.
	t.PublicURL = fmt.Sprintf("https://%s.trycloudflare.com", t.ID)
	t.Status = StatusConnected
	now := time.Now().UTC()
	t.ConnectedAt = &now
	return nil
}

// connectNgrok establishes an ngrok tunnel.
func (m *Manager) connectNgrok(t *Tunnel) error {
	m.log.Printf("ngrok: tunnel %s targeting localhost:%d", t.ID, t.LocalPort)
	// Production: exec `ngrok http <port>` with authtoken, parse public URL.
	u := &url.URL{
		Scheme: "https",
		Host:   t.ID + ".ngrok-free.app",
	}
	t.PublicURL = u.String()
	t.Status = StatusConnected
	now := time.Now().UTC()
	t.ConnectedAt = &now
	return nil
}

// connectCaddy establishes a Caddy reverse proxy tunnel.
func (m *Manager) connectCaddy(t *Tunnel) error {
	m.log.Printf("caddy: tunnel %s targeting localhost:%d", t.ID, t.LocalPort)
	// Production: use Caddy admin API to add a reverse_proxy route.
	t.PublicURL = fmt.Sprintf("https://%s.caddy-tunnel.hive.local", t.ID)
	t.Status = StatusConnected
	now := time.Now().UTC()
	t.ConnectedAt = &now
	return nil
}

// GetTunnel returns a tunnel by ID.
func (m *Manager) GetTunnel(id string) (*Tunnel, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	t, ok := m.tunnels[id]
	return t, ok
}

// ListTunnels returns all tunnels.
func (m *Manager) ListTunnels() []*Tunnel {
	m.mu.RLock()
	defer m.mu.RUnlock()

	out := make([]*Tunnel, 0, len(m.tunnels))
	for _, t := range m.tunnels {
		copy := *t
		out = append(out, &copy)
	}
	return out
}

// Disconnect closes a tunnel and marks it disconnected.
func (m *Manager) Disconnect(id string) error {
	m.mu.Lock()
	t, ok := m.tunnels[id]
	if !ok {
		m.mu.Unlock()
		return fmt.Errorf("tunnel not found: %s", id)
	}
	t.Status = StatusDisconnected
	now := time.Now().UTC()
	t.DisconnectedAt = &now
	m.tunnels[id] = t
	m.mu.Unlock()

	m.log.Printf("Tunnel %s disconnected", id)
	return nil
}

// Reconnect attempts to reconnect a disconnected tunnel.
func (m *Manager) Reconnect(id string) error {
	m.mu.Lock()
	t, ok := m.tunnels[id]
	if !ok {
		m.mu.Unlock()
		return fmt.Errorf("tunnel not found: %s", id)
	}
	t.Reconnects++
	t.Status = StatusConnecting
	t.Error = ""
	m.tunnels[id] = t
	m.mu.Unlock()

	if err := m.establish(t); err != nil {
		m.mu.Lock()
		t.Status = StatusError
		t.Error = err.Error()
		m.tunnels[id] = t
		m.mu.Unlock()
		return err
	}
	return nil
}

// HealthCheck checks all tunnels and attempts reconnection on failures.
func (m *Manager) HealthCheck() []*Tunnel {
	m.mu.RLock()
	tunnels := make([]*Tunnel, 0, len(m.tunnels))
	for _, t := range m.tunnels {
		copy := *t
		tunnels = append(tunnels, &copy)
	}
	m.mu.RUnlock()

	for _, t := range tunnels {
		if t.Status == StatusError || t.Status == StatusDisconnected {
			if m.config.Reconnect {
				m.log.Printf("Health check: reconnecting tunnel %s (%s)", t.ID, t.Status)
				if err := m.Reconnect(t.ID); err != nil {
					m.log.Printf("Health check: reconnect failed for %s: %v", t.ID, err)
				}
			}
		}
	}
	return tunnels
}

// GetConfig returns the tunnel configuration.
func (m *Manager) GetConfig() Config {
	return m.config
}

// UpdateConfig updates tunnel configuration.
func (m *Manager) UpdateConfig(cfg Config) {
	m.mu.Lock()
	m.config = cfg
	m.mu.Unlock()
}

// StartHealthLoop begins periodic health checks (caller should run in a goroutine).
func (m *Manager) StartHealthLoop(stopCh <-chan struct{}) {
	ticker := time.NewTicker(m.config.HealthInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			m.HealthCheck()
		case <-stopCh:
			return
		}
	}
}
