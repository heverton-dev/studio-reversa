package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	sessionCookieName = "studio_reversa_session"
	sessionKeyFile    = ".session_key"
	sessionTTL        = 7 * 24 * time.Hour
)

// SessionManager assina e valida cookies de sessao HttpOnly via HMAC-SHA256.
type SessionManager struct {
	key []byte
}

// NewSessionManager usa SESSION_SECRET (>= 32 bytes) ou persiste chave aleatoria em DATA_DIR/.session_key.
func NewSessionManager(dataDir, envSecret string) (*SessionManager, error) {
	if clean := strings.TrimSpace(envSecret); len(clean) >= 32 {
		return &SessionManager{key: []byte(clean)}, nil
	}
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return nil, err
	}
	keyPath := filepath.Join(dataDir, sessionKeyFile)
	if raw, err := os.ReadFile(keyPath); err == nil {
		if decoded, decErr := hex.DecodeString(strings.TrimSpace(string(raw))); decErr == nil && len(decoded) >= 32 {
			return &SessionManager{key: decoded}, nil
		}
	}
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return nil, err
	}
	if err := os.WriteFile(keyPath, []byte(hex.EncodeToString(b[:])), 0o600); err != nil {
		return nil, err
	}
	return &SessionManager{key: b[:]}, nil
}

// Issue grava o cookie de sessao assinado na resposta HTTP.
func (m *SessionManager) Issue(w http.ResponseWriter, r *http.Request, userID string) {
	exp := time.Now().UTC().Add(sessionTTL).Unix()
	payload := base64.RawURLEncoding.EncodeToString([]byte(fmt.Sprintf("%s|%d", userID, exp)))
	sig := m.sign(payload)
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    payload + "." + sig,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   isHTTPSRequest(r),
		MaxAge:   int(sessionTTL.Seconds()),
	})
}

// Clear remove o cookie de sessao.
func (m *SessionManager) Clear(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   isHTTPSRequest(r),
		MaxAge:   -1,
	})
}

// Verify valida o cookie e devolve o userID associado.
func (m *SessionManager) Verify(r *http.Request) (string, bool) {
	c, err := r.Cookie(sessionCookieName)
	if err != nil || c.Value == "" {
		return "", false
	}
	parts := strings.Split(c.Value, ".")
	if len(parts) != 2 {
		return "", false
	}
	payload, sig := parts[0], parts[1]
	expected := m.sign(payload)
	if !hmac.Equal([]byte(sig), []byte(expected)) {
		return "", false
	}
	raw, err := base64.RawURLEncoding.DecodeString(payload)
	if err != nil {
		return "", false
	}
	fields := strings.Split(string(raw), "|")
	if len(fields) != 2 || fields[0] == "" {
		return "", false
	}
	exp, err := strconv.ParseInt(fields[1], 10, 64)
	if err != nil || time.Now().UTC().Unix() > exp {
		return "", false
	}
	return fields[0], true
}

func (m *SessionManager) sign(payload string) string {
	mac := hmac.New(sha256.New, m.key)
	_, _ = mac.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func isHTTPSRequest(r *http.Request) bool {
	if r == nil {
		return false
	}
	if r.TLS != nil {
		return true
	}
	return strings.EqualFold(strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")), "https")
}
