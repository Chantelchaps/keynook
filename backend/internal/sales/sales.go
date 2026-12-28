// Package sales counts units sold and turns that into the best-sellers list.
package sales

import (
	"context"
	"database/sql"
	"net/http"

	"keynook/internal/catalog"
	"keynook/internal/httpx"

	"github.com/lib/pq"
)

type Service struct {
	DB      *sql.DB
	Catalog *catalog.Service
}

func (s *Service) Routes(mux *http.ServeMux) {
	mux.Handle("GET /api/sales/best-sellers", httpx.Handler(s.bestSellers))
}

func (s *Service) bestSellers(w http.ResponseWriter, r *http.Request) error {
	var ids []int64
	err := s.DB.QueryRowContext(r.Context(), `
		SELECT COALESCE(array_agg(product_id ORDER BY units_sold DESC), '{}')
		FROM (SELECT * FROM sales.product_stats ORDER BY units_sold DESC LIMIT 10) top`).Scan(pq.Array(&ids))
	if err != nil {
		return err
	}
	items, err := s.Catalog.ByIDs(r.Context(), ids)
	if err != nil {
		return err
	}
	return httpx.JSON(w, map[string]any{"items": items})
}

// Record is called by checkout, inside its transaction, so counts and orders always agree.
func Record(ctx context.Context, tx *sql.Tx, productID int64, units int) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO sales.product_stats VALUES ($1, $2)
		ON CONFLICT (product_id) DO UPDATE SET units_sold = sales.product_stats.units_sold + EXCLUDED.units_sold`, productID, units)
	return err
}
