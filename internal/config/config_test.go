package config

import (
	"encoding/base64"
	"strings"
	"testing"
)

func validEnv() map[string]string {
	return map[string]string{
		"DATABASE_URL":       "postgres://localhost/x",
		"APP_BASE_URL":       "https://rede.example.com/",
		"ENCRYPTION_KEY":     base64.StdEncoding.EncodeToString(make([]byte, 32)),
		"REDACTION_HMAC_KEY": strings.Repeat("a", 32),
		"SESSION_SECRET":     strings.Repeat("b", 32),
	}
}

func TestLoad(t *testing.T) {
	env := validEnv()
	c, err := Load(func(k string) string { return env[k] })
	if err != nil {
		t.Fatal(err)
	}
	if c.AppBaseURL != "https://rede.example.com" || c.MaxUploadBytes != 20<<20 || c.SyslogListen != ":5514" {
		t.Fatalf("unexpected defaults: %+v", c)
	}
}

func TestLoadRejects(t *testing.T) {
	cases := map[string]struct{ key, value, want string }{
		"missing database":    {"DATABASE_URL", "", "DATABASE_URL"},
		"short key":           {"ENCRYPTION_KEY", "YWJj", "ENCRYPTION_KEY"},
		"weak hmac":           {"REDACTION_HMAC_KEY", "x", "REDACTION_HMAC_KEY"},
		"missing session":     {"SESSION_SECRET", "", "SESSION_SECRET"},
		"syslog without cidr": {"SYSLOG_ENABLED", "true", "SYSLOG_ALLOWED_CIDRS"},
		"bad url":             {"APP_BASE_URL", "rede", "APP_BASE_URL"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			env := validEnv()
			env[tc.key] = tc.value
			_, err := Load(func(k string) string { return env[k] })
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("want error about %s, got %v", tc.want, err)
			}
		})
	}
}
