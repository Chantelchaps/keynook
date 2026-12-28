// KeyNook: a demo marketplace for digital keys. One Go program serves the API and the website.
package main

import (
	"cmp"
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"keynook/internal/db"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	conn, err := db.Open(ctx, cmp.Or(os.Getenv("DATABASE_URL"), "postgres://keynook:keynook@localhost:5432/keynook?sslmode=disable"))
	if err != nil {
		log.Fatal(err)
	}
	if err := db.Prepare(ctx, conn); err != nil {
		log.Fatal(err)
	}

	server := &http.Server{
		Addr:              ":" + cmp.Or(os.Getenv("PORT"), "8080"),
		Handler:           newApp(conn, cmp.Or(os.Getenv("STATIC_DIR"), "../frontend/dist")),
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		<-ctx.Done() // the host asked us to stop: finish running requests first
		wait, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		server.Shutdown(wait)
	}()
	log.Printf("listening on %s", server.Addr)
	if err := server.ListenAndServe(); err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
