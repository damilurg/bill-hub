package billhub

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/scrypt"
)

const (
	CookieName     = "bill_hub_session"
	SessionSeconds = 7 * 24 * 60 * 60
	scryptN        = 32768
	scryptR        = 8
	scryptP        = 1
	scryptKeyLen   = 64
)

var reBase64URL = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

type sessionPayload struct {
	V   int    `json:"v"`
	Sub string `json:"sub"`
	Iat int64  `json:"iat"`
	Exp int64  `json:"exp"`
}

func VerifyPassword(username, password string) (bool, error) {
	cfg, err := GetConfig()
	if err != nil {
		return false, err
	}
	if len(password) > 256 {
		return false, nil
	}
	parts := strings.Split(cfg.PasswordHash, ":")
	if len(parts) != 3 || parts[0] != "scrypt-v1" {
		return false, nil
	}
	salt := parts[1]
	expected, err := hex.DecodeString(parts[2])
	if err != nil {
		return false, nil
	}
	// Match Node's crypto.scrypt(password, saltHexString, 64, { N: 32768, r: 8, p: 1 }).
	actual, err := scrypt.Key([]byte(password), []byte(salt), scryptN, scryptR, scryptP, scryptKeyLen)
	if err != nil {
		return false, err
	}
	passOK := subtle.ConstantTimeCompare(actual, expected) == 1
	userOK := subtle.ConstantTimeCompare([]byte(username), []byte(cfg.Username)) == 1
	return passOK && userOK, nil
}

func signSession(data string, secretHex string) (string, error) {
	key, err := hex.DecodeString(secretHex)
	if err != nil {
		return "", err
	}
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(data))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil)), nil
}

func CreateSession(now time.Time) (string, error) {
	cfg, err := GetConfig()
	if err != nil {
		return "", err
	}
	iat := now.Unix()
	payload, err := json.Marshal(sessionPayload{
		V:   1,
		Sub: "owner",
		Iat: iat,
		Exp: iat + SessionSeconds,
	})
	if err != nil {
		return "", err
	}
	encoded := base64.RawURLEncoding.EncodeToString(payload)
	sig, err := signSession(encoded, cfg.Secret)
	if err != nil {
		return "", err
	}
	return encoded + "." + sig, nil
}

func VerifySession(token string, now time.Time) (string, bool) {
	if token == "" || len(token) > 2048 {
		return "", false
	}
	pieces := strings.Split(token, ".")
	if len(pieces) != 2 || !reBase64URL.MatchString(pieces[0]) || !reBase64URL.MatchString(pieces[1]) {
		return "", false
	}
	cfg, err := GetConfig()
	if err != nil {
		return "", false
	}
	expected, err := signSession(pieces[0], cfg.Secret)
	if err != nil {
		return "", false
	}
	if len(pieces[1]) != len(expected) || subtle.ConstantTimeCompare([]byte(pieces[1]), []byte(expected)) != 1 {
		return "", false
	}
	raw, err := base64.RawURLEncoding.DecodeString(pieces[0])
	if err != nil {
		return "", false
	}
	var p sessionPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return "", false
	}
	secs := now.Unix()
	if p.V != 1 || p.Sub != "owner" || p.Iat > secs+30 || p.Exp <= secs || p.Exp-p.Iat != SessionSeconds {
		return "", false
	}
	return "owner", true
}

func SessionFromRequest(r *http.Request) (string, bool) {
	c, err := r.Cookie(CookieName)
	if err != nil {
		return "", false
	}
	return VerifySession(c.Value, Now())
}

func SessionCookie(token string, clear bool) string {
	cfg, _ := GetConfig()
	val := token
	maxAge := SessionSeconds
	if clear {
		val = ""
		maxAge = 0
	}
	secure := ""
	if cfg.Secure {
		secure = "; Secure"
	}
	return fmt.Sprintf("%s=%s; Path=/; HttpOnly; SameSite=Strict; Max-Age=%d%s", CookieName, val, maxAge, secure)
}

// LoginLimiter mirrors lib/auth.mjs process-wide single-household rate limiter.
type LoginLimiter struct {
	mu       sync.Mutex
	attempts int
	until    time.Time
}

var DefaultLoginLimiter = &LoginLimiter{}

func (l *LoginLimiter) Reserve(now time.Time) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !now.Before(l.until) {
		l.attempts = 0
		l.until = now.Add(15 * time.Minute)
	}
	if l.attempts >= 8 {
		secs := math.Ceil(l.until.Sub(now).Seconds())
		if secs < 1 {
			return 1
		}
		return int(secs)
	}
	l.attempts++
	return 0
}

func (l *LoginLimiter) Reset() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.attempts = 0
	l.until = time.Time{}
}
