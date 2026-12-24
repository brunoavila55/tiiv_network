package redact

import (
	"strings"
	"testing"
)

func TestExportFormats(t *testing.T) {
	for _, s := range []string{
		`set security.passphrase="Synthetic678!"`,
		`add comment="senha: Synthetic678!"`,
		`add source="{\"password\":\"Synthetic678!\"}"`,
		`{"password":"Synthetic678!"}`,
		`snmp-agent usm-user v3 ana authentication-mode sha2-256 cipher Synthetic678!`,
		`/tool fetch url="https://example.invalid/hook?access_token=Synthetic678!"`,
		`radius-server shared-key cipher Synthetic678!`,
		`ip ipsec pre-shared-key cipher Synthetic678!`,
		`add comment="Authorization: Bearer Synthetic678!"`,
		`/interface wifi security add passphrase=Synthetic678!`,
		`/user add password="São Paulo Synthetic678!"`,
	} {
		g := New([]byte("test")).Apply([]string{s}, nil)
		if strings.Contains(g.Lines[0], "Synthetic678!") {
			t.Errorf("not masked %s suspicions=%d", s, len(g.Suspicions))
		}
		if len(g.Suspicions) > 0 {
			t.Errorf("masked value still flagged: %s", g.Lines[0])
		}
	}
}
