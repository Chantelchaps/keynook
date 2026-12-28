// Package deals decides which products are today's deals and when the deal ends.
package deals

import (
	"database/sql"
	"net/http"
	"time"

	"keynook/internal/catalog"
	"keynook/internal/httpx"

	"github.com/lib/pq"
)

type Service struct {
	DB      *sql.DB
	Catalog *catalog.Service
}

func (s *Service) Routes(mux *http.ServeMux) {
	mux.Handle("GET /api/deals/today", httpx.Handler(s.today))
}

func (s *Service) today(w http.ResponseWriter, r *http.Request) error {
	var ids []int64
	err := s.DB.QueryRowContext(r.Context(),
		`SELECT COALESCE(array_agg(product_id ORDER BY position), '{}') FROM deals.items`).Scan(pq.Array(&ids))
	if err != nil {
		return err
	}
	items, err := s.Catalog.ByIDs(r.Context(), ids)
	if err != nil {
		return err
	}
	// The selection runs until midnight UTC, and the countdown in the UI uses this time.
	endsAt := time.Now().UTC().Truncate(24 * time.Hour).Add(24 * time.Hour)
	return httpx.JSON(w, map[string]any{"items": items, "endsAt": endsAt})
}
