package core

import (
	"bufio"
	"net/url"
	"os"
	"strconv"
	"strings"
)

// Config holds the service settings (see backend/.env.example).
type Config struct {
	AppHost string
	AppPort string

	DatabaseURL string

	// plain smtp without authorization, the postfix of the notifier fits
	SMTPURI     string
	SenderEmail string
	SenderName  string

	// PublicURL (e.g. https://fm.example.com) is used in the letters and in
	// the answers of the Audioscrobbler 1.2 handshake. When empty it is built
	// from the request headers.
	PublicURL string

	// default last.fm api key of the history import (a user can give his own)
	LastfmApiKey string

	// background search of the album covers in Cover Art Archive, iTunes, MusicBrainz
	CoverSearch bool

	// registration of the new users can be closed after the owner has signed up
	DisableSignUp bool

	DoNotRunPeriodicTask bool
	IsDebug              bool
}

var Cfg Config

func LoadConfig() {
	loadDotEnv(".env")

	Cfg = Config{
		AppHost: env("APP_HOST", "0.0.0.0"),
		AppPort: env("APP_PORT", "8800"),

		DatabaseURL: normalizeDSN(env("DATABASE_URL", "postgresql://openfm:openfm@localhost:8197/openfm")),

		SMTPURI:     env("SMTP_URI", ""),
		SenderEmail: env("SENDER_EMAIL", ""),
		SenderName:  env("SENDER_NAME", "Open FM"),

		PublicURL: strings.TrimRight(env("PUBLIC_URL", ""), "/"),

		LastfmApiKey: env("LASTFM_API_KEY", ""),

		DisableSignUp: envBool("DISABLE_SIGN_UP", false),
		CoverSearch:   envBool("COVER_SEARCH", true),

		DoNotRunPeriodicTask: envBool("DO_NOT_RUN_PERIODIC_TASK", false),
		IsDebug:              envBool("IS_DEBUG", false),
	}
}

func env(key string, fallback string) string {
	for _, k := range []string{key, strings.ToLower(key)} {
		if value, ok := os.LookupEnv(k); ok && value != "" {
			return value
		}
	}

	return fallback
}

func envBool(key string, fallback bool) bool {
	value, err := strconv.ParseBool(env(key, ""))
	if err != nil {
		return fallback
	}

	return value
}

// normalizeDSN converts SQLAlchemy style URIs (postgresql+psycopg2://...) into
// something lib/pq understands and disables TLS when sslmode is not given.
// The password may contain '#', '@', '/' or '?' without percent-encoding:
// the credentials are cut off by the last '@' and encoded afterwards.
func normalizeDSN(dsn string) string {
	scheme, rest, found := strings.Cut(dsn, "://")
	if !found {
		return dsn
	}
	if i := strings.Index(scheme, "+"); i >= 0 {
		scheme = scheme[:i]
	}

	result := &url.URL{Scheme: scheme}

	if at := strings.LastIndex(rest, "@"); at >= 0 {
		name, password, hasPassword := strings.Cut(rest[:at], ":")
		name, password = unescapeIfEncoded(name), unescapeIfEncoded(password)

		if hasPassword {
			result.User = url.UserPassword(name, password)
		} else {
			result.User = url.User(name)
		}
		rest = rest[at+1:]
	}

	location, err := url.Parse("//" + rest)
	if err != nil {
		// do not show the string: it contains the password
		return dsn
	}
	result.Host, result.Path = location.Host, location.Path

	query := location.Query()
	if query.Get("sslmode") == "" {
		query.Set("sslmode", "disable")
	}
	result.RawQuery = query.Encode()

	return result.String()
}

func unescapeIfEncoded(value string) string {
	if decoded, err := url.PathUnescape(value); err == nil {
		return decoded
	}

	return value
}

// loadDotEnv reads KEY=VALUE lines. Variables already present in the
// environment are not overridden.
func loadDotEnv(path string) {
	file, err := os.Open(path)
	if err != nil {
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, found := strings.Cut(line, "=")
		if !found {
			continue
		}

		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"'`)

		if _, exists := os.LookupEnv(key); !exists {
			os.Setenv(key, value)
		}
	}
}
