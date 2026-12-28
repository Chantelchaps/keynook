// Package httpx holds the small helpers every handler uses: JSON in, JSON out, clean errors.
package httpx

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
)

// Error is a problem we WANT the visitor to see (wrong password, out of stock...).
type Error struct {
	Status  int
	Message string
}

func (e Error) Error() string { return e.Message }

func Fail(status int, message string) error { return Error{status, message} }

// Handler lets a handler simply return an error. Unexpected errors are logged, not shown.
type Handler func(w http.ResponseWriter, r *http.Request) error

func (h Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	err := h(w, r)
	if err == nil {
		return
	}
	if r.Context().Err() != nil {
		return // the visitor already left (for example: typed another letter in search)
	}
	var known Error
	if !errors.As(err, &known) {
		log.Printf("ERROR %s %s: %v", r.Method, r.URL.Path, err)
		known = Error{http.StatusInternalServerError, "Something went wrong on our side. Please try again."}
	}
	write(w, known.Status, map[string]string{"error": known.Message})
}

func JSON(w http.ResponseWriter, v any) error {
	write(w, http.StatusOK, v)
	return nil
}

func write(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// Decode reads a JSON body. Demanding the JSON content type also blocks
// simple cross-site form posts (CSRF), together with the SameSite cookie.
func Decode(w http.ResponseWriter, r *http.Request, into any) error {
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		return Fail(http.StatusUnsupportedMediaType, "Send JSON.")
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(into); err != nil {
		return Fail(http.StatusBadRequest, "The request was not valid JSON.")
	}
	return nil
}
