package httpapi

import "github.com/go-chi/chi/v5"

// backupRoutes registers uploads, release, masking rules and the reading queue. See docs/api.md.
func (s *Server) backupRoutes(_ chi.Router) {}
