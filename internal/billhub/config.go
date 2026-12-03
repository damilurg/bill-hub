package billhub

import (
	"errors"
	"net/url"
	"os"
	"regexp"
	"strings"
)

type Config struct {
	Origin       string
	Secure       bool
	Username     string
	PasswordHash string
	Secret       string
	Live         bool
	DatabaseURL  string
}

var (
	reUsername     = regexp.MustCompile(`^[a-zA-Z0-9_.-]{1,80}$`)
	rePasswordHash = regexp.MustCompile(`^scrypt-v1:[a-f0-9]{32}:[a-f0-9]{128}$`)
	reSecret       = regexp.MustCompile(`^[a-f0-9]{64,128}$`)
)

func GetConfig() (Config, error) {
	rawURL := os.Getenv("APP_URL")
	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return Config{}, errors.New("APP_URL must be an absolute URL. Run npm run setup.")
	}
	if (parsed.Scheme != "http" && parsed.Scheme != "https") ||
		parsed.User != nil ||
		(parsed.Path != "" && parsed.Path != "/") ||
		parsed.RawQuery != "" ||
		parsed.Fragment != "" {
		return Config{}, errors.New("APP_URL must contain only the public origin.")
	}

	username := os.Getenv("ADMIN_USERNAME")
	if username == "" {
		username = "admin"
	}
	if !reUsername.MatchString(username) {
		return Config{}, errors.New("Invalid ADMIN_USERNAME.")
	}

	passwordHash := os.Getenv("ADMIN_PASSWORD_HASH")
	if !rePasswordHash.MatchString(passwordHash) {
		return Config{}, errors.New("ADMIN_PASSWORD_HASH is missing or invalid. Run npm run setup.")
	}

	secret := os.Getenv("SESSION_SECRET")
	if !reSecret.MatchString(secret) {
		return Config{}, errors.New("SESSION_SECRET must contain 32–64 random bytes in hexadecimal.")
	}

	liveRaw := os.Getenv("LIVE_SUBMISSIONS_ENABLED")
	if liveRaw == "" {
		liveRaw = "false"
	}
	if liveRaw != "true" && liveRaw != "false" {
		return Config{}, errors.New("LIVE_SUBMISSIONS_ENABLED must be true or false.")
	}

	dbURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if dbURL == "" {
		return Config{}, errors.New("DATABASE_URL must be a postgres:// connection string. Run npm run setup.")
	}
	parsedDB, err := url.Parse(dbURL)
	if err != nil || (parsedDB.Scheme != "postgres" && parsedDB.Scheme != "postgresql") || parsedDB.Host == "" {
		return Config{}, errors.New("DATABASE_URL must be a valid postgres:// or postgresql:// URL.")
	}

	origin := parsed.Scheme + "://" + parsed.Host
	return Config{
		Origin:       origin,
		Secure:       parsed.Scheme == "https",
		Username:     username,
		PasswordHash: passwordHash,
		Secret:       secret,
		Live:         liveRaw == "true",
		DatabaseURL:  dbURL,
	}, nil
}
