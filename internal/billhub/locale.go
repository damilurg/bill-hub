package billhub

import (
	"crypto/rand"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
)

const LocaleCookieName = "bill_hub_locale"

var reRequestID = regexp.MustCompile(`^[a-zA-Z0-9._-]{8,64}$`)

// ResolveLocale negotiates BCP 47 / RFC 5646 locale ("ru" or "en") from cookie or Accept-Language.
func ResolveLocale(r *http.Request) string {
	if r == nil {
		return "ru"
	}
	if c, err := r.Cookie(LocaleCookieName); err == nil {
		v := strings.ToLower(strings.TrimSpace(c.Value))
		if v == "en" || strings.HasPrefix(v, "en-") {
			return "en"
		}
		if v == "ru" || strings.HasPrefix(v, "ru-") {
			return "ru"
		}
	}
	al := strings.TrimSpace(r.Header.Get("Accept-Language"))
	if al == "" {
		return "ru"
	}
	bestLocale := "ru"
	bestQ := -1.0
	for _, part := range strings.Split(al, ",") {
		segs := strings.Split(strings.TrimSpace(part), ";")
		tag := strings.ToLower(strings.TrimSpace(segs[0]))
		q := 1.0
		for _, p := range segs[1:] {
			p = strings.TrimSpace(p)
			if strings.HasPrefix(p, "q=") {
				if parsed, err := strconv.ParseFloat(strings.TrimPrefix(p, "q="), 64); err == nil {
					q = parsed
				} else {
					q = 0
				}
			}
		}
		if q <= 0 {
			continue
		}
		var matched string
		if tag == "ru" || strings.HasPrefix(tag, "ru-") {
			matched = "ru"
		} else if tag == "en" || strings.HasPrefix(tag, "en-") {
			matched = "en"
		}
		if matched != "" && q > bestQ {
			bestQ = q
			bestLocale = matched
		}
	}
	return bestLocale
}

// NewRequestID generates an RFC 9562 UUIDv4 correlation identifier.
func NewRequestID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// EnsureRequestID preserves a valid incoming X-Request-Id or mints a new RFC 9562 UUIDv4.
func EnsureRequestID(w http.ResponseWriter, r *http.Request) string {
	if existing := w.Header().Get("X-Request-Id"); reRequestID.MatchString(existing) {
		return existing
	}
	id := ""
	if r != nil {
		if candidate := strings.TrimSpace(r.Header.Get("X-Request-Id")); reRequestID.MatchString(candidate) {
			id = candidate
		}
	}
	if id == "" {
		id = NewRequestID()
	}
	w.Header().Set("X-Request-Id", id)
	return id
}
