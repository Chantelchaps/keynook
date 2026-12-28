package main

import (
	"database/sql"
	"net/http"
	"os"
	"path/filepath"

	"keynook/internal/auth"
	"keynook/internal/catalog"
	"keynook/internal/content"
	"keynook/internal/deals"
	"keynook/internal/httpx"
	"keynook/internal/orders"
	"keynook/internal/sales"
)

// newApp connects every service to its web addresses.
func newApp(conn *sql.DB, staticDir string) http.Handler {
	cat := &catalog.Service{DB: conn}
	users := &auth.Service{DB: conn}

	mux := http.NewServeMux()
	cat.Routes(mux)
	users.Routes(mux)
	(&content.Service{DB: conn}).Routes(mux)
	(&deals.Service{DB: conn, Catalog: cat}).Routes(mux)
	(&sales.Service{DB: conn, Catalog: cat}).Routes(mux)
	(&orders.Service{DB: conn, Auth: users, Payments: orders.Simulated{}}).Routes(mux)

	mux.Handle("GET /healthz", httpx.Handler(func(w http.ResponseWriter, r *http.Request) error {
		if err := conn.PingContext(r.Context()); err != nil {
			return err
		}
		return httpx.JSON(w, map[string]string{"status": "ok"})
	}))
	mux.Handle("/api/", httpx.Handler(func(http.ResponseWriter, *http.Request) error {
		return httpx.Fail(http.StatusNotFound, "Unknown API address.")
	}))
	mux.Handle("/", website(staticDir))
	return mux
}

// website serves the built React files. Any other address gets index.html,
// because pages such as /cart exist only inside the React app.
func website(dir string) http.Handler {
	files := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		info, err := os.Stat(filepath.Join(dir, filepath.Clean("/"+r.URL.Path)))
		if err != nil || info.IsDir() {
			w.Header().Set("Cache-Control", "no-cache")
			http.ServeFile(w, r, filepath.Join(dir, "index.html"))
			return
		}
		files.ServeHTTP(w, r)
	})
}
