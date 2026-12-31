package db

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"

	"github.com/jmoiron/sqlx"
	log "github.com/sirupsen/logrus"
)

// Open prepares the connection pool. Like sql.Open it does not connect yet.
//
// When Autoline rejects the user or password, no further login is tried until
// the program is restarted. Otherwise every request of every user would try the
// wrong password again and could lock the account.
func Open(driverName, dsn string) (*DB, error) {
	pool, err := sql.Open(driverName, dsn)
	if err != nil {
		return nil, err
	}
	defer pool.Close()
	return sqlx.NewDb(sql.OpenDB(newLoginGuard(pool.Driver(), dsn)), driverName), nil
}

// loginGuard is a driver.Connector that stops after a rejected login.
type loginGuard struct {
	driver driver.Driver
	dsn    string

	// loggedIn is set while logins succeed. Without it only one login runs at a
	// time, so requests that arrive together cannot all try a wrong password.
	loggedIn atomic.Bool
	turn     chan struct{}
	rejected atomic.Pointer[LoginRejectedError]
}

func newLoginGuard(d driver.Driver, dsn string) *loginGuard {
	return &loginGuard{driver: d, dsn: dsn, turn: make(chan struct{}, 1)}
}

// LoginRejectedError is returned for every query after a rejected login.
type LoginRejectedError struct{ Err error }

func (e *LoginRejectedError) Error() string {
	return fmt.Sprintf("Autoline rejected the user or password; no further login is tried. "+
		"Correct AutolineDS in autolineassist.toml and restart the program. %v", e.Err)
}

func (e *LoginRejectedError) Unwrap() error { return e.Err }

func (g *loginGuard) Driver() driver.Driver { return g.driver }

func (g *loginGuard) Connect(ctx context.Context) (driver.Conn, error) {
	if !g.loggedIn.Load() {
		select {
		case g.turn <- struct{}{}:
			defer func() { <-g.turn }()
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	if err := g.rejected.Load(); err != nil {
		return nil, err
	}

	conn, err := g.driver.Open(g.dsn)
	g.loggedIn.Store(err == nil)
	if err != nil && isLoginRejected(err) {
		rejected := &LoginRejectedError{Err: err}
		if g.rejected.CompareAndSwap(nil, rejected) {
			// The only error entry about this, with the text from the driver.
			log.WithError(err).Error("Autoline rejected the user or password; no further login is tried until the restart")
		}
		return nil, rejected
	}
	return conn, err
}

// ErrorLevel is the log level for a failed query. A rejected login is logged as
// an error only once, when it happens; the queries after it are debug entries.
func ErrorLevel(err error) log.Level {
	var rejected *LoginRejectedError
	if errors.As(err, &rejected) {
		return log.DebugLevel
	}
	return log.ErrorLevel
}

// isLoginRejected recognizes a wrong user or password. SQLSTATE 28000 is the
// standard code; the KISAM driver reports 08001 with a text instead.
func isLoginRejected(err error) bool {
	text := strings.ToLower(err.Error())
	return strings.Contains(text, "{28000}") || strings.Contains(text, "incorrect username or password")
}
