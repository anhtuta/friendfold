package config

import (
	"fmt"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"strings"
)

// Config holds process-level settings loaded from the environment.
type Config struct {
	AppEnv             string
	APIAddr            string
	LogLevel           string
	SnowflakeWorkerID  uint16
	WebOrigin          string
	TrustedProxies     []netip.Prefix
	DatabaseURL        string
	DatabaseReadURL    string
	RedisURL           string
	PGXMaxConns        int32
	CookieSecure       bool
	SMTPHost           string
	SMTPPort           int
	SMTPUsername       string
	SMTPPassword       string
	SMTPFrom           string
	SMTPStartTLS       bool
	MediaDriver        string
	MediaDir           string
	MediaPublicBaseURL string
	MediaS3Endpoint    string
	MediaS3Region      string
	MediaS3Bucket      string
	MediaS3AccessKey   string
	MediaS3SecretKey   string
	MediaS3UseSSL      bool
	MediaS3PathStyle   bool
}

// Values of APP_ENV. Production is the default, so a deployment that forgets
// the variable refuses to start instead of using local settings.
const (
	EnvProduction  = "production"
	EnvDevelopment = "development"
)

const (
	defaultAPIAddr   = ":8080"
	defaultLogLevel  = "info"
	defaultWorkerID  = uint16(1)
	defaultWebOrigin = "http://localhost:3000"
	// Local Compose credentials (docker-compose.yml). Not for production.
	defaultDatabaseURL = "postgres://friendfold:friendfold@127.0.0.1:5435/friendfold?sslmode=disable"
	defaultRedisURL    = "redis://127.0.0.1:6377/0"
	defaultPGXMaxConns = int32(10)
	// Local Mailpit (docker-compose.yml). Not for production.
	defaultSMTPHost = "127.0.0.1"
	defaultSMTPPort = 1025
	defaultSMTPFrom = "Friendfold <friendfold@localhost>"

	defaultMediaDriver        = "fs"
	defaultMediaDir           = "data/media"
	defaultMediaPublicBaseURL = "http://localhost:8080/v1/media"
	defaultMediaS3Endpoint    = "http://127.0.0.1:9000"
	defaultMediaS3Region      = "us-east-1"
	defaultMediaS3Bucket      = "friendfold-media"
	// Local Compose RustFS (docker-compose.yml). Not for production.
	defaultMediaS3AccessKey = "friendfold"
	defaultMediaS3SecretKey = "friendfold"

	maxSnowflakeWorkerID = 1023 // 10 bits in the Snowflake layout
	// The outbox worker holds one connection while its handlers use another.
	minPGXMaxConns = 2
	maxPGXMaxConns = 100
	minSMTPPort    = 1
	maxSMTPPort    = 65535
)

// Load reads configuration from environment variables. Unless APP_ENV is
// development, settings whose default only suits a laptop must be set.
func Load() (Config, error) {
	appEnv := strings.ToLower(envOr("APP_ENV", EnvProduction))
	switch appEnv {
	case EnvDevelopment:
	case EnvProduction:
		if missing := missingSettings(); len(missing) > 0 {
			return Config{}, fmt.Errorf("config: %s must be set (for local development, set APP_ENV=development)", strings.Join(missing, ", "))
		}
	default:
		return Config{}, fmt.Errorf("config: invalid APP_ENV %q (want production or development)", appEnv)
	}

	cfg := Config{
		AppEnv:             appEnv,
		APIAddr:            envOr("API_ADDR", defaultAPIAddr),
		LogLevel:           strings.ToLower(envOr("LOG_LEVEL", defaultLogLevel)),
		WebOrigin:          envOr("WEB_ORIGIN", defaultWebOrigin),
		DatabaseURL:        envOr("DATABASE_URL", defaultDatabaseURL),
		RedisURL:           envOr("REDIS_URL", defaultRedisURL),
		SMTPHost:           envOr("SMTP_HOST", defaultSMTPHost),
		SMTPUsername:       os.Getenv("SMTP_USERNAME"),
		SMTPPassword:       os.Getenv("SMTP_PASSWORD"),
		SMTPFrom:           envOr("SMTP_FROM", defaultSMTPFrom),
		MediaDriver:        strings.ToLower(envOr("MEDIA_DRIVER", defaultMediaDriver)),
		MediaDir:           envOr("MEDIA_DIR", defaultMediaDir),
		MediaPublicBaseURL: strings.TrimRight(envOr("MEDIA_PUBLIC_BASE_URL", defaultMediaPublicBaseURL), "/"),
		MediaS3Endpoint:    envOr("MEDIA_S3_ENDPOINT", defaultMediaS3Endpoint),
		MediaS3Region:      envOr("MEDIA_S3_REGION", defaultMediaS3Region),
		MediaS3Bucket:      envOr("MEDIA_S3_BUCKET", defaultMediaS3Bucket),
		MediaS3AccessKey:   envOr("MEDIA_S3_ACCESS_KEY", defaultMediaS3AccessKey),
		MediaS3SecretKey:   envOr("MEDIA_S3_SECRET_KEY", defaultMediaS3SecretKey),
	}

	cfg.DatabaseReadURL = envOr("DATABASE_READ_URL", cfg.DatabaseURL)

	switch cfg.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		return Config{}, fmt.Errorf("config: invalid LOG_LEVEL %q (want debug, info, warn, or error)", cfg.LogLevel)
	}

	proxies, err := parsePrefixes("TRUSTED_PROXIES", os.Getenv("TRUSTED_PROXIES"))
	if err != nil {
		return Config{}, err
	}
	cfg.TrustedProxies = proxies

	rawWorker := envOr("SNOWFLAKE_WORKER_ID", strconv.Itoa(int(defaultWorkerID)))
	worker, err := strconv.ParseUint(rawWorker, 10, 16)
	if err != nil {
		return Config{}, fmt.Errorf("config: parse SNOWFLAKE_WORKER_ID: %w", err)
	}
	if worker > maxSnowflakeWorkerID {
		return Config{}, fmt.Errorf("config: SNOWFLAKE_WORKER_ID %d exceeds max %d", worker, maxSnowflakeWorkerID)
	}
	cfg.SnowflakeWorkerID = uint16(worker)

	rawMaxConns := envOr("PGX_MAX_CONNS", strconv.Itoa(int(defaultPGXMaxConns)))
	maxConns, err := strconv.ParseInt(rawMaxConns, 10, 32)
	if err != nil {
		return Config{}, fmt.Errorf("config: parse PGX_MAX_CONNS: %w", err)
	}
	if maxConns < minPGXMaxConns || maxConns > maxPGXMaxConns {
		return Config{}, fmt.Errorf("config: PGX_MAX_CONNS %d out of range %d–%d", maxConns, minPGXMaxConns, maxPGXMaxConns)
	}
	cfg.PGXMaxConns = int32(maxConns)

	secure, err := cookieSecure(cfg.WebOrigin, os.Getenv("COOKIE_SECURE"))
	if err != nil {
		return Config{}, err
	}
	cfg.CookieSecure = secure

	rawPort := envOr("SMTP_PORT", strconv.Itoa(defaultSMTPPort))
	port, err := strconv.Atoi(rawPort)
	if err != nil {
		return Config{}, fmt.Errorf("config: parse SMTP_PORT: %w", err)
	}
	if port < minSMTPPort || port > maxSMTPPort {
		return Config{}, fmt.Errorf("config: SMTP_PORT %d out of range %d–%d", port, minSMTPPort, maxSMTPPort)
	}
	cfg.SMTPPort = port

	startTLS, err := parseBoolEnv("SMTP_STARTTLS", os.Getenv("SMTP_STARTTLS"), false)
	if err != nil {
		return Config{}, err
	}
	cfg.SMTPStartTLS = startTLS

	switch cfg.MediaDriver {
	case "fs", "s3":
	default:
		return Config{}, fmt.Errorf("config: invalid MEDIA_DRIVER %q (want fs or s3)", cfg.MediaDriver)
	}
	useSSL, err := parseBoolEnv("MEDIA_S3_USE_SSL", os.Getenv("MEDIA_S3_USE_SSL"), false)
	if err != nil {
		return Config{}, err
	}
	cfg.MediaS3UseSSL = useSSL
	pathStyle, err := parseBoolEnv("MEDIA_S3_PATH_STYLE", os.Getenv("MEDIA_S3_PATH_STYLE"), true)
	if err != nil {
		return Config{}, err
	}
	cfg.MediaS3PathStyle = pathStyle

	return cfg, nil
}

// missingSettings names the unset variables that would otherwise fall back to a
// local value. Media settings depend on the driver.
func missingSettings() []string {
	required := []string{
		"DATABASE_URL", "REDIS_URL", "WEB_ORIGIN", "SNOWFLAKE_WORKER_ID",
		"SMTP_HOST", "SMTP_PORT", "SMTP_FROM", "SMTP_STARTTLS",
		"MEDIA_DRIVER", "MEDIA_PUBLIC_BASE_URL",
	}
	switch strings.ToLower(envOr("MEDIA_DRIVER", "")) {
	case "fs":
		required = append(required, "MEDIA_DIR")
	case "s3":
		required = append(required, "MEDIA_S3_ENDPOINT", "MEDIA_S3_REGION", "MEDIA_S3_BUCKET",
			"MEDIA_S3_ACCESS_KEY", "MEDIA_S3_SECRET_KEY")
	}
	var missing []string
	for _, name := range required {
		if envOr(name, "") == "" {
			missing = append(missing, name)
		}
	}
	return missing
}

// cookieSecure is true when COOKIE_SECURE is set truthy. When unset, it
// follows WEB_ORIGIN: https → true, http → false (local HTTP).
func cookieSecure(webOrigin, raw string) (bool, error) {
	raw = strings.TrimSpace(strings.ToLower(raw))
	switch raw {
	case "true", "1", "yes":
		return true, nil
	case "false", "0", "no":
		return false, nil
	case "":
		u, err := url.Parse(webOrigin)
		if err != nil {
			return false, fmt.Errorf("config: parse WEB_ORIGIN for COOKIE_SECURE: %w", err)
		}
		return u.Scheme == "https", nil
	default:
		return false, fmt.Errorf("config: invalid COOKIE_SECURE %q (want true or false)", raw)
	}
}

func parseBoolEnv(name, raw string, unset bool) (bool, error) {
	raw = strings.TrimSpace(strings.ToLower(raw))
	switch raw {
	case "true", "1", "yes":
		return true, nil
	case "false", "0", "no":
		return false, nil
	case "":
		return unset, nil
	default:
		return false, fmt.Errorf("config: invalid %s %q (want true or false)", name, raw)
	}
}

// parsePrefixes reads a comma-separated list of IPs and CIDR ranges.
func parsePrefixes(name, raw string) ([]netip.Prefix, error) {
	var out []netip.Prefix
	for _, item := range strings.Split(raw, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		var p netip.Prefix
		if ip, err := netip.ParseAddr(item); err == nil {
			p = netip.PrefixFrom(ip, ip.BitLen())
		} else if p, err = netip.ParsePrefix(item); err != nil {
			return nil, fmt.Errorf("config: invalid %s entry %q (want an IP or CIDR range)", name, item)
		}
		if p.Bits() == 0 {
			return nil, fmt.Errorf("config: %s entry %q would trust every address", name, item)
		}
		out = append(out, p.Masked())
	}
	return out, nil
}

func envOr(key, fallback string) string {
	v, ok := os.LookupEnv(key)
	if !ok {
		return fallback
	}
	v = strings.TrimSpace(v)
	if v == "" {
		return fallback
	}
	return v
}
