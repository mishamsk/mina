package apptest

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/duckdb/duckdb-go/v2"

	"github.com/mishamsk/mina/internal/httpclient"
)

// transactionGateConnections lets the held transaction keep one connection while the competing request uses the other.
const transactionGateConnections = 2

// WithTransactionGate runs the test app on a dedicated in-memory DuckDB whose transactions RunOverlappingRequests can hold at commit.
func WithTransactionGate() Option {
	return func(opts *clientOptions) {
		opts.transactionGate = true
	}
}

// RunOverlappingRequests sends held until its writing transaction is about to commit, then sends competing while that transaction stays uncommitted, and returns both results.
// If held finishes without reaching such a commit, competing is not sent and its result is the zero value.
func RunOverlappingRequests[T any](t testing.TB, client *Client, held, competing func(httpclient.RequestEditorFn) T) (T, T) {
	t.Helper()
	if !client.transactionGate {
		t.Fatal("RunOverlappingRequests needs a client created WithTransactionGate")
	}

	hold := &heldCommit{reached: make(chan bool, 2), release: make(chan struct{})}
	t.Cleanup(hold.free)
	markHeld := func(_ context.Context, request *http.Request) error {
		*request = *request.WithContext(context.WithValue(request.Context(), heldCommitKey{}, hold))
		return nil
	}
	heldResult := make(chan T, 1)
	go func() {
		heldResult <- held(markHeld)
		hold.reached <- false
	}()
	var zero T
	if !AwaitValue(t, hold.reached, "held request commit") {
		return <-heldResult, zero
	}

	competingResult := make(chan T, 1)
	go func() {
		competingResult <- competing(func(context.Context, *http.Request) error { return nil })
	}()
	competed := AwaitValue(t, competingResult, "competing request result")
	hold.free()
	return AwaitValue(t, heldResult, "held request result"), competed
}

type heldCommitKey struct{}

// heldCommit belongs to one held request; only transactions begun with its context marker wait on it.
type heldCommit struct {
	reached     chan bool
	reachedOnce sync.Once
	release     chan struct{}
	releaseOnce sync.Once
}

func (h *heldCommit) wait() {
	h.reachedOnce.Do(func() { h.reached <- true })
	<-h.release
}

func (h *heldCommit) free() {
	h.releaseOnce.Do(func() { close(h.release) })
}

func openTransactionGateProcessDB(t *testing.T) (*ProcessDB, error) {
	t.Helper()
	connector, err := duckdb.NewConnector(":memory:", nil)
	if err != nil {
		return nil, fmt.Errorf("open gated in-memory duckdb connector: %w", err)
	}
	db := sql.OpenDB(gatedConnector{Connector: connector})
	db.SetMaxOpenConns(transactionGateConnections)
	if err := db.PingContext(context.Background()); err != nil {
		if closeErr := db.Close(); closeErr != nil {
			return nil, fmt.Errorf("ping gated in-memory duckdb database: %w; close database: %w", err, closeErr)
		}
		return nil, fmt.Errorf("ping gated in-memory duckdb database: %w", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close gated test DuckDB process: %v", err)
		}
	})

	return &ProcessDB{db: db}, nil
}

type gatedConnector struct {
	*duckdb.Connector
}

func (c gatedConnector) Connect(ctx context.Context) (driver.Conn, error) {
	conn, err := c.Connector.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return &gatedConn{Conn: conn.(*duckdb.Conn)}, nil
}

type gatedConn struct {
	*duckdb.Conn
	tx *gatedTx
}

func (c *gatedConn) Begin() (driver.Tx, error) {
	return c.BeginTx(context.Background(), driver.TxOptions{})
}

func (c *gatedConn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	tx, err := c.Conn.BeginTx(ctx, opts)
	if err != nil {
		return nil, err
	}
	hold, _ := ctx.Value(heldCommitKey{}).(*heldCommit)
	c.tx = &gatedTx{Tx: tx, hold: hold}
	return c.tx, nil
}

func (c *gatedConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	c.noteStatement(query)
	return c.Conn.ExecContext(ctx, query, args)
}

func (c *gatedConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	c.noteStatement(query)
	return c.Conn.QueryContext(ctx, query, args)
}

// noteStatement marks the last begun transaction as writing when a statement does not start with SELECT; only such transactions are held.
func (c *gatedConn) noteStatement(query string) {
	if c.tx == nil {
		return
	}
	statement := strings.TrimSpace(query)
	if len(statement) < len("SELECT") || !strings.EqualFold(statement[:len("SELECT")], "SELECT") {
		c.tx.wrote = true
	}
}

type gatedTx struct {
	driver.Tx
	hold  *heldCommit
	wrote bool
}

func (tx *gatedTx) Commit() error {
	if tx.hold != nil && tx.wrote {
		tx.hold.wait()
	}
	return tx.Tx.Commit()
}
