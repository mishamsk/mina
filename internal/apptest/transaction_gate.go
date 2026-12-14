package apptest

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"sync"
	"testing"

	"github.com/duckdb/duckdb-go/v2"
)

// transactionGateConnections lets one transaction stay open at its held commit while another runs.
const transactionGateConnections = 2

// TransactionGate makes database transactions overlap by construction instead of by scheduling luck.
type TransactionGate struct {
	mu      sync.Mutex
	armed   bool
	holder  *gatedTx
	held    chan struct{}
	release chan struct{}
}

// NewTransactionGate returns a gate that holds no commit until HoldNextCommit arms it.
func NewTransactionGate() *TransactionGate {
	return &TransactionGate{}
}

// WithTransactionGate runs the test app on a dedicated in-memory DuckDB whose transactions pass through gate.
func WithTransactionGate(gate *TransactionGate) Option {
	return func(opts *clientOptions) {
		opts.transactionGate = gate
	}
}

// HoldNextCommit holds the next transaction commit, uncommitted, until another transaction commits or rolls back.
func (g *TransactionGate) HoldNextCommit() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.armed = true
	g.holder = nil
	g.held = make(chan struct{})
	g.release = make(chan struct{})
}

// AwaitHeldCommit waits until the armed gate holds a transaction at its commit.
func (g *TransactionGate) AwaitHeldCommit(t testing.TB) {
	t.Helper()
	g.mu.Lock()
	held := g.held
	g.mu.Unlock()
	if held == nil {
		t.Fatal("await held commit before HoldNextCommit")
	}
	AwaitSignal(t, held, "held transaction commit")
}

func (g *TransactionGate) holdCommit(tx *gatedTx) {
	g.mu.Lock()
	if !g.armed || g.holder != nil {
		g.mu.Unlock()
		return
	}
	g.holder = tx
	close(g.held)
	release := g.release
	g.mu.Unlock()
	<-release
}

func (g *TransactionGate) transactionEnded(tx *gatedTx) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.armed && g.holder != nil && g.holder != tx {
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
}

func (c *gatedConn) Begin() (driver.Tx, error) {
	return c.BeginTx(context.Background(), driver.TxOptions{})
}

func (c *gatedConn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	tx, err := c.Conn.BeginTx(ctx, opts)
	if err != nil {
		return nil, err
	}
	return &gatedTx{Tx: tx, gate: c.gate}, nil
}

type gatedTx struct {
	driver.Tx
	gate *TransactionGate
}

func (tx *gatedTx) Commit() error {
	tx.gate.holdCommit(tx)
	err := tx.Tx.Commit()
	tx.gate.transactionEnded(tx)
	return err
}

func (tx *gatedTx) Rollback() error {
	err := tx.Tx.Rollback()
	tx.gate.transactionEnded(tx)
	return err
}
