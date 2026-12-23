package session

import (
	"net/http"
	"time"

	"github.com/alexedwards/scs/pgxstore"
	"github.com/alexedwards/scs/v2"
	"github.com/jackc/pgx/v5/pgxpool"
)

// NewManager configures an scs session manager backed by PostgreSQL.
// Cookies default to non-persistent browser-session cookies; persistent
// sessions opt in per request via RememberMe(ctx, true) up to rememberLifetime.
func NewManager(pool *pgxpool.Pool, cookieName string, rememberLifetime time.Duration, secure bool) *scs.SessionManager {
	sm := scs.New()
	sm.Store = pgxstore.New(pool)
	sm.Lifetime = rememberLifetime
	sm.Cookie.Name = cookieName
	sm.Cookie.HttpOnly = true
	sm.Cookie.SameSite = http.SameSiteLaxMode
	sm.Cookie.Persist = false
	sm.Cookie.Secure = secure
	sm.Cookie.Path = "/"
	return sm
}
