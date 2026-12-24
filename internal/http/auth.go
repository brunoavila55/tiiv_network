package httpapi

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/brunoavila55/tiiv_network/internal/audit"
	"github.com/brunoavila55/tiiv_network/internal/auth"
	"github.com/brunoavila55/tiiv_network/internal/store"
)

type userJSON struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Name     string `json:"name"`
}

type sessionJSON struct {
	User      userJSON `json:"user"`
	CSRFToken string   `json:"csrf_token"`
}

func (s *Server) publicAuthRoutes(r chi.Router) {
	r.Get("/setup", func(w http.ResponseWriter, r *http.Request) {
		n, err := s.Q.CountUsers(r.Context())
		if err != nil {
			s.fail(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]bool{"needed": n == 0})
	})
	r.Post("/setup", s.setup)
	r.Post("/login", s.login)
}

func (s *Server) authRoutes(r chi.Router) {
	r.Get("/session", func(w http.ResponseWriter, r *http.Request) {
		sess := session(r)
		writeJSON(w, http.StatusOK, sessionJSON{userJSON{sess.UserID, sess.Username, sess.Name}, sess.CsrfToken})
	})
	r.Post("/logout", s.logout)
	r.Get("/users", s.listUsers)
	r.Post("/users", s.createUser)
	r.Post("/users/{id}/password", s.setPassword)
	r.Post("/users/{id}/disabled", s.setDisabled)
	r.Get("/mcp-tokens", s.listTokens)
	r.Post("/mcp-tokens", s.createToken)
	r.Post("/mcp-tokens/{id}/revoke", s.revokeToken)
	r.Get("/audit", s.listAudit)
}

type credentials struct {
	Username string `json:"username"`
	Name     string `json:"name"`
	Password string `json:"password"`
}

func (s *Server) setup(w http.ResponseWriter, r *http.Request) {
	var in credentials
	if !decode(w, r, &in) {
		return
	}
	u, err := s.Auth.Setup(r.Context(), in.Username, in.Name, in.Password)
	if errors.Is(err, auth.ErrSetupDone) {
		writeError(w, http.StatusConflict, "ja_configurado", "O primeiro usuário já foi criado. Entre com ele.")
		return
	}
	if s.userInputError(w, err) {
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.startSession(w, r, u, "setup")
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var in credentials
	if !decode(w, r, &in) {
		return
	}
	key := remoteHost(r) + "|" + auth.NormalizeUsername(in.Username)
	if s.logins.blocked(key) {
		writeError(w, http.StatusTooManyRequests, "muitas_tentativas", "Muitas tentativas seguidas. Espere 10 minutos e tente de novo.")
		return
	}
	u, err := s.Auth.CheckLogin(r.Context(), in.Username, in.Password)
	if errors.Is(err, auth.ErrInvalidLogin) {
		s.logins.fail(key)
		writeError(w, http.StatusUnauthorized, "login_invalido", "Usuário ou senha incorretos.")
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.logins.reset(key)
	s.startSession(w, r, u, "login")
}

func (s *Server) startSession(w http.ResponseWriter, r *http.Request, u store.User, action string) {
	token, csrf, err := s.Auth.StartSession(r.Context(), u.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if err := audit.Log(r.Context(), s.Q, audit.Actor{UserID: u.ID}, action, "", nil); err != nil {
		s.fail(w, r, err)
		return
	}
	setSessionCookie(w, token, int(auth.SessionTTL/time.Second))
	writeJSON(w, http.StatusOK, sessionJSON{userJSON{u.ID, u.Username, u.Name}, csrf})
}

func setSessionCookie(w http.ResponseWriter, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Value: value, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode,
	})
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookie); err == nil {
		if err := s.Auth.EndSession(r.Context(), c.Value); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	setSessionCookie(w, "", -1)
	w.WriteHeader(http.StatusNoContent)
}

// userInputError answers validation errors of user data.
func (s *Server) userInputError(w http.ResponseWriter, err error) bool {
	switch {
	case errors.Is(err, auth.ErrWeakPassword):
		writeError(w, http.StatusUnprocessableEntity, "senha_fraca", "A senha precisa ter pelo menos 10 caracteres.")
	case errors.Is(err, auth.ErrMissingName):
		writeError(w, http.StatusUnprocessableEntity, "campo_obrigatorio", "Informe o nome e o usuário.")
	default:
		return false
	}
	return true
}

func (s *Server) listUsers(w http.ResponseWriter, r *http.Request) {
	users, err := s.Q.ListUsers(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": users})
}

func (s *Server) createUser(w http.ResponseWriter, r *http.Request) {
	var in credentials
	if !decode(w, r, &in) {
		return
	}
	u, err := s.Auth.CreateUser(r.Context(), s.Q, in.Username, in.Name, in.Password)
	if s.userInputError(w, err) {
		return
	}
	if err == nil {
		err = audit.Log(r.Context(), s.Q, actor(r), "usuario_criado", u.Username, nil)
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, userJSON{u.ID, u.Username, u.Name})
}

func (s *Server) setPassword(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var in struct {
		Password string `json:"password"`
	}
	if !decode(w, r, &in) {
		return
	}
	if err := auth.ValidatePassword(in.Password); s.userInputError(w, err) {
		return
	}
	u, err := s.Q.GetUser(r.Context(), id)
	if err == nil {
		err = s.Q.SetUserPassword(r.Context(), store.SetUserPasswordParams{ID: id, PasswordHash: auth.HashPassword(in.Password)})
	}
	if err == nil && id != session(r).UserID {
		err = s.Q.DeleteUserSessions(r.Context(), id)
	}
	if err == nil {
		err = audit.Log(r.Context(), s.Q, actor(r), "senha_trocada", u.Username, nil)
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) setDisabled(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var in struct {
		Disabled bool `json:"disabled"`
	}
	if !decode(w, r, &in) {
		return
	}
	if id == session(r).UserID {
		writeError(w, http.StatusUnprocessableEntity, "proprio_usuario", "Você não pode desativar o próprio usuário.")
		return
	}
	u, err := s.Q.GetUser(r.Context(), id)
	if err == nil {
		err = s.Q.SetUserDisabled(r.Context(), store.SetUserDisabledParams{ID: id, Disabled: in.Disabled})
	}
	if err == nil {
		err = audit.Log(r.Context(), s.Q, actor(r), "usuario_desativado", u.Username, map[string]any{"desativado": in.Disabled})
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) listTokens(w http.ResponseWriter, r *http.Request) {
	tokens, err := s.Q.ListMCPTokens(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": tokens, "mcp_url": s.Cfg.AppBaseURL + "/mcp"})
}

func (s *Server) createToken(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name  string `json:"name"`
		Scope string `json:"scope"`
	}
	if !decode(w, r, &in) {
		return
	}
	if strings.TrimSpace(in.Name) == "" || (in.Scope != "read" && in.Scope != "read_write") {
		writeError(w, http.StatusUnprocessableEntity, "campo_obrigatorio", "Dê um nome ao token e escolha o que ele pode fazer.")
		return
	}
	t, value, err := s.Auth.CreateMCPToken(r.Context(), session(r).UserID, in.Name, in.Scope)
	if err == nil {
		err = audit.Log(r.Context(), s.Q, actor(r), "token_criado", t.Name, map[string]any{"escopo": t.Scope})
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": t.ID, "name": t.Name, "scope": t.Scope, "token": value})
}

func (s *Server) revokeToken(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	n, err := s.Q.RevokeMCPToken(r.Context(), id)
	if err == nil && n > 0 {
		err = audit.Log(r.Context(), s.Q, actor(r), "token_revogado", strconv.FormatInt(id, 10), nil)
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) listAudit(w http.ResponseWriter, r *http.Request) {
	const limit = 100
	p := store.ListAuditParams{Limit: limit}
	if v, err := strconv.ParseInt(r.URL.Query().Get("before"), 10, 64); err == nil {
		p.BeforeID = &v
	}
	items, err := s.Q.ListAudit(r.Context(), p)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "has_more": len(items) == limit})
}
