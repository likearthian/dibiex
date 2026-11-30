package database

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"net"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/stdlib"
)

const MaxQuerySessions = 16

func connectSQLPools(ctx context.Context, cfg Config, db, catalog *sql.DB) (*Client, error) {
	db.SetMaxOpenConns(MaxQuerySessions)
	db.SetMaxIdleConns(1)
	// Give catalog workers a dedicated pool that can replace a dead physical
	// connection without touching the editor sessions.
	catalog.SetMaxOpenConns(1)
	catalog.SetMaxIdleConns(1)
	if err := catalog.PingContext(ctx); err != nil {
		catalog.Close()
		db.Close()
		return nil, fmt.Errorf("connect %s: %w", cfg.Engine, err)
	}
	cfg.Password = ""
	return &Client{db: db, catalogDB: catalog, config: cfg}, nil
}

// CheckInteractiveSession checks a reused remote SQL session before any user
// statement has been sent. If the old transaction state is uncertain, return
// the replacement session with an error so the caller does not execute SQL.
func (c *Client) CheckInteractiveSession(ctx context.Context) (*Client, bool, error) {
	if c.parent == nil || (c.Engine() != PostgreSQL && c.Engine() != MySQL) {
		return c, false, nil
	}
	idle := false
	err := c.session.Raw(func(conn any) error {
		if pg, ok := conn.(*stdlib.Conn); ok {
			idle = pg.Conn().PgConn().TxStatus() == 'I'
		}
		return nil
	})
	if err == nil {
		probeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		err = c.session.PingContext(probeCtx)
		if probeCtx.Err() == context.DeadlineExceeded && ctx.Err() == nil {
			err = errors.Join(err, driver.ErrBadConn)
		}
		cancel()
	}
	if err == nil {
		return c, false, nil
	}
	if ctx.Err() != nil || !IsSQLSessionClosed(err) {
		return c, false, err
	}
	_ = c.Close()
	replacement, err := c.parent.NewInteractiveQuerySession(ctx)
	if err != nil {
		return nil, false, fmt.Errorf("reconnect query session: %w", err)
	}
	if !idle {
		return replacement, true, fmt.Errorf("connection re-established after the previous session closed; review any lost transaction or session state before running the statement again")
	}
	return replacement, true, nil
}

// IsSQLSessionClosed recognizes transport loss and server-side idle termination.
func IsSQLSessionClosed(err error) bool {
	if errors.Is(err, sql.ErrConnDone) || errors.Is(err, driver.ErrBadConn) ||
		errors.Is(err, mysql.ErrInvalidConn) || errors.Is(err, io.EOF) ||
		errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, net.ErrClosed) {
		return true
	}
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		switch pg.Code {
		case "08003", "08006", "25P03", "57P01", "57P02", "57P05":
			return true
		}
	}
	var transport *net.OpError
	if errors.As(err, &transport) {
		return true
	}
	var my *mysql.MySQLError
	return errors.As(err, &my) && (my.Number == 1927 || my.Number == 4031)
}

// NewInteractiveQuerySession applies query-tab presentation settings to its pinned connection.
func (c *Client) NewInteractiveQuerySession(ctx context.Context) (*Client, error) {
	session, err := c.NewQuerySession(ctx)
	if err != nil {
		return nil, err
	}
	if c.config.IsAdobeQueryService() && c.config.AdobeAutoJSON {
		if _, err = session.session.ExecContext(ctx, "SET auto_to_json = true"); err != nil {
			session.Close()
			return nil, fmt.Errorf("enable Adobe JSON results (see connection settings): %w", err)
		}
	}
	return session, nil
}

// NewQuerySession pins a physical SQL connection to a tab. Catalog operations
// retain a separate pool slot. BigQuery sessions share the client, not jobs.
func (c *Client) NewQuerySession(ctx context.Context) (*Client, error) {
	if c.parent != nil {
		return c.parent.NewQuerySession(ctx)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c.sessionsMu.Lock()
	if c.closing {
		c.sessionsMu.Unlock()
		return nil, fmt.Errorf("connection is closing")
	}
	if c.slots == nil {
		c.slots = make(chan struct{}, MaxQuerySessions)
	}
	slots := c.slots
	c.sessionsMu.Unlock()
	select {
	case slots <- struct{}{}:
	default:
		return nil, fmt.Errorf("connection has %d query sessions; close an unused query tab to open another", MaxQuerySessions)
	}
	child := &Client{parent: c, config: c.config, bq: c.bq, bqAPI: c.bqAPI, db: c.db}
	if c.bq == nil {
		conn, err := c.db.Conn(ctx)
		if err != nil {
			<-slots
			return nil, err
		}
		child.session = conn
	}
	c.sessionsMu.Lock()
	if c.closing {
		c.sessionsMu.Unlock()
		child.Close()
		return nil, fmt.Errorf("connection is closing")
	}
	if c.sessions == nil {
		c.sessions = map[*Client]struct{}{}
	}
	c.sessions[child] = struct{}{}
	c.sessionsMu.Unlock()
	return child, nil
}

func (c *Client) closeClient() error {
	_ = c.closePostgreSQLCursor()
	if c.parent != nil {
		var err error
		if c.session != nil {
			// Discard instead of pooling session-local SET/ATTACH/temp state or
			// unfinished transactions into another tab or catalog operation.
			err = c.session.Raw(func(any) error { return driver.ErrBadConn })
			if errors.Is(err, driver.ErrBadConn) || errors.Is(err, sql.ErrConnDone) {
				err = nil
			}
			c.session.Close()
		}
		c.parent.sessionsMu.Lock()
		delete(c.parent.sessions, c)
		c.parent.sessionsMu.Unlock()
		<-c.parent.slots
		return err
	}
	c.sessionsMu.Lock()
	c.closing = true
	children := make([]*Client, 0, len(c.sessions))
	for child := range c.sessions {
		children = append(children, child)
	}
	c.sessionsMu.Unlock()
	for _, child := range children {
		child.Close()
	}
	if c.bq != nil {
		return c.bq.Close()
	}
	if c.session != nil {
		c.session.Close()
	}
	if c.catalogDB != nil {
		return errors.Join(c.catalogDB.Close(), c.db.Close())
	}
	return c.db.Close()
}
