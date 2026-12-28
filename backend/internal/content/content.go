// Package content is a tiny CMS: which blocks the homepage has, in which order, plus banners.
package content

import (
	"database/sql"
	"net/http"

	"keynook/internal/httpx"
)

type Service struct{ DB *sql.DB }

func (s *Service) Routes(mux *http.ServeMux) {
	mux.Handle("GET /api/content/home", httpx.Handler(s.home))
	mux.Handle("GET /api/content/banners", httpx.Handler(s.banners))
	mux.Handle("GET /api/content/shortcuts", httpx.Handler(s.shortcuts))
}

// home returns only the layout. Each block says where to fetch its own data,
// so adding, hiding or reordering blocks is a database change, not a frontend release.
func (s *Service) home(w http.ResponseWriter, r *http.Request) error {
	return s.rows(w, r, `SELECT id::text, kind, title, endpoint, link FROM content.blocks WHERE enabled ORDER BY position`,
		"id", "kind", "title", "endpoint", "link")
}

func (s *Service) banners(w http.ResponseWriter, r *http.Request) error {
	return s.rows(w, r, `SELECT title, subtitle, cta, link, hue::text FROM content.banners ORDER BY position`,
		"title", "subtitle", "cta", "link", "hue")
}

func (s *Service) shortcuts(w http.ResponseWriter, r *http.Request) error {
	return s.rows(w, r, `SELECT label, icon, link FROM content.shortcuts ORDER BY position`, "label", "icon", "link")
}

// rows sends the result of an all-text query as {"items": [{name: value}]}.
func (s *Service) rows(w http.ResponseWriter, r *http.Request, query string, names ...string) error {
	rows, err := s.DB.QueryContext(r.Context(), query)
	if err != nil {
		return err
	}
	defer rows.Close()
	items := []map[string]string{}
	for rows.Next() {
		values := make([]string, len(names))
		targets := make([]any, len(names))
		for i := range values {
			targets[i] = &values[i]
		}
		if err := rows.Scan(targets...); err != nil {
			return err
		}
		item := map[string]string{}
		for i, n := range names {
			item[n] = values[i]
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	return httpx.JSON(w, map[string]any{"items": items})
}
