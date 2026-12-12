package server

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"golang.org/x/crypto/bcrypt"
)

const (
	webAuthnCookieName  = "hive_webauthn"
	webAuthnMaxBody     = 1 << 20
	webAuthnMaxStored   = 4096
	webAuthnCeremonyTTL = 5 * time.Minute
	webAuthnGrantTTL    = 10 * time.Minute
)

var errWebAuthnCeremony = errors.New("passkey ceremony is invalid, expired, or already used")

type webAuthnSettings struct {
	RPID        string
	Origins     []string
	DisplayName string
	Configured  bool
	Reason      string
}

// loadWebAuthnSettings reads only server-controlled configuration. Request Host
// and forwarded headers are deliberately never consulted for RP trust.
func loadWebAuthnSettings() webAuthnSettings {
	rpID := strings.TrimSpace(os.Getenv("HIVE_WEBAUTHN_RP_ID"))
	var origins []string
	if publicURL := strings.TrimSpace(os.Getenv("HIVE_PUBLIC_URL")); publicURL != "" {
		if u, err := url.Parse(publicURL); err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Host != "" && (u.Path == "" || u.Path == "/") && u.RawQuery == "" && u.Fragment == "" {
			origin := u.Scheme + "://" + u.Host
			origins = append(origins, origin)
			if rpID == "" {
				rpID = u.Hostname()
			}
		}
	}
	if configured := strings.TrimSpace(os.Getenv("HIVE_WEBAUTHN_ORIGINS")); configured != "" {
		origins = nil
		for _, item := range strings.Split(configured, ",") {
			if origin := canonicalWebAuthnOrigin(item); origin != "" {
				origins = append(origins, origin)
			}
		}
	} else if len(origins) == 0 {
		origins = []string{"http://localhost:3000", "http://localhost:8787"}
	}
	if rpID == "" {
		rpID = "localhost"
	}
	display := strings.TrimSpace(os.Getenv("HIVE_WEBAUTHN_DISPLAY_NAME"))
	if display == "" {
		display = "HIVE"
	}
	origins = uniqueStrings(origins)
	s := webAuthnSettings{RPID: rpID, Origins: origins, DisplayName: display, Configured: true}
	if err := protocol.ValidateRPID(rpID); err != nil {
		s.Configured, s.Reason = false, "HIVE_WEBAUTHN_RP_ID is not a valid relying-party domain"
	} else if len(origins) == 0 {
		s.Configured, s.Reason = false, "No valid WebAuthn origins are configured"
	} else {
		for _, origin := range origins {
			if !originMatchesRP(origin, rpID) {
				s.Configured, s.Reason = false, "A configured WebAuthn origin does not match the relying-party ID"
				break
			}
		}
	}
	return s
}

func canonicalWebAuthnOrigin(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") || (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" || u.User != nil {
		return ""
	}
	return u.Scheme + "://" + u.Host
}

func originMatchesRP(origin, rpID string) bool {
	u, err := url.Parse(origin)
	if err != nil {
		return false
	}
	host := strings.ToLower(u.Hostname())
	rpID = strings.ToLower(strings.TrimSpace(rpID))
	if host != rpID && !strings.HasSuffix(host, "."+rpID) {
		return false
	}
	return u.Scheme == "https" || host == "localhost"
}

func uniqueStrings(in []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(in))
	for _, value := range in {
		if value != "" && !seen[value] {
			seen[value] = true
			out = append(out, value)
		}
	}
	return out
}

func (s *Server) webAuthn() (*webauthn.WebAuthn, webAuthnSettings, error) {
	cfg := loadWebAuthnSettings()
	if !cfg.Configured {
		return nil, cfg, errors.New(cfg.Reason)
	}
	wa, err := webauthn.New(&webauthn.Config{
		RPID:                  cfg.RPID,
		RPDisplayName:         cfg.DisplayName,
		RPOrigins:             cfg.Origins,
		AttestationPreference: protocol.PreferNoAttestation,
		AuthenticatorSelection: protocol.AuthenticatorSelection{
			ResidentKey:      protocol.ResidentKeyRequirementPreferred,
			UserVerification: protocol.VerificationRequired,
		},
		Timeouts: webauthn.TimeoutsConfig{
			Login:        webauthn.TimeoutConfig{Enforce: true, Timeout: webAuthnCeremonyTTL},
			Registration: webauthn.TimeoutConfig{Enforce: true, Timeout: webAuthnCeremonyTTL},
		},
	})
	return wa, cfg, err
}

// validateWebAuthnOrigin enforces both CSRF origin policy and the configured RP.
func validateWebAuthnOrigin(r *http.Request, cfg webAuthnSettings) (string, error) {
	if site := r.Header.Get("Sec-Fetch-Site"); strings.EqualFold(site, "cross-site") {
		return "", errors.New("cross-site passkey requests are not allowed")
	}
	origin := canonicalWebAuthnOrigin(r.Header.Get("Origin"))
	if origin == "" {
		return "", errors.New("an exact allowed Origin header is required")
	}
	allowed := false
	for _, candidate := range cfg.Origins {
		if origin == candidate {
			allowed = true
			break
		}
	}
	if !allowed || !originMatchesRP(origin, cfg.RPID) {
		return "", errors.New("this origin is not configured for passkeys")
	}
	return origin, nil
}

func (s *Server) passkeyRateLimit(w http.ResponseWriter, r *http.Request) bool {
	if s.loginLimit == nil {
		return true
	}
	key := "webauthn:" + clientIP(r, s.trustedProxies)
	if wait := s.loginLimit.allow(key); wait > 0 {
		secs := int((wait + time.Second - 1) / time.Second)
		w.Header().Set("Retry-After", strconv.Itoa(secs))
		writeErr(w, 429, fmt.Sprintf("Too many passkey attempts, try again in %d seconds", secs))
		return false
	}
	return true
}

func (s *Server) passkeySessionHash(r *http.Request) ([]byte, bool) {
	token := extractToken(r)
	if token == "" || !s.validSession(r) {
		return nil, false
	}
	hash := sha256.Sum256([]byte(token))
	return hash[:], true
}

func randomBytes(size int) ([]byte, error) {
	buf := make([]byte, size)
	_, err := rand.Read(buf)
	return buf, err
}

func setWebAuthnCookie(w http.ResponseWriter, token []byte, origin string, ttl time.Duration) {
	secure := strings.HasPrefix(origin, "https://")
	http.SetCookie(w, &http.Cookie{
		Name: webAuthnCookieName, Value: hex.EncodeToString(token), Path: "/api/auth/passkeys",
		HttpOnly: true, Secure: secure, SameSite: http.SameSiteStrictMode,
		MaxAge: int(ttl.Seconds()), Expires: time.Now().Add(ttl),
	})
}

type storedCeremony struct {
	Session      webauthn.SessionData
	RPID         string
	Origin       string
	UserHandle   []byte
	AuthSession  []byte
	GrantPurpose string
}

func (s *Server) createCeremony(w http.ResponseWriter, purpose string, session webauthn.SessionData, cfg webAuthnSettings, origin string, authSession []byte, grantPurpose string) error {
	token, err := randomBytes(32)
	if err != nil {
		return err
	}
	hash := sha256.Sum256(token)
	data, err := json.Marshal(session)
	if err != nil {
		return err
	}
	ttl := webAuthnCeremonyTTL
	if purpose == "manage" || purpose == "reset" {
		ttl = webAuthnGrantTTL
	}
	if s.m == nil || s.m.pg == nil {
		return errors.New("database unavailable")
	}
	if _, err := s.m.pg.Exec(`DELETE FROM webauthn_ceremonies WHERE expires_at <= now()`); err != nil {
		return err
	}
	// Keep a hard bound on server-owned ceremony state before inserting one row.
	if _, err := s.m.pg.Exec(`DELETE FROM webauthn_ceremonies WHERE token_hash IN (
		SELECT token_hash FROM webauthn_ceremonies ORDER BY created_at DESC OFFSET $1)`, webAuthnMaxStored-1); err != nil {
		return err
	}
	var handle any
	if len(session.UserID) > 0 {
		handle = session.UserID
	}
	if _, err := s.m.pg.Exec(`INSERT INTO webauthn_ceremonies
		(token_hash,purpose,grant_purpose,session_data,rp_id,origin,user_handle,auth_session_hash,expires_at)
		VALUES ($1,$2,NULLIF($3,''),$4,$5,$6,$7,$8,$9)`,
		hash[:], purpose, grantPurpose, data, cfg.RPID, origin, handle, authSession, time.Now().Add(ttl)); err != nil {
		return err
	}
	setWebAuthnCookie(w, token, origin, ttl)
	return nil
}

func (s *Server) consumeCeremony(r *http.Request, purpose string, cfg webAuthnSettings, origin string) (*storedCeremony, error) {
	cookie, err := r.Cookie(webAuthnCookieName)
	if err != nil {
		return nil, errWebAuthnCeremony
	}
	token, err := hex.DecodeString(cookie.Value)
	if err != nil || len(token) != 32 {
		return nil, errWebAuthnCeremony
	}
	hash := sha256.Sum256(token)
	var c storedCeremony
	var data []byte
	// DELETE ... RETURNING consumes atomically; concurrent/replayed finishes can
	// never both obtain the same challenge.
	err = s.m.pg.QueryRow(`DELETE FROM webauthn_ceremonies
		WHERE token_hash=$1 AND purpose=$2 AND expires_at>now()
		RETURNING session_data,rp_id,origin,COALESCE(user_handle,''),COALESCE(auth_session_hash,''),COALESCE(grant_purpose,'')`,
		hash[:], purpose).Scan(&data, &c.RPID, &c.Origin, &c.UserHandle, &c.AuthSession, &c.GrantPurpose)
	if err != nil {
		return nil, errWebAuthnCeremony
	}
	if c.RPID != cfg.RPID || c.Origin != origin {
		return nil, errWebAuthnCeremony
	}
	if err := json.Unmarshal(data, &c.Session); err != nil {
		return nil, errWebAuthnCeremony
	}
	return &c, nil
}

func (s *Server) validGrant(r *http.Request, purpose string, cfg webAuthnSettings, origin string, authSession []byte) bool {
	cookie, err := r.Cookie(webAuthnCookieName)
	if err != nil {
		return false
	}
	token, err := hex.DecodeString(cookie.Value)
	if err != nil || len(token) != 32 {
		return false
	}
	hash := sha256.Sum256(token)
	var valid bool
	err = s.m.pg.QueryRow(`SELECT EXISTS(SELECT 1 FROM webauthn_ceremonies
		WHERE token_hash=$1 AND purpose=$2 AND rp_id=$3 AND origin=$4 AND auth_session_hash=$5 AND expires_at>now())`,
		hash[:], purpose, cfg.RPID, origin, authSession).Scan(&valid)
	return err == nil && valid
}

type hiveWebAuthnUser struct {
	handle      []byte
	credentials []webauthn.Credential
}

func (u *hiveWebAuthnUser) WebAuthnID() []byte                         { return u.handle }
func (u *hiveWebAuthnUser) WebAuthnName() string                       { return "HIVE" }
func (u *hiveWebAuthnUser) WebAuthnDisplayName() string                { return "HIVE administrator" }
func (u *hiveWebAuthnUser) WebAuthnCredentials() []webauthn.Credential { return u.credentials }

func (s *Server) passkeyUser(rpID string) (*hiveWebAuthnUser, error) {
	if s.m == nil || s.m.pg == nil {
		return nil, errors.New("database unavailable")
	}
	handle, err := randomBytes(32)
	if err != nil {
		return nil, err
	}
	if _, err := s.m.pg.Exec(`INSERT INTO webauthn_identity(id,handle) VALUES (1,$1) ON CONFLICT (id) DO NOTHING`, handle); err != nil {
		return nil, err
	}
	if err := s.m.pg.QueryRow(`SELECT handle FROM webauthn_identity WHERE id=1`).Scan(&handle); err != nil {
		return nil, err
	}
	u := &hiveWebAuthnUser{handle: handle}
	rows, err := s.m.pg.Query(`SELECT record,raw_flags FROM webauthn_credentials WHERE rp_id=$1 AND revoked_at IS NULL ORDER BY id`, rpID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var raw []byte
		var flags int
		if err := rows.Scan(&raw, &flags); err != nil {
			return nil, err
		}
		var credential webauthn.Credential
		if err := json.Unmarshal(raw, &credential); err != nil {
			return nil, fmt.Errorf("stored credential cannot be decoded")
		}
		credential.Flags = webauthn.NewCredentialFlags(protocol.AuthenticatorFlags(flags))
		u.credentials = append(u.credentials, credential)
	}
	return u, rows.Err()
}

func (s *Server) requireFreshPassword(w http.ResponseWriter, r *http.Request, cfg webAuthnSettings, origin, password, purpose string, authSession []byte) bool {
	if password != "" {
		hash, ok, err := s.m.pg.GetSetting(authPassKey)
		if err != nil {
			writeErr(w, 503, errDataSourceUnavailable)
			return false
		}
		if ok && hash != "" && bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil {
			return true
		}
		writeErr(w, 403, "Fresh password or passkey verification is required")
		return false
	}
	if s.validGrant(r, purpose, cfg, origin, authSession) {
		return true
	}
	writeErr(w, 403, "Fresh password or passkey verification is required")
	return false
}

// GET /api/auth/passkeys/status — public capability information only; no credential IDs.
func (s *Server) passkeyStatus(w http.ResponseWriter, r *http.Request) {
	cfg := loadWebAuthnSettings()
	enrolled := false
	if s.m != nil && s.m.pg != nil {
		_ = s.m.pg.QueryRow(`SELECT EXISTS(SELECT 1 FROM webauthn_credentials WHERE rp_id=$1 AND revoked_at IS NULL)`, cfg.RPID).Scan(&enrolled)
	}
	writeJSON(w, 200, map[string]any{
		"configured": cfg.Configured, "rp_id": cfg.RPID, "origins": cfg.Origins,
		"enrolled": enrolled, "login_enabled": enrolled && cfg.Configured,
		"password_login_enabled": true, "reason": cfg.Reason,
	})
}

// POST /api/auth/passkeys/login/begin — discoverable passwordless login, UV required.
func (s *Server) passkeyLoginBegin(w http.ResponseWriter, r *http.Request) {
	wa, cfg, err := s.webAuthn()
	if err != nil {
		writeErr(w, 503, err.Error())
		return
	}
	origin, err := validateWebAuthnOrigin(r, cfg)
	if err != nil || !s.passkeyRateLimit(w, r) {
		if err != nil {
			writeErr(w, 403, err.Error())
		}
		return
	}
	assertion, session, err := wa.BeginDiscoverableLogin(webauthn.WithUserVerification(protocol.VerificationRequired))
	if err != nil {
		writeErr(w, 500, "Unable to start passkey login")
		return
	}
	if err := s.createCeremony(w, "login", *session, cfg, origin, nil, ""); err != nil {
		writeErr(w, 500, "Unable to store passkey ceremony")
		return
	}
	writeJSON(w, 200, map[string]any{"publicKey": assertion.Response})
}

func (s *Server) passkeyLoginFinish(w http.ResponseWriter, r *http.Request) {
	wa, cfg, err := s.webAuthn()
	if err != nil {
		writeErr(w, 503, err.Error())
		return
	}
	origin, err := validateWebAuthnOrigin(r, cfg)
	if err != nil || !s.passkeyRateLimit(w, r) {
		if err != nil {
			writeErr(w, 403, err.Error())
		}
		return
	}
	ceremony, err := s.consumeCeremony(r, "login", cfg, origin)
	if err != nil {
		writeErr(w, 400, errWebAuthnCeremony.Error())
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, webAuthnMaxBody)
	user, credential, err := wa.FinishPasskeyLogin(func(rawID, userHandle []byte) (webauthn.User, error) {
		u, err := s.passkeyUser(cfg.RPID)
		if err != nil {
			return nil, errors.New("credential lookup failed")
		}
		for _, candidate := range u.credentials {
			if string(candidate.ID) == string(rawID) {
				return u, nil
			}
		}
		return nil, errors.New("unknown or revoked credential")
	}, ceremony.Session, r)
	if err != nil || user == nil || credential == nil {
		writeErr(w, 400, "Passkey verification failed")
		return
	}
	if err := s.persistCredentialUse(cfg.RPID, credential); err != nil {
		writeErr(w, 500, "Unable to persist passkey state")
		return
	}
	if s.loginLimit != nil {
		s.loginLimit.reset("webauthn:" + clientIP(r, s.trustedProxies))
	}
	token, err := s.issueSession()
	if err != nil {
		writeErr(w, 500, "token generation failed")
		return
	}
	writeJSON(w, 200, map[string]any{"token": token})
}

func (s *Server) persistCredentialUse(rpID string, credential *webauthn.Credential) error {
	record, err := json.Marshal(credential)
	if err != nil {
		return err
	}
	flags := uint8(credential.Flags.ProtocolValue())
	result, err := s.m.pg.Exec(`UPDATE webauthn_credentials SET
		record=$3,raw_flags=$4,backup_eligible=$5,backup_state=$6,sign_count=$7,clone_warning=$8,last_used_at=now()
		WHERE rp_id=$1 AND credential_id=$2 AND revoked_at IS NULL`,
		rpID, credential.ID, record, flags, credential.Flags.BackupEligible, credential.Flags.BackupState,
		credential.Authenticator.SignCount, credential.Authenticator.CloneWarning)
	if err != nil {
		return err
	}
	if n, err := result.RowsAffected(); err != nil || n != 1 {
		return errors.New("credential disappeared or was revoked")
	}
	return nil
}

// POST /api/auth/passkeys/register/begin — authenticated + fresh verification.
func (s *Server) passkeyRegisterBegin(w http.ResponseWriter, r *http.Request) {
	authSession, ok := s.passkeySessionHash(r)
	if !ok {
		writeErr(w, 401, "Unauthorized")
		return
	}
	wa, cfg, err := s.webAuthn()
	if err != nil {
		writeErr(w, 503, err.Error())
		return
	}
	origin, err := validateWebAuthnOrigin(r, cfg)
	if err != nil || !s.passkeyRateLimit(w, r) {
		if err != nil {
			writeErr(w, 403, err.Error())
		}
		return
	}
	var body struct {
		Password string `json:"password"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 16384)
	if err := decode(r, &body); err != nil && err.Error() != "EOF" {
		writeErr(w, 400, "Invalid request")
		return
	}
	if !s.requireFreshPassword(w, r, cfg, origin, body.Password, "manage", authSession) {
		return
	}
	user, err := s.passkeyUser(cfg.RPID)
	if err != nil {
		writeErr(w, 500, "Unable to load passkey account")
		return
	}
	exclude := make([]protocol.CredentialDescriptor, 0, len(user.credentials))
	for _, credential := range user.credentials {
		exclude = append(exclude, credential.Descriptor())
	}
	creation, session, err := wa.BeginRegistration(user,
		webauthn.WithExclusions(exclude),
		webauthn.WithResidentKeyRequirement(protocol.ResidentKeyRequirementPreferred),
		webauthn.WithAuthenticatorSelection(protocol.AuthenticatorSelection{UserVerification: protocol.VerificationRequired}))
	if err != nil {
		writeErr(w, 500, "Unable to start passkey enrollment")
		return
	}
	if err := s.createCeremony(w, "register", *session, cfg, origin, authSession, ""); err != nil {
		writeErr(w, 500, "Unable to store passkey ceremony")
		return
	}
	writeJSON(w, 200, map[string]any{"publicKey": creation.Response})
}

func (s *Server) passkeyRegisterFinish(w http.ResponseWriter, r *http.Request) {
	authSession, ok := s.passkeySessionHash(r)
	if !ok {
		writeErr(w, 401, "Unauthorized")
		return
	}
	wa, cfg, err := s.webAuthn()
	if err != nil {
		writeErr(w, 503, err.Error())
		return
	}
	origin, err := validateWebAuthnOrigin(r, cfg)
	if err != nil || !s.passkeyRateLimit(w, r) {
		if err != nil {
			writeErr(w, 403, err.Error())
		}
		return
	}
	ceremony, err := s.consumeCeremony(r, "register", cfg, origin)
	if err != nil || string(ceremony.AuthSession) != string(authSession) {
		writeErr(w, 400, errWebAuthnCeremony.Error())
		return
	}
	user, err := s.passkeyUser(cfg.RPID)
	if err != nil {
		writeErr(w, 500, "Unable to load passkey account")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, webAuthnMaxBody)
	credential, err := wa.FinishRegistration(user, ceremony.Session, r)
	if err != nil {
		writeErr(w, 400, "Passkey enrollment verification failed")
		return
	}
	name := strings.TrimSpace(r.URL.Query().Get("name"))
	if name == "" {
		name = "Passkey"
	}
	if len([]rune(name)) > 80 {
		writeErr(w, 400, "Passkey name is limited to 80 characters")
		return
	}
	if err := s.insertCredential(cfg.RPID, name, credential); err != nil {
		writeErr(w, 500, "Unable to save passkey")
		return
	}
	writeJSON(w, 201, map[string]any{"ok": true, "name": name})
}

func (s *Server) insertCredential(rpID, name string, credential *webauthn.Credential) error {
	record, err := json.Marshal(credential)
	if err != nil {
		return err
	}
	transports := make([]string, 0, len(credential.Transport))
	for _, transport := range credential.Transport {
		transports = append(transports, string(transport))
	}
	_, err = s.m.pg.Exec(`INSERT INTO webauthn_credentials
		(rp_id,credential_id,public_key,attestation_type,transports,raw_flags,backup_eligible,backup_state,aaguid,sign_count,clone_warning,attachment,friendly_name,record)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)`,
		rpID, credential.ID, credential.PublicKey, credential.AttestationType, transports,
		uint8(credential.Flags.ProtocolValue()), credential.Flags.BackupEligible, credential.Flags.BackupState,
		credential.Authenticator.AAGUID, credential.Authenticator.SignCount, credential.Authenticator.CloneWarning,
		string(credential.Authenticator.Attachment), name, record)
	return err
}

// POST /api/auth/passkeys/reverify/begin — fresh existing-passkey verification.
func (s *Server) passkeyReverifyBegin(w http.ResponseWriter, r *http.Request) {
	authSession, ok := s.passkeySessionHash(r)
	if !ok {
		writeErr(w, 401, "Unauthorized")
		return
	}
	wa, cfg, err := s.webAuthn()
	if err != nil {
		writeErr(w, 503, err.Error())
		return
	}
	origin, err := validateWebAuthnOrigin(r, cfg)
	if err != nil || !s.passkeyRateLimit(w, r) {
		if err != nil {
			writeErr(w, 403, err.Error())
		}
		return
	}
	purpose := r.URL.Query().Get("purpose")
	if purpose != "reset" {
		purpose = "manage"
	}
	user, err := s.passkeyUser(cfg.RPID)
	if err != nil || len(user.credentials) == 0 {
		writeErr(w, 409, "No enrolled passkey is available")
		return
	}
	assertion, session, err := wa.BeginLogin(user, webauthn.WithUserVerification(protocol.VerificationRequired))
	if err != nil {
		writeErr(w, 500, "Unable to start passkey verification")
		return
	}
	if err := s.createCeremony(w, "reverify", *session, cfg, origin, authSession, purpose); err != nil {
		writeErr(w, 500, "Unable to store passkey ceremony")
		return
	}
	writeJSON(w, 200, map[string]any{"publicKey": assertion.Response})
}

func (s *Server) passkeyReverifyFinish(w http.ResponseWriter, r *http.Request) {
	authSession, ok := s.passkeySessionHash(r)
	if !ok {
		writeErr(w, 401, "Unauthorized")
		return
	}
	wa, cfg, err := s.webAuthn()
	if err != nil {
		writeErr(w, 503, err.Error())
		return
	}
	origin, err := validateWebAuthnOrigin(r, cfg)
	if err != nil || !s.passkeyRateLimit(w, r) {
		if err != nil {
			writeErr(w, 403, err.Error())
		}
		return
	}
	ceremony, err := s.consumeCeremony(r, "reverify", cfg, origin)
	if err != nil || string(ceremony.AuthSession) != string(authSession) || (ceremony.GrantPurpose != "manage" && ceremony.GrantPurpose != "reset") {
		writeErr(w, 400, errWebAuthnCeremony.Error())
		return
	}
	user, err := s.passkeyUser(cfg.RPID)
	if err != nil {
		writeErr(w, 500, "Unable to load passkey account")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, webAuthnMaxBody)
	credential, err := wa.FinishLogin(user, ceremony.Session, r)
	if err != nil {
		writeErr(w, 400, "Passkey verification failed")
		return
	}
	if err := s.persistCredentialUse(cfg.RPID, credential); err != nil {
		writeErr(w, 500, "Unable to persist passkey state")
		return
	}
	// A successful reverify creates a new, short-lived grant bound to the same
	// browser cookie flow, exact origin, purpose, RP and authenticated JWT.
	if err := s.createCeremony(w, ceremony.GrantPurpose, webauthn.SessionData{UserID: user.WebAuthnID()}, cfg, origin, authSession, ""); err != nil {
		writeErr(w, 500, "Unable to create verification grant")
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "purpose": ceremony.GrantPurpose, "expires_in": int(webAuthnGrantTTL.Seconds())})
}

func (s *Server) passkeyList(w http.ResponseWriter, r *http.Request) {
	if !s.validSession(r) {
		writeErr(w, 401, "Unauthorized")
		return
	}
	cfg := loadWebAuthnSettings()
	rows, err := s.m.pg.Query(`SELECT id,friendly_name,transports,created_at,last_used_at,backup_eligible,backup_state,attachment
		FROM webauthn_credentials WHERE rp_id=$1 AND revoked_at IS NULL ORDER BY created_at`, cfg.RPID)
	if err != nil {
		writeErr(w, 500, "Unable to list passkeys")
		return
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id int64
		var name, attachment string
		var transports []string
		var created time.Time
		var lastUsed *time.Time
		var eligible, state bool
		if err := rows.Scan(&id, &name, &transports, &created, &lastUsed, &eligible, &state, &attachment); err != nil {
			writeErr(w, 500, "Unable to read passkeys")
			return
		}
		items = append(items, map[string]any{"id": id, "name": name, "transports": transports,
			"created_at": created, "last_used_at": lastUsed, "backup_eligible": eligible,
			"backup_state": state, "attachment": attachment})
	}
	writeJSON(w, 200, map[string]any{"credentials": items})
}

func (s *Server) passkeyRename(w http.ResponseWriter, r *http.Request) {
	authSession, ok := s.passkeySessionHash(r)
	if !ok {
		writeErr(w, 401, "Unauthorized")
		return
	}
	cfg := loadWebAuthnSettings()
	origin, err := validateWebAuthnOrigin(r, cfg)
	if err != nil {
		writeErr(w, 403, err.Error())
		return
	}
	var body struct {
		Password string `json:"password"`
		Name     string `json:"name"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 16384)
	if err := decode(r, &body); err != nil {
		writeErr(w, 400, "Invalid request")
		return
	}
	if !s.requireFreshPassword(w, r, cfg, origin, body.Password, "manage", authSession) {
		return
	}
	body.Name = strings.TrimSpace(body.Name)
	if body.Name == "" || len([]rune(body.Name)) > 80 {
		writeErr(w, 400, "Passkey name must be 1–80 characters")
		return
	}
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	result, err := s.m.pg.Exec(`UPDATE webauthn_credentials SET friendly_name=$3 WHERE rp_id=$1 AND id=$2 AND revoked_at IS NULL`, cfg.RPID, id, body.Name)
	if err != nil {
		writeErr(w, 500, "Unable to rename passkey")
		return
	}
	if n, _ := result.RowsAffected(); n != 1 {
		writeErr(w, 404, "Passkey not found")
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) passkeyRevoke(w http.ResponseWriter, r *http.Request) {
	authSession, ok := s.passkeySessionHash(r)
	if !ok {
		writeErr(w, 401, "Unauthorized")
		return
	}
	cfg := loadWebAuthnSettings()
	origin, err := validateWebAuthnOrigin(r, cfg)
	if err != nil {
		writeErr(w, 403, err.Error())
		return
	}
	var body struct {
		Password string `json:"password"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 16384)
	if err := decode(r, &body); err != nil && err.Error() != "EOF" {
		writeErr(w, 400, "Invalid request")
		return
	}
	if !s.requireFreshPassword(w, r, cfg, origin, body.Password, "manage", authSession) {
		return
	}
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	result, err := s.m.pg.Exec(`UPDATE webauthn_credentials SET revoked_at=now() WHERE rp_id=$1 AND id=$2 AND revoked_at IS NULL`, cfg.RPID, id)
	if err != nil {
		writeErr(w, 500, "Unable to revoke passkey")
		return
	}
	if n, _ := result.RowsAffected(); n != 1 {
		writeErr(w, 404, "Passkey not found")
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) passkeyRevokeAll(w http.ResponseWriter, r *http.Request) {
	authSession, ok := s.passkeySessionHash(r)
	if !ok {
		writeErr(w, 401, "Unauthorized")
		return
	}
	cfg := loadWebAuthnSettings()
	origin, err := validateWebAuthnOrigin(r, cfg)
	if err != nil {
		writeErr(w, 403, err.Error())
		return
	}
	var body struct {
		Password string `json:"password"`
		Confirm  string `json:"confirm"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 16384)
	if err := decode(r, &body); err != nil || body.Confirm != "REVOKE ALL PASSKEYS" {
		writeErr(w, 400, "Explicit revoke-all confirmation is required")
		return
	}
	if !s.requireFreshPassword(w, r, cfg, origin, body.Password, "manage", authSession) {
		return
	}
	if _, err := s.m.pg.Exec(`UPDATE webauthn_credentials SET revoked_at=now() WHERE rp_id=$1 AND revoked_at IS NULL`, cfg.RPID); err != nil {
		writeErr(w, 500, "Unable to revoke passkeys")
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

// passkeyResetPassword requires a grant created specifically by a fresh
// passkey ceremony with purpose=reset. Management grants cannot be reused.
func (s *Server) passkeyResetPassword(w http.ResponseWriter, r *http.Request) {
	authSession, ok := s.passkeySessionHash(r)
	if !ok {
		writeErr(w, 401, "Unauthorized")
		return
	}
	cfg := loadWebAuthnSettings()
	origin, err := validateWebAuthnOrigin(r, cfg)
	if err != nil {
		writeErr(w, 403, err.Error())
		return
	}
	var body struct {
		NewPassword string `json:"new_password"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 16384)
	if err := decode(r, &body); err != nil {
		writeErr(w, 400, "Invalid request")
		return
	}
	if !s.validGrant(r, "reset", cfg, origin, authSession) {
		writeErr(w, 403, "Fresh passkey verification for password reset is required")
		return
	}
	if msg := validatePassword(body.NewPassword); msg != "" {
		writeErr(w, 400, msg)
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(body.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		writeErr(w, 500, "Password encryption failed")
		return
	}
	tx, err := s.m.pg.Begin()
	if err != nil {
		writeErr(w, 500, "Unable to reset password")
		return
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`UPDATE settings SET value=$1,updated_at=now() WHERE key=$2`, string(hash), authPassKey); err != nil {
		writeErr(w, 500, "Unable to reset password")
		return
	}
	var version int64
	if err := tx.QueryRow(`UPDATE webauthn_identity SET auth_version=auth_version+1,recovery_state='available',updated_at=now() WHERE id=1 RETURNING auth_version`).Scan(&version); err != nil {
		writeErr(w, 500, "Unable to invalidate old sessions")
		return
	}
	if err := tx.Commit(); err != nil {
		writeErr(w, 500, "Unable to reset password")
		return
	}
	token, err := signJWTVersion(s.jwtKey, version)
	if err != nil {
		writeErr(w, 500, "token generation failed")
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "token": token})
}
