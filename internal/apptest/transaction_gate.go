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

// transactionGateConnections lets one transaction stay open at its held commit while another runs.
const transactionGateConnections = 2

// TransactionGate makes database transactions overlap by construction instead of by scheduling luck.
type TransactionGate struct {
	mu      sync.Mutex
	armed   bool
	holding bool
	held    chan struct{}
	release chan struct{}
}

// NewTransactionGate returns a gate for WithTransactionGate and RunOverlappingRequests.
func NewTransactionGate() *TransactionGate {
	return &TransactionGate{}
}

// WithTransactionGate runs the test app on a dedicated in-memory DuckDB whose transactions pass through gate.
func WithTransactionGate(gate *TransactionGate) Option {
	return func(opts *clientOptions) {
		opts.transactionGate = gate
	}
}

// RunOverlappingRequests sends held until its writing transaction is about to commit, then sends competing while that transaction stays uncommitted, and returns both results.
func RunOverlappingRequests[T any](t testing.TB, gate *TransactionGate, held, competing func(httpclient.RequestEditorFn) T) (T, T) {
	t.Helper()

	noBarrier := func(context.Context, *http.Request) error { return nil }
	heldSignal := gate.arm()
	heldResult := make(chan T, 1)
	go func() {
		heldResult <- held(noBarrier)
	}()
	AwaitSignal(t, heldSignal, "held request commit")
	competingResult := competing(noBarrier)
	return AwaitValue(t, heldResult, "held request result"), competingResult
}

func (g *TransactionGate) arm() <-chan struct{} {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.armed = true
	g.holding = false
	g.held = make(chan struct{})
	g.release = make(chan struct{})
	return g.held
}

func (g *TransactionGate) holdCommit() {
	g.mu.Lock()
	if !g.armed || g.holding {
		g.mu.Unlock()
		return
	}
	g.holding = true
	close(g.held)
	release := g.release
	g.mu.Unlock()
	<-release
}

func (g *TransactionGate) writingTransactionEnded() {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.armed && g.holding {
		g.disarmLocked()
	}
}

func (g *TransactionGate) disarm() {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.armed {
		g.disarmLocked()
	}
}

func (g *TransactionGate) disarmLocked() {
	g.armed = false
	close(g.release)
}

func openTransactionGateProcessDB(t *testing.T, gate *TransactionGate) (*ProcessDB, error) {
	t.Helper()
	connector, err := duckdb.NewConnector(":memory:", nil)
	if err != nil {
		return nil, fmt.Errorf("open gated in-memory duckdb connector: %w", err)
	}
	db := sql.OpenDB(gatedConnector{Connector: connector, gate: gate})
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
	gate *TransactionGate
}

func (c gatedConnector) Connect(ctx context.Context) (driver.Conn, error) {
	conn, err := c.Connector.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return &gatedConn{Conn: conn.(*duckdb.Conn), gate: c.gate}, nil
}

type gatedConn struct {
	*duckdb.Conn
	gate *TransactionGate
	tx   *gatedTx
}

func (c *gatedConn) Begin() (driver.Tx, error) {
	return c.BeginTx(context.Background(), driver.TxOptions{})
}

func (c *gatedConn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	tx, err := c.Conn.BeginTx(ctx, opts)
	if err != nil {
		return nil, err
	}
	c.tx = &gatedTx{Tx: tx, conn: c}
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

// noteStatement treats every statement other than a plain SELECT as a write, so read-only transactions are never held.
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
	conn  *gatedConn
	wrote bool
}

func (tx *gatedTx) Commit() error {
	tx.conn.tx = nil
	if !tx.wrote {
		return tx.Tx.Commit()
	}
	tx.conn.gate.holdCommit()
	err := tx.Tx.Commit()
	tx.conn.gate.writingTransactionEnded()
	return err
}

func (tx *gatedTx) Rollback() error {
	tx.conn.tx = nil
	err := tx.Tx.Rollback()
	if tx.wrote {
		tx.conn.gate.writingTransactionEnded()
	}
	return err
}
