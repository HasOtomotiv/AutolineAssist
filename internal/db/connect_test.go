package db

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type fakeDriver struct {
	logins atomic.Int32
	err    error
}

type fakeConn struct{}

func (fakeConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("not used") }
func (fakeConn) Close() error                        { return nil }
func (fakeConn) Begin() (driver.Tx, error)           { return nil, errors.New("not used") }

func (d *fakeDriver) Open(string) (driver.Conn, error) {
	d.logins.Add(1)
	time.Sleep(20 * time.Millisecond)
	if d.err != nil {
		return nil, d.err
	}
	return fakeConn{}, nil
}

// pingAll sends 10 requests together and then one more.
func pingAll(d *fakeDriver) error {
	pool := sql.OpenDB(newLoginGuard(d, ""))
	defer pool.Close()
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() { _ = pool.Ping() })
	}
	wg.Wait()
	return pool.Ping()
}

func TestRejectedLoginIsNotRepeated(t *testing.T) {
	for _, text := range []string{
		"SQLDriverConnect: {08001} [Kerridge][KISAM ODBC Driver 64][KISAM]Authorization required: Incorrect username or password",
		"SQLDriverConnect: {28000} Login failed",
	} {
		d := &fakeDriver{err: errors.New(text)}
		err := pingAll(d)
		var rejected *LoginRejectedError
		if !errors.As(err, &rejected) || !errors.Is(err, d.err) {
			t.Errorf("got %v", err)
		}
		if n := d.logins.Load(); n != 1 {
			t.Errorf("%d logins, want 1", n)
		}
	}
}

func TestOtherErrorsAreRepeated(t *testing.T) {
	d := &fakeDriver{err: errors.New("SQLDriverConnect: {08001} connection timed out")}
	if err := pingAll(d); err != d.err {
		t.Errorf("got %v", err)
	}
	if n := d.logins.Load(); n != 11 {
		t.Errorf("%d logins, want 11", n)
	}
}

func TestLogin(t *testing.T) {
	if err := pingAll(&fakeDriver{}); err != nil {
		t.Error(err)
	}
}

func TestWaitingStopsWithContext(t *testing.T) {
	g := newLoginGuard(&fakeDriver{}, "")
	g.turn <- struct{}{} // another login is running
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	if _, err := g.Connect(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("got %v", err)
	}
}
