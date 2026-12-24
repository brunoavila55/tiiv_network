package httpapi

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/brunoavila55/tiiv_network/internal/auth"
	"github.com/brunoavila55/tiiv_network/internal/config"
	"github.com/brunoavila55/tiiv_network/internal/store"
	"github.com/brunoavila55/tiiv_network/internal/testdb"
)

// newTestServer returns a server on a fresh database.
func newTestServer(t *testing.T) *Server {
	t.Helper()
	db := testdb.New(t)
	return &Server{
		Cfg: &config.Config{AppBaseURL: "https://rede.example.com", MaxUploadBytes: 1 << 20,
			EncryptionKey: make([]byte, 32), RedactionHMACKey: []byte(strings.Repeat("k", 32))},
		DB: db, Q: store.New(db), Auth: auth.NewService(db, []byte("test-secret")),
		Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Web: fstest.MapFS{"index.html": {Data: []byte("app")}},
	}
}

// client keeps the session of a logged in user.
type client struct {
	t      *testing.T
	h      http.Handler
	cookie *http.Cookie
	csrf   string
}

// newClient creates the first user and logs in.
func newClient(t *testing.T, s *Server) *client {
	t.Helper()
	c := &client{t: t, h: s.Handler()}
	res := c.do("POST", "/api/setup", `{"username":"Ana","name":"Ana","password":"senha-de-teste"}`)
	if res.Code != http.StatusOK {
		t.Fatalf("setup: %d %s", res.Code, res.Body)
	}
	var sess sessionJSON
	if err := json.Unmarshal(res.Body.Bytes(), &sess); err != nil {
		t.Fatal(err)
	}
	c.cookie, c.csrf = res.Result().Cookies()[0], sess.CSRFToken
	return c
}

func (c *client) do(method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if c.cookie != nil {
		req.AddCookie(c.cookie)
		req.Header.Set("X-CSRF-Token", c.csrf)
	}
	rec := httptest.NewRecorder()
	c.h.ServeHTTP(rec, req)
	return rec
}

func TestAuthFlow(t *testing.T) {
	s := newTestServer(t)
	c := newClient(t, s)
	if !c.cookie.HttpOnly || !c.cookie.Secure || c.cookie.SameSite != http.SameSiteLaxMode {
		t.Fatalf("unsafe cookie: %+v", c.cookie)
	}
	if r := c.do("GET", "/api/session", ""); r.Code != 200 {
		t.Fatalf("session: %d", r.Code)
	}
	if r := c.do("POST", "/api/setup", `{"username":"b","name":"B","password":"senha-de-teste"}`); r.Code != http.StatusConflict {
		t.Fatalf("second setup must fail, got %d", r.Code)
	}
	if r := c.do("POST", "/api/login", `{"username":"ana","password":"errada-errada"}`); r.Code != http.StatusUnauthorized {
		t.Fatalf("wrong password: %d", r.Code)
	}
	if r := c.do("POST", "/api/mcp-tokens", `{"name":"noc","scope":"read"}`); r.Code != http.StatusCreated {
		t.Fatalf("token: %d %s", r.Code, r.Body)
	}
	csrf := c.csrf
	c.csrf = "x"
	if r := c.do("POST", "/api/mcp-tokens", `{"name":"noc","scope":"read"}`); r.Code != http.StatusForbidden {
		t.Fatalf("missing csrf accepted: %d", r.Code)
	}
	c.csrf = csrf
	if r := c.do("POST", "/api/logout", ""); r.Code != http.StatusNoContent {
		t.Fatalf("logout: %d", r.Code)
	}
	if r := c.do("GET", "/api/session", ""); r.Code != http.StatusUnauthorized {
		t.Fatalf("session survived logout: %d", r.Code)
	}
}
