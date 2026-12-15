// Package evil is the evil club app contract: who is visiting, where the app lives, and the
// server boilerplate every app needs (PORT, BASE_PATH, /healthz, -healthcheck, clean shutdown).
//
// Identity comes only from the X-Evil-Handle and X-Evil-Role headers. Caddy asks the auth app
// on every request, sets those headers, and deletes any copy the browser sent, so an app can
// trust them as long as it is only reachable through Caddy (compose uses expose, never ports).
package evil

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

// Header names set by Caddy after asking auth.
const (
	HeaderHandle = "X-Evil-Handle"
	HeaderRole   = "X-Evil-Role"
)

// Roles. Event organizers are kept inside each event, not here.
const (
	RoleMember = "member"
	RoleAdmin  = "admin"
)

// User is the visitor. The zero value is an anonymous visitor.
type User struct {
	Handle string // without the @; "" when not logged in
	Role   string // RoleMember or RoleAdmin; "" when not logged in
}

// LoggedIn reports whether the visitor has an account and is logged in.
func (u User) LoggedIn() bool { return u.Handle != "" }

// IsAdmin reports whether the visitor is a club admin.
func (u User) IsAdmin() bool { return u.Handle != "" && u.Role == RoleAdmin }

// UserFrom reads the visitor from the headers Caddy set.
func UserFrom(r *http.Request) User {
	h := strings.TrimPrefix(strings.TrimSpace(r.Header.Get(HeaderHandle)), "@")
	if h == "" {
		return User{}
	}
	role := r.Header.Get(HeaderRole)
	if role != RoleAdmin {
		role = RoleMember
	}
	return User{Handle: h, Role: role}
}

// Env returns the environment variable k, or def when it is unset or empty.
func Env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

// Base is BASE_PATH without a trailing slash: "/events/chess", or "" for an app served at the root.
func Base() string { return strings.TrimSuffix(Env("BASE_PATH", ""), "/") }

// Run serves h on PORT (default 8080) with /healthz added, and returns when the process gets
// SIGINT or SIGTERM, after letting open requests finish.
//
// Run with -healthcheck as the first argument, the binary instead checks /healthz on its own
// port and exits 0 or 1. That is the compose healthcheck: scratch images have no shell or wget.
func Run(h http.Handler) {
	addr := ":" + Env("PORT", "8080")
	if len(os.Args) > 1 && strings.TrimLeft(os.Args[1], "-") == "healthcheck" {
		os.Exit(Healthcheck(addr))
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok")) })
	mux.Handle("/", h)

	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		srv.Shutdown(sctx)
	}()

	log.Printf("listening on %s%s/", addr, Base())
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

// Healthcheck asks the server on addr (":8080") for /healthz and returns an exit code.
func Healthcheck(addr string) int {
	c := http.Client{Timeout: 3 * time.Second}
	res, err := c.Get("http://127.0.0.1" + addr + "/healthz")
	if err != nil {
		return 1
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}
