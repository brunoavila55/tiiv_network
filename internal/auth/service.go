package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/brunoavila55/tiiv_network/internal/store"
)

// SessionTTL is how long a login lasts.
const SessionTTL = 14 * 24 * time.Hour

// MCPTokenPrefix makes leaked tokens easy to spot.
const MCPTokenPrefix = "tiiv_"

const minPasswordLen = 10

// Errors returned to callers. Messages are shown to the user.
var (
	ErrInvalidLogin = errors.New("usuário ou senha incorretos")
	ErrSetupDone    = errors.New("o primeiro usuário já foi criado")
	ErrInvalidToken = errors.New("token inválido ou revogado")
	ErrWeakPassword = fmt.Errorf("a senha precisa ter pelo menos %d caracteres", minPasswordLen)
	ErrMissingName  = errors.New("informe o nome e o usuário")
)

// dummyHash keeps the response time of unknown users equal to that of known ones.
var dummyHash = HashPassword("not a real password")

// Service issues and validates credentials.
type Service struct {
	db     *pgxpool.Pool
	q      *store.Queries
	secret []byte
}

// NewService creates a Service. secret keys the hashes of stored tokens.
func NewService(db *pgxpool.Pool, secret []byte) *Service {
	return &Service{db: db, q: store.New(db), secret: secret}
}

func (s *Service) hash(token string) []byte {
	m := hmac.New(sha256.New, s.secret)
	m.Write([]byte(token))
	return m.Sum(nil)
}

func randomToken() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

// NormalizeUsername returns the canonical form of a login name.
func NormalizeUsername(u string) string { return strings.ToLower(strings.TrimSpace(u)) }

// ValidatePassword checks the minimum length.
func ValidatePassword(password string) error {
	if len([]rune(password)) < minPasswordLen {
		return ErrWeakPassword
	}
	return nil
}

// CreateUser validates the data and stores a new user.
func (s *Service) CreateUser(ctx context.Context, q *store.Queries, username, name, password string) (store.User, error) {
	username, name = NormalizeUsername(username), strings.TrimSpace(name)
	if username == "" || name == "" {
		return store.User{}, ErrMissingName
	}
	if err := ValidatePassword(password); err != nil {
		return store.User{}, err
	}
	u, err := q.CreateUser(ctx, store.CreateUserParams{Username: username, Name: name, PasswordHash: HashPassword(password)})
	if err != nil {
		return store.User{}, fmt.Errorf("create user: %w", err)
	}
	return u, nil
}

// Setup creates the first user. It fails when any user already exists.
func (s *Service) Setup(ctx context.Context, username, name, password string) (store.User, error) {
	var u store.User
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if err := q.LockSetup(ctx); err != nil {
			return fmt.Errorf("lock setup: %w", err)
		}
		n, err := q.CountUsers(ctx)
		if err != nil {
			return fmt.Errorf("count users: %w", err)
		}
		if n > 0 {
			return ErrSetupDone
		}
		u, err = s.CreateUser(ctx, q, username, name, password)
		return err
	})
	return u, err
}

// CheckLogin returns the user when the credentials are right.
func (s *Service) CheckLogin(ctx context.Context, username, password string) (store.User, error) {
	u, err := s.q.GetUserByUsername(ctx, NormalizeUsername(username))
	if errors.Is(err, pgx.ErrNoRows) {
		CheckPassword(dummyHash, password)
		return store.User{}, ErrInvalidLogin
	}
	if err != nil {
		return store.User{}, fmt.Errorf("get user: %w", err)
	}
	if !CheckPassword(u.PasswordHash, password) {
		return store.User{}, ErrInvalidLogin
	}
	return u, nil
}

// StartSession creates a session and returns its cookie value and CSRF token.
func (s *Service) StartSession(ctx context.Context, userID int64) (token, csrf string, err error) {
	token, csrf = randomToken(), randomToken()
	err = s.q.CreateSession(ctx, store.CreateSessionParams{
		TokenHash: s.hash(token), UserID: userID, CsrfToken: csrf, ExpiresAt: time.Now().Add(SessionTTL),
	})
	if err != nil {
		return "", "", fmt.Errorf("create session: %w", err)
	}
	return token, csrf, nil
}

// Session returns the active session of a cookie value.
func (s *Service) Session(ctx context.Context, token string) (store.GetSessionRow, error) {
	return s.q.GetSession(ctx, s.hash(token))
}

// EndSession logs out.
func (s *Service) EndSession(ctx context.Context, token string) error {
	return s.q.DeleteSession(ctx, s.hash(token))
}

// CreateMCPToken stores a new token and returns its value, which is not recoverable later.
func (s *Service) CreateMCPToken(ctx context.Context, userID int64, name, scope string) (store.McpToken, string, error) {
	value := MCPTokenPrefix + randomToken()
	t, err := s.q.CreateMCPToken(ctx, store.CreateMCPTokenParams{
		Name: strings.TrimSpace(name), TokenHash: s.hash(value), Scope: scope, CreatedBy: userID,
	})
	if err != nil {
		return store.McpToken{}, "", fmt.Errorf("create mcp token: %w", err)
	}
	return t, value, nil
}

// MCPToken validates a bearer token and records its use.
func (s *Service) MCPToken(ctx context.Context, value string) (store.UseMCPTokenRow, error) {
	if !strings.HasPrefix(value, MCPTokenPrefix) {
		return store.UseMCPTokenRow{}, ErrInvalidToken
	}
	t, err := s.q.UseMCPToken(ctx, s.hash(value))
	if errors.Is(err, pgx.ErrNoRows) {
		return store.UseMCPTokenRow{}, ErrInvalidToken
	}
	if err != nil {
		return store.UseMCPTokenRow{}, fmt.Errorf("use mcp token: %w", err)
	}
	return t, nil
}
