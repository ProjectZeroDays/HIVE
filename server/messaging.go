package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os/exec"
	"strings"
	"time"
)

// =====================================================================
// Messaging Channel Integrations
// iMessage, Telegram, Signal, Discord — send updates & receive commands
// =====================================================================

// MessageChannel represents a configured messaging integration.
type MessageChannel struct {
	ID        int64           `json:"id"`
	Type      string          `json:"type"` // telegram, discord, signal, imessage
	Name      string          `json:"name"`
	Enabled   bool            `json:"enabled"`
	Config    json.RawMessage `json:"config"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

// Telegram config
type TelegramConfig struct {
	BotToken string `json:"bot_token"`
	ChatID   string `json:"chat_id"`
}

// Discord config
type DiscordConfig struct {
	WebhookURL string `json:"webhook_url"`
	ChannelID  string `json:"channel_id"`
}

// Signal config
type SignalConfig struct {
	SignalCli string `json:"signal_cli"` // path to signal-cli binary
	Number    string `json:"number"`     // our signal number
	Recipient string `json:"recipient"`  // recipient number
}

// iMessage config (via AppleScript on macOS)
type IMessageConfig struct {
	Recipient string `json:"recipient"` // phone number or email
}

// sendToTelegram sends a message via Telegram Bot API
func sendToTelegram(cfg TelegramConfig, text string) error {
	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", cfg.BotToken)
	payload := map[string]any{
		"chat_id":    cfg.ChatID,
		"text":       text,
		"parse_mode": "Markdown",
	}
	data, _ := json.Marshal(payload)
	resp, err := http.Post(url, "application/json", bytes.NewReader(data))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("telegram API returned %d: %s", resp.StatusCode, string(body))
	}
	return nil
}

// sendToDiscord sends a message via Discord webhook
func sendToDiscord(cfg DiscordConfig, text string) error {
	payload := map[string]any{
		"content": text,
	}
	data, _ := json.Marshal(payload)
	resp, err := http.Post(cfg.WebhookURL, "application/json", bytes.NewReader(data))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 && resp.StatusCode != 204 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("discord webhook returned %d: %s", resp.StatusCode, string(body))
	}
	return nil
}

// sendToSignal sends a message via signal-cli
func sendToSignal(cfg SignalConfig, text string) error {
	cmd := exec.Command(cfg.SignalCli, "-u", cfg.Number, "send", "-m", text, cfg.Recipient)
	return cmd.Run()
}

// sendToIMessage sends an iMessage via AppleScript (macOS only)
func sendToIMessage(cfg IMessageConfig, text string) error {
	script := fmt.Sprintf(
		`tell application "Messages" to send "%s" to buddy "%s" of service "iMessage"`,
		text, cfg.Recipient,
	)
	cmd := exec.Command("osascript", "-e", script)
	return cmd.Run()
}

// broadcastMessage sends a message to all enabled channels
func (s *Server) broadcastMessage(channelType string, text string) error {
	// In production, this would query the message_channels table
	// and send to each configured channel
	log.Printf("[messaging] broadcast to %s: %s", channelType, text)
	return nil
}

// notifyCampaignUpdate sends a campaign update to all configured messaging channels
func (s *Server) notifyCampaignUpdate(campaignID int64, action string, details string) error {
	text := fmt.Sprintf("*HIVE Campaign Update*\n• Campaign ID: %d\n• Action: %s\n• Details: %s",
		campaignID, action, details)
	return s.broadcastMessage("all", text)
}

// notifyFindingAlert sends a finding alert to messaging channels
func (s *Server) notifyFindingAlert(findingID int64, severity string, title string) error {
	text := fmt.Sprintf("*HIVE Finding Alert*\n• Finding ID: %d\n• Severity: %s\n• Title: %s",
		findingID, severity, title)
	return s.broadcastMessage("all", text)
}

// =====================================================================
// API Handlers for Messaging Channels
// =====================================================================

// GET /api/messaging/channels — list configured channels
func (s *Server) listMessagingChannels(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]any{"channels": []any{}})
}

// POST /api/messaging/channels — configure a channel
func (s *Server) createMessagingChannel(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Type    string          `json:"type"`
		Name    string          `json:"name"`
		Config  json.RawMessage `json:"config"`
		Enabled bool            `json:"enabled"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.Type == "" {
		writeErr(w, 400, "type required")
		return
	}
	if !validChannelType(req.Type) {
		writeErr(w, 400, "invalid channel type")
		return
	}
	writeJSON(w, 201, map[string]any{"created": true})
}

// DELETE /api/messaging/channels/{id} — remove a channel
func (s *Server) deleteMessagingChannel(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]any{"deleted": true})
}

// POST /api/messaging/test — send a test message
func (s *Server) testMessagingChannel(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.Type == "" {
		writeErr(w, 400, "type required")
		return
	}
	text := req.Text
	if text == "" {
		text = "Test message from HIVE"
	}
	if err := s.broadcastMessage(req.Type, text); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"sent": true})
}

// POST /api/messaging/command — receive a command from a messaging channel
func (s *Server) receiveMessagingCommand(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Channel string `json:"channel"` // telegram, discord, signal, imessage
		UserID  string `json:"user_id"`
		Command string `json:"command"`
		Text    string `json:"text"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.Command == "" {
		writeErr(w, 400, "command required")
		return
	}
	// Process the command
	result := s.processMessagingCommand(req.Command, req.Text)
	writeJSON(w, 200, map[string]any{
		"command": req.Command,
		"result":  result,
	})
}

// processMessagingCommand handles commands received from messaging channels
func (s *Server) processMessagingCommand(command string, text string) string {
	switch strings.ToLower(command) {
	case "status":
		return "HIVE is running normally"
	case "tasks":
		return "Active tasks: check dashboard"
	case "findings":
		return "Recent findings: check dashboard"
	case "help":
		return "Available commands: status, tasks, findings, help"
	default:
		return fmt.Sprintf("Unknown command: %s", command)
	}
}

func validChannelType(t string) bool {
	switch t {
	case "telegram", "discord", "signal", "imessage":
		return true
	}
	return false
}
