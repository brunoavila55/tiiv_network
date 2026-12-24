// Package topology manages links and paths of the network map.
package topology

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/brunoavila55/tiiv_network/internal/audit"
	"github.com/brunoavila55/tiiv_network/internal/store"
)

// Errors shown to the user or to Claude Code.
var (
	ErrSameDevice     = errors.New("uma ligação precisa de dois equipamentos diferentes")
	ErrDuplicateLink  = errors.New("esta ligação já existe")
	ErrLinkConfirmed  = errors.New("a ligação já foi confirmada pelo usuário e não pode ser alterada por aqui")
	ErrDuplicatePath  = errors.New("já existe um caminho com este nome")
	ErrPathTooShort   = errors.New("um caminho precisa de pelo menos dois equipamentos")
	ErrDeviceNotFound = errors.New("equipamento não encontrado")
)

// LinkInput describes a link in any device order. Empty fields mean "not informed".
type LinkInput struct {
	DeviceA, DeviceB       int64
	InterfaceA, InterfaceB string
	Kind, Role, Note       string
	CapacityMbps           *int64
	Origin, Status, Reason string
}

// PathInput describes a path by its devices in order.
type PathInput struct {
	Name, Kind, Note   string
	DeviceIDs          []int64
	CreateMissingLinks bool
	Origin             string // origin of the links created on the way
}

// Service changes the map. Every change is audited and keeps the reading queue order up to date.
type Service struct {
	db *pgxpool.Pool
	q  *store.Queries
}

// New creates a Service.
func New(db *pgxpool.Pool) *Service { return &Service{db: db, q: store.New(db)} }

var errNotImplemented = errors.New("not implemented")

// CreateLink stores a link in canonical order (lower device id first, interfaces swapped along).
func (s *Service) CreateLink(_ context.Context, _ audit.Actor, _ LinkInput) (store.Link, error) {
	return store.Link{}, errNotImplemented
}

// CompleteLink fills only the empty fields of an existing link. It is what Claude Code may do:
// it never changes a filled field, never downgrades or removes a confirmed link.
func (s *Service) CompleteLink(_ context.Context, _ audit.Actor, _ int64, _ LinkInput) (store.Link, error) {
	return store.Link{}, errNotImplemented
}

// CreatePath stores a path at the end of the order of its kind.
func (s *Service) CreatePath(_ context.Context, _ audit.Actor, _ PathInput) (store.Path, error) {
	return store.Path{}, errNotImplemented
}
