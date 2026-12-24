package httpapi

import (
	"context"
	"crypto/subtle"
	"net"
	"net/http"
	"runtime/debug"
	"sync"
	"time"

	"github.com/go-chi/chi/v5/middleware"
)

const sessionCookie = "tiiv_session"

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "same-origin")
		h.Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		next.ServeHTTP(w, r)
	})
}

func noStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

// logRequests never logs query strings: searches may contain configuration text.
func (s *Server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)
		s.Log.Debug("request", "method", r.Method, "path", r.URL.Path, "status", ww.Status(),
			"ms", time.Since(start).Milliseconds(), "request_id", middleware.GetReqID(r.Context()))
	})
}

func (s *Server) recoverPanics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				if v == http.ErrAbortHandler { //nolint:errorlint // v is any, compared by identity as net/http does
					panic(v)
				}
				s.Log.Error("panic", "path", r.URL.Path, "stack", string(debug.Stack()))
				writeError(w, http.StatusInternalServerError, "erro_interno", "Algo deu errado no servidor. Tente de novo em instantes.")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// requireSession loads the session and checks the CSRF token of every mutation.
func (s *Server) requireSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(sessionCookie)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "sem_sessao", "Entre com seu usuário para continuar.")
			return
		}
		sess, err := s.Auth.Session(r.Context(), c.Value)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "sem_sessao", "Sua sessão terminou. Entre de novo.")
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead &&
			subtle.ConstantTimeCompare([]byte(r.Header.Get("X-CSRF-Token")), []byte(sess.CsrfToken)) != 1 {
			writeError(w, http.StatusForbidden, "csrf", "A página ficou desatualizada. Recarregue e tente de novo.")
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, sess)))
	})
}

// loginLimiter blocks a source after repeated failures.
type loginLimiter struct {
	mu   sync.Mutex
	seen map[string]*attempts
}

type attempts struct {
	count int
	since time.Time
}

const (
	loginMaxFailures = 10
	loginWindow      = 10 * time.Minute
)

func newLoginLimiter() *loginLimiter { return &loginLimiter{seen: map[string]*attempts{}} }

func (l *loginLimiter) blocked(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	a := l.seen[key]
	return a != nil && time.Since(a.since) < loginWindow && a.count >= loginMaxFailures
}

func (l *loginLimiter) fail(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.seen) > 10000 {
		clear(l.seen)
	}
	a := l.seen[key]
	if a == nil || time.Since(a.since) >= loginWindow {
		a = &attempts{since: time.Now()}
		l.seen[key] = a
	}
	a.count++
}

func (l *loginLimiter) reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.seen, key)
}

func remoteHost(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
