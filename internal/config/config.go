// Package config reads and validates the environment variables of the app.
package config

import (
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"strings"
)

// Config holds every setting of the app. Keys are never logged.
type Config struct {
	DatabaseURL      string
	AppBaseURL       string // without trailing slash
	EncryptionKey    []byte // 32 bytes
	RedactionHMACKey []byte
	SessionSecret    []byte
	MaxUploadBytes   int64
	LogLevel         slog.Level
	HTTPListen       string

	SyslogEnabled       bool
	SyslogListen        string
	SyslogAllowedCIDRs  []netip.Prefix
	SyslogRetentionDays int
	SyslogMaxGB         int
}

// Load reads the configuration using getenv. All problems are reported together.
func Load(getenv func(string) string) (*Config, error) {
	var errs []error
	required := func(name string) string {
		v := strings.TrimSpace(getenv(name))
		if v == "" {
			errs = append(errs, fmt.Errorf("%s é obrigatória", name))
		}
		return v
	}
	optional := func(name, def string) string {
		if v := strings.TrimSpace(getenv(name)); v != "" {
			return v
		}
		return def
	}
	positive := func(name string, def int) int {
		n, err := strconv.Atoi(optional(name, strconv.Itoa(def)))
		if err != nil || n <= 0 {
			errs = append(errs, fmt.Errorf("%s deve ser um número inteiro positivo", name))
		}
		return n
	}
	secret := func(name string) []byte {
		v := required(name)
		if v != "" && len(v) < 32 {
			errs = append(errs, fmt.Errorf("%s deve ter pelo menos 32 caracteres", name))
		}
		return []byte(v)
	}

	c := &Config{
		DatabaseURL:         required("DATABASE_URL"),
		AppBaseURL:          strings.TrimRight(required("APP_BASE_URL"), "/"),
		RedactionHMACKey:    secret("REDACTION_HMAC_KEY"),
		SessionSecret:       secret("SESSION_SECRET"),
		MaxUploadBytes:      int64(positive("MAX_UPLOAD_MB", 20)) << 20,
		HTTPListen:          optional("HTTP_LISTEN", ":8080"),
		SyslogListen:        optional("SYSLOG_LISTEN", ":5514"),
		SyslogRetentionDays: positive("SYSLOG_RETENTION_DAYS", 30),
		SyslogMaxGB:         positive("SYSLOG_MAX_GB", 20),
	}
	if c.AppBaseURL != "" {
		if u, err := url.Parse(c.AppBaseURL); err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
			errs = append(errs, errors.New("APP_BASE_URL deve ser uma URL completa, como https://rede.exemplo.com.br"))
		}
	}
	if v := required("ENCRYPTION_KEY"); v != "" {
		key, err := base64.StdEncoding.DecodeString(v)
		if err != nil || len(key) != 32 {
			errs = append(errs, errors.New("ENCRYPTION_KEY deve ter 32 bytes em base64 (openssl rand -base64 32)"))
		}
		c.EncryptionKey = key
	}
	if err := c.LogLevel.UnmarshalText([]byte(optional("LOG_LEVEL", "info"))); err != nil {
		errs = append(errs, errors.New("LOG_LEVEL deve ser debug, info, warn ou error"))
	}
	enabled, err := strconv.ParseBool(optional("SYSLOG_ENABLED", "false"))
	if err != nil {
		errs = append(errs, errors.New("SYSLOG_ENABLED deve ser true ou false"))
	}
	c.SyslogEnabled = enabled
	for part := range strings.SplitSeq(getenv("SYSLOG_ALLOWED_CIDRS"), ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		p, err := netip.ParsePrefix(part)
		if err != nil {
			errs = append(errs, fmt.Errorf("SYSLOG_ALLOWED_CIDRS: %q não é um CIDR válido", part))
			continue
		}
		c.SyslogAllowedCIDRs = append(c.SyslogAllowedCIDRs, p.Masked())
	}
	if c.SyslogEnabled && len(c.SyslogAllowedCIDRs) == 0 {
		errs = append(errs, errors.New("SYSLOG_ALLOWED_CIDRS é obrigatória com o syslog ligado"))
	}
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	return c, nil
}

// FromEnv loads the configuration from the process environment.
func FromEnv() (*Config, error) { return Load(os.Getenv) }
