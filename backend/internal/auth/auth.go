// Package auth handles accounts and login sessions.
//
// Passwords are stored as salted PBKDF2 hashes. A login creates a random token: the browser
// gets it in an HttpOnly cookie (JavaScript cannot read it) and we store only its SHA-256.
package auth

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/mail"
	"strconv"
	"strings"
	"time"

	"keynook/internal/httpx"
)

const (
	cookieName = "session"
	sessionAge = 7 * 24 * time.Hour
	iterations = 600_000 // OWASP's recommendation for PBKDF2-SHA256
)

type Service struct{ DB *sql.DB }

type User struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
}

func (s *Service) Routes(mux *http.ServeMux) {
	mux.Handle("POST /api/auth/register", httpx.Handler(s.register))
	mux.Handle("POST /api/auth/login", httpx.Handler(s.login))
	mux.Handle("POST /api/auth/logout", httpx.Handler(s.logout))
	mux.Handle("GET /api/auth/me", httpx.Handler(s.me))
}

type credentials struct{ Email, Name, Password string }

func (s *Service) register(w http.ResponseWriter, r *http.Request) error {
	var c credentials
	if err := httpx.Decode(w, r, &c); err != nil {
		return err
	}
	c.Email, c.Name = strings.ToLower(strings.TrimSpace(c.Email)), strings.TrimSpace(c.Name)
	if a, err := mail.ParseAddress(c.Email); err != nil || a.Address != c.Email {
		return httpx.Fail(http.StatusBadRequest, "Enter a valid email address.")
	}
	if c.Name == "" || len(c.Name) > 60 {
		return httpx.Fail(http.StatusBadRequest, "Enter your name (up to 60 characters).")
	}
	if len(c.Password) < 8 || len(c.Password) > 200 {
		return httpx.Fail(http.StatusBadRequest, "Use a password of at least 8 characters.")
	}
	hash, err := hashPassword(c.Password)
	if err != nil {
		return err
	}
	u := User{Email: c.Email, Name: c.Name}
	err = s.DB.QueryRowContext(r.Context(), `
		INSERT INTO auth.users(email, name, password_hash) VALUES ($1,$2,$3)
		ON CONFLICT (email) DO NOTHING RETURNING id`, u.Email, u.Name, hash).Scan(&u.ID)
	if errors.Is(err, sql.ErrNoRows) {
		return httpx.Fail(http.StatusConflict, "An account with this email already exists. Try signing in.")
	}
	if err != nil {
		return err
	}
	return s.startSession(w, r, u)
}

func (s *Service) login(w http.ResponseWriter, r *http.Request) error {
	var c credentials
	if err := httpx.Decode(w, r, &c); err != nil {
		return err
	}
	var u User
	var hash string
	err := s.DB.QueryRowContext(r.Context(), `SELECT id, email, name, password_hash FROM auth.users WHERE email = $1`,
		strings.ToLower(strings.TrimSpace(c.Email))).Scan(&u.ID, &u.Email, &u.Name, &hash)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	// Same message for both cases, so nobody can find out which emails have accounts here.
	if err != nil || len(c.Password) > 200 || !checkPassword(hash, c.Password) {
		return httpx.Fail(http.StatusUnauthorized, "Wrong email or password.")
	}
	return s.startSession(w, r, u)
}

func (s *Service) logout(w http.ResponseWriter, r *http.Request) error {
	if c, err := r.Cookie(cookieName); err == nil {
		if _, err := s.DB.ExecContext(r.Context(), `DELETE FROM auth.sessions WHERE token_hash = $1`, tokenHash(c.Value)); err != nil {
			return err
		}
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Path: "/", MaxAge: -1, HttpOnly: true})
	return httpx.JSON(w, map[string]bool{"ok": true})
}

func (s *Service) me(w http.ResponseWriter, r *http.Request) error {
	u, err := s.current(r)
	if err != nil {
		return err
	}
	return httpx.JSON(w, map[string]any{"user": u}) // user is null for guests
}

func (s *Service) startSession(w http.ResponseWriter, r *http.Request, u User) error {
	token := rand.Text() // 128+ bits of randomness
	expires := time.Now().Add(sessionAge)
	if _, err := s.DB.ExecContext(r.Context(), `INSERT INTO auth.sessions VALUES ($1,$2,$3)`, tokenHash(token), u.ID, expires); err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{
		Name: cookieName, Value: token, Path: "/", Expires: expires,
		HttpOnly: true, SameSite: http.SameSiteLaxMode,
		Secure: r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https",
	})
	return httpx.JSON(w, map[string]any{"user": u})
}

// current returns the signed-in user, or nil for a guest.
func (s *Service) current(r *http.Request) (*User, error) {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return nil, nil
	}
	var u User
	err = s.DB.QueryRowContext(r.Context(), `
		SELECT u.id, u.email, u.name FROM auth.sessions s JOIN auth.users u ON u.id = s.user_id
		WHERE s.token_hash = $1 AND s.expires_at > now()`, tokenHash(c.Value)).Scan(&u.ID, &u.Email, &u.Name)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// Require wraps a handler so only signed-in users reach it.
func (s *Service) Require(next func(http.ResponseWriter, *http.Request, User) error) httpx.Handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		u, err := s.current(r)
		if err != nil {
			return err
		}
		if u == nil {
			return httpx.Fail(http.StatusUnauthorized, "Please sign in first.")
		}
		return next(w, r, *u)
	}
}

func tokenHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// Stored as "iterations$salt$hash", so the iteration count can be raised later.
func hashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	rand.Read(salt)
	key, err := pbkdf2.Key(sha256.New, password, salt, iterations, 32)
	if err != nil {
		return "", err
	}
	enc := base64.RawStdEncoding.EncodeToString
	return fmt.Sprintf("%d$%s$%s", iterations, enc(salt), enc(key)), nil
}

func checkPassword(stored, password string) bool {
	parts := strings.Split(stored, "$")
	if len(parts) != 3 {
		return false
	}
	n, err1 := strconv.Atoi(parts[0])
	salt, err2 := base64.RawStdEncoding.DecodeString(parts[1])
	want, err3 := base64.RawStdEncoding.DecodeString(parts[2])
	if err1 != nil || err2 != nil || err3 != nil {
		return false
	}
	got, err := pbkdf2.Key(sha256.New, password, salt, n, len(want))
	return err == nil && subtle.ConstantTimeCompare(got, want) == 1
}
