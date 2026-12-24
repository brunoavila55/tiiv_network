// Package httpapi serves the JSON API used by the web interface. The contract is in docs/api.md.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/brunoavila55/tiiv_network/internal/audit"
	"github.com/brunoavila55/tiiv_network/internal/auth"
	"github.com/brunoavila55/tiiv_network/internal/config"
	"github.com/brunoavila55/tiiv_network/internal/store"
)

// Server holds the dependencies of the handlers.
type Server struct {
	Cfg  *config.Config
	DB   *pgxpool.Pool
	Q    *store.Queries
	Auth *auth.Service
	Log  *slog.Logger
	MCP  http.Handler // mounted at /mcp, does its own authentication
	Web  fs.FS

	logins *loginLimiter
}

// Handler builds the router.
func (s *Server) Handler() http.Handler {
	s.logins = newLoginLimiter()
	r := chi.NewRouter()
	r.Use(middleware.RequestID, s.logRequests, s.recoverPanics, securityHeaders)

	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := s.DB.Ping(ctx); err != nil {
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		_, _ = io.WriteString(w, "ok")
	})
	if s.MCP != nil {
		r.Handle("/mcp", s.MCP)
	}
	r.Route("/api", func(r chi.Router) {
		r.Use(noStore, http.NewCrossOriginProtection().Handler)
		s.publicAuthRoutes(r)
		r.Group(func(r chi.Router) {
			r.Use(s.requireSession)
			s.authRoutes(r)
			s.backupRoutes(r)
			s.queueRoutes(r)
			s.deviceRoutes(r)
			s.topologyRoutes(r)
			s.findingRoutes(r)
			s.overviewRoutes(r)
			s.logRoutes(r)
		})
		r.NotFound(func(w http.ResponseWriter, _ *http.Request) {
			writeError(w, http.StatusNotFound, "nao_encontrado", "Este endereço não existe.")
		})
	})
	r.NotFound(s.serveApp)
	return r
}

// serveApp serves the frontend and falls back to index.html for client side routes.
func (s *Server) serveApp(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	if info, err := fs.Stat(s.Web, name); err != nil || info.IsDir() {
		if strings.HasPrefix(name, "assets/") {
			http.NotFound(w, r)
			return
		}
		name = "index.html"
	}
	if strings.HasPrefix(name, "assets/") {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "no-cache")
	}
	http.ServeFileFS(w, r, s.Web, name) //nolint:gosec // name is cleaned and s.Web is an embedded read-only FS
}

// --- helpers shared by the handlers ---

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// writeError sends a message in Portuguese that tells the user what to do.
func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]apiError{"error": {code, message}})
}

// fail handles unexpected errors. Not found and duplicates get a clear answer, the rest is logged.
func (s *Server) fail(w http.ResponseWriter, r *http.Request, err error) {
	var pg *pgconn.PgError
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		writeError(w, http.StatusNotFound, "nao_encontrado", "Este registro não existe mais. Atualize a página.")
	case errors.As(err, &pg) && pg.Code == "23505":
		writeError(w, http.StatusConflict, "duplicado", "Já existe um registro igual.")
	case errors.Is(err, context.Canceled):
	default:
		// PostgreSQL errors can quote row values in Detail, so only code and message are logged.
		s.Log.Error("request failed", "path", r.URL.Path, "request_id", middleware.GetReqID(r.Context()), "error", err.Error())
		writeError(w, http.StatusInternalServerError, "erro_interno", "Algo deu errado no servidor. Tente de novo em instantes.")
	}
}

// decode reads a JSON body of up to 1 MB. It answers the request itself when it returns false.
func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, "pedido_invalido", "Os dados enviados não estão no formato esperado.")
		return false
	}
	return true
}

// pathID reads a numeric URL parameter. It answers the request itself when it returns false.
func pathID(w http.ResponseWriter, r *http.Request, name string) (int64, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, name), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusNotFound, "nao_encontrado", "Este registro não existe.")
		return 0, false
	}
	return id, true
}

type ctxKey struct{}

// session returns the logged in user. Only valid behind requireSession.
func session(r *http.Request) store.GetSessionRow {
	sess, _ := r.Context().Value(ctxKey{}).(store.GetSessionRow)
	return sess
}

func actor(r *http.Request) audit.Actor { return audit.Actor{UserID: session(r).UserID} }
