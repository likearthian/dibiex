package database

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/stdlib"
)

func TestClosedQueryAndCatalogConnectionsRecoverIndependently(t *testing.T) {
	ctx := context.Background()
	editors, catalog := &reconnectConnector{}, &reconnectConnector{}
	client, err := connectSQLPools(ctx, Config{Engine: MySQL}, sql.OpenDB(editors), sql.OpenDB(catalog))
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	first, err := client.NewInteractiveQuerySession(ctx)
	if err != nil {
		t.Fatal(err)
	}
	second, err := client.NewInteractiveQuerySession(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got, renewed, err := first.CheckInteractiveSession(ctx); got != first || renewed || err != nil {
		t.Fatalf("healthy session changed: %v", err)
	}
	editors.connections[0].closed = true
	replacement, renewed, err := first.CheckInteractiveSession(ctx)
	if replacement == nil || replacement == first || !renewed || err == nil || !strings.Contains(err.Error(), "review any lost transaction") {
		t.Fatalf("closed session was not replaced with an explicit state-loss message: %v", err)
	}
	if _, err := replacement.Query(ctx, "SELECT 1"); err != nil || len(editors.connections) != 3 || editors.connections[2].queries != 1 {
		t.Fatalf("replacement did not run the explicitly submitted query: %v", err)
	}
	if _, err := second.Query(ctx, "SELECT 1"); err != nil || editors.connections[1].queries != 1 {
		t.Fatalf("reconnecting one tab interrupted the other: %v", err)
	}
	catalog.connections[0].closed = true
	if _, err := client.catalogQuery(ctx, "SELECT 1"); err != nil || len(catalog.connections) != 2 || len(editors.connections) != 3 {
		t.Fatalf("catalog connection did not recover separately: %v", err)
	}
}

func TestSQLSessionClosedDistinguishesAdobeSQLFailures(t *testing.T) {
	if !IsSQLSessionClosed(&pgconn.PgError{Code: "57P05"}) {
		t.Fatal("PostgreSQL idle-session termination was not recognized")
	}
	if IsSQLSessionClosed(&pgconn.PgError{Code: "42601", Message: "ErrorCode: 08P01 [UNRESOLVED_ROUTINE]"}) {
		t.Fatal("Adobe SQL errors must not reset an editor session")
	}
}

func TestPostgreSQLReconnectsAfterIdleTermination(t *testing.T) {
	dsn := os.Getenv("DBCRAFT_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("set DBCRAFT_TEST_POSTGRES_DSN to test PostgreSQL idle reconnect")
	}
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		t.Fatal("invalid PostgreSQL test connection")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	client, err := connectSQLPools(ctx, Config{Engine: PostgreSQL}, stdlib.OpenDB(*cfg), stdlib.OpenDB(*cfg))
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	session, err := client.NewInteractiveQuerySession(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := session.ExecuteResult(ctx, "SET idle_session_timeout = '100ms'"); err != nil {
		t.Fatal(err)
	}
	time.Sleep(400 * time.Millisecond)
	replacement, renewed, err := session.CheckInteractiveSession(ctx)
	if err != nil || !renewed || replacement == nil || replacement == session {
		t.Fatalf("idle session did not reconnect before execution: %v", err)
	}
	if result, err := replacement.Query(ctx, "SELECT 1"); err != nil || len(result.Rows) != 1 || result.Rows[0][0] != "1" {
		t.Fatalf("query did not succeed on the replacement session: %v", err)
	}
	for _, sql := range []string{"SET idle_in_transaction_session_timeout = '100ms'", "BEGIN"} {
		if _, err := replacement.ExecuteResult(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	time.Sleep(400 * time.Millisecond)
	replacement, renewed, err = replacement.CheckInteractiveSession(ctx)
	if !renewed || replacement == nil || err == nil || !strings.Contains(err.Error(), "review any lost transaction") {
		t.Fatalf("expired transaction was not reported before execution: %v", err)
	}
}

type reconnectConnector struct{ connections []*reconnectConn }

func (c *reconnectConnector) Connect(context.Context) (driver.Conn, error) {
	conn := &reconnectConn{}
	c.connections = append(c.connections, conn)
	return conn, nil
}

func (c *reconnectConnector) Driver() driver.Driver { return c }
func (c *reconnectConnector) Open(string) (driver.Conn, error) {
	return c.Connect(context.Background())
}

type reconnectConn struct {
	closed  bool
	queries int
}

func (c *reconnectConn) Ping(context.Context) error {
	if c.closed {
		return driver.ErrBadConn
	}
	return nil
}

func (c *reconnectConn) QueryContext(ctx context.Context, _ string, _ []driver.NamedValue) (driver.Rows, error) {
	if err := c.Ping(ctx); err != nil {
		return nil, err
	}
	c.queries++
	return &reconnectRows{}, nil
}

func (c *reconnectConn) Close() error                      { c.closed = true; return nil }
func (*reconnectConn) Prepare(string) (driver.Stmt, error) { return nil, driver.ErrSkip }
func (*reconnectConn) Begin() (driver.Tx, error)           { return nil, driver.ErrSkip }

type reconnectRows struct{ delivered bool }

func (*reconnectRows) Columns() []string { return []string{"value"} }
func (*reconnectRows) Close() error      { return nil }
func (r *reconnectRows) Next(values []driver.Value) error {
	if r.delivered {
		return io.EOF
	}
	values[0], r.delivered = int64(1), true
	return nil
}
