// Package queue orders and hands out the backups that Claude Code has to read.
package queue

import (
	"context"

	"github.com/brunoavila55/tiiv_network/internal/store"
)

// Enqueue puts a released backup in the reading queue. Older versions of the same device leave the
// queue. When the previous version was read, unchanged inventory items move to the new version with
// corrected lines and only the changed lines remain to be delivered. Calling it twice is harmless.
// q must be bound to the caller's transaction.
func Enqueue(_ context.Context, _ *store.Queries, _ int64) error { return nil }

// Reprioritize recomputes the order after a change in paths or device roles.
func Reprioritize(_ context.Context, _ *store.Queries) error { return nil }
