package db_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"testing"
	"time"

	dbpkg "github.com/AustinGallegos/Parimutuel/backend/db"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
)

type mockConnector struct {
	conn *mockConn
}

func (c *mockConnector) Connect(ctx context.Context) (driver.Conn, error) { return c.conn, nil }
func (c *mockConnector) Driver() driver.Driver                            { return mockDriver{} }

type mockDriver struct{}

func (mockDriver) Open(name string) (driver.Conn, error) { return nil, errors.New("not implemented") }

type mockConn struct {
	beginErr  error
	queryRows driver.Rows
	queryErr  error
}

func (c *mockConn) Prepare(query string) (driver.Stmt, error) {
	return nil, errors.New("not implemented")
}
func (c *mockConn) Close() error { return nil }
func (c *mockConn) begin() (driver.Tx, error) {
	if c.beginErr != nil {
		return nil, c.beginErr
	}
	return &mockTx{}, nil
}
func (c *mockConn) Begin() (driver.Tx, error) { return c.begin() }
func (c *mockConn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	return c.begin()
}
func (c *mockConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	return c.queryRows, c.queryErr
}
func (c *mockConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	return nil, errors.New("not implemented")
}

type mockTx struct{}

func (tx *mockTx) Commit() error   { return nil }
func (tx *mockTx) Rollback() error { return nil }

type mockRows struct {
	values   []driver.Value
	err      error
	returned bool
}

func (r *mockRows) Columns() []string {
	return make([]string, len(r.values))
}
func (r *mockRows) Close() error { return nil }
func (r *mockRows) Next(dest []driver.Value) error {
	if r.returned {
		return io.EOF
	}
	if r.err != nil {
		return r.err
	}
	copy(dest, r.values)
	r.returned = true
	return nil
}

func newMockStore(t *testing.T, conn *mockConn) *dbpkg.Store {
	t.Helper()
	db := sql.OpenDB(&mockConnector{conn: conn})
	t.Cleanup(func() { _ = db.Close() })
	return dbpkg.NewStore(db)
}

func TestBeginTx(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		store := newMockStore(t, &mockConn{})
		tx, err := store.BeginTx(ctx, nil)
		if err != nil {
			t.Fatalf("BeginTx: %v", err)
		}
		if tx == nil {
			t.Fatalf("expected tx")
		}
	})

	t.Run("error", func(t *testing.T) {
		store := newMockStore(t, &mockConn{beginErr: errors.New("fail")})
		tx, err := store.BeginTx(ctx, nil)
		if err == nil {
			t.Fatalf("expected error")
		}
		if tx != nil {
			t.Fatalf("expected nil tx")
		}
		var dbErr *dbpkg.DBError
		if !errors.As(err, &dbErr) {
			t.Fatalf("expected DBError got %v", err)
		}
		if dbErr.Op != "begin transaction" {
			t.Fatalf("expected op 'begin transaction' got %q", dbErr.Op)
		}
	})
}

func TestCreateBetTx(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	arg := sqlc.CreateBetParams{UserID: 1, EventID: 2, Side: "red", Amount: 10, OddsSnapshotID: sql.NullInt32{}}

	t.Run("success", func(t *testing.T) {
		rows := &mockRows{values: []driver.Value{int32(1), int32(arg.UserID), int32(arg.EventID), arg.Side, arg.Amount, time.Now(), nil}}
		store := newMockStore(t, &mockConn{queryRows: rows})
		tx, err := store.BeginTx(ctx, nil)
		if err != nil {
			t.Fatalf("BeginTx: %v", err)
		}
		bet, err := store.CreateBetTx(ctx, tx, arg)
		if err != nil {
			t.Fatalf("CreateBetTx: %v", err)
		}
		if bet.UserID != arg.UserID || bet.EventID != arg.EventID || bet.Side != arg.Side || bet.Amount != arg.Amount {
			t.Errorf("returned bet mismatch: got %+v want %+v", bet, arg)
		}
		if err := tx.Commit(); err != nil {
			t.Fatalf("commit: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		store := newMockStore(t, &mockConn{queryErr: errors.New("fail")})
		tx, err := store.BeginTx(ctx, nil)
		if err != nil {
			t.Fatalf("BeginTx: %v", err)
		}
		bet, err := store.CreateBetTx(ctx, tx, arg)
		if err == nil {
			t.Fatalf("expected error")
		}
		if (bet != sqlc.Bet{}) {
			t.Fatalf("expected zero bet")
		}
		var dbErr *dbpkg.DBError
		if !errors.As(err, &dbErr) {
			t.Fatalf("expected DBError got %v", err)
		}
		if dbErr.Op != "create bet" {
			t.Fatalf("expected op 'create bet' got %q", dbErr.Op)
		}
		if err := tx.Rollback(); err != nil {
			t.Fatalf("rollback: %v", err)
		}
	})
}

func TestCreateEventTx(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	start := time.Now()
	end := start.Add(time.Hour)
	arg := sqlc.CreateEventParams{
		Name:        "match",
		Description: sql.NullString{String: "desc", Valid: true},
		StartTime:   start,
		EndTime:     end,
		Winner:      sql.NullString{},
		Sport:       "nfl",
		SideA:       "A",
		SideB:       "B",
		Market:      "parimutuel",
	}

	t.Run("success", func(t *testing.T) {
		const (
			defaultSideAColor = "#ef4444"
			defaultSideBColor = "#3b82f6"
		)
		rows := &mockRows{values: []driver.Value{int32(1), arg.Name, arg.Description.String, arg.StartTime, arg.EndTime, nil, arg.Sport, arg.SideA, arg.SideB, defaultSideAColor, defaultSideBColor, arg.Market, nil, nil}}
		store := newMockStore(t, &mockConn{queryRows: rows})
		tx, err := store.BeginTx(ctx, nil)
		if err != nil {
			t.Fatalf("BeginTx: %v", err)
		}
		event, err := store.CreateEventTx(ctx, tx, arg)
		if err != nil {
			t.Fatalf("CreateEventTx: %v", err)
		}
		if event.Name != arg.Name || event.Description != arg.Description || !event.StartTime.Equal(arg.StartTime) || !event.EndTime.Equal(arg.EndTime) || event.Winner.Valid || event.Sport != arg.Sport || event.SideA != arg.SideA || event.SideB != arg.SideB || event.SideAColor != defaultSideAColor || event.SideBColor != defaultSideBColor || event.Market != arg.Market || event.SideAOdds.Valid || event.SideBOdds.Valid {
			t.Errorf("returned event mismatch: got %+v want %+v", event, arg)
		}
		if err := tx.Commit(); err != nil {
			t.Fatalf("commit: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		store := newMockStore(t, &mockConn{queryErr: errors.New("fail")})
		tx, err := store.BeginTx(ctx, nil)
		if err != nil {
			t.Fatalf("BeginTx: %v", err)
		}
		event, err := store.CreateEventTx(ctx, tx, arg)
		if err == nil {
			t.Fatalf("expected error")
		}
		if (event != sqlc.Event{}) {
			t.Fatalf("expected zero event")
		}
		var dbErr *dbpkg.DBError
		if !errors.As(err, &dbErr) {
			t.Fatalf("expected DBError got %v", err)
		}
		if dbErr.Op != "create event" {
			t.Fatalf("expected op 'create event' got %q", dbErr.Op)
		}
		if err := tx.Rollback(); err != nil {
			t.Fatalf("rollback: %v", err)
		}
	})
}

func TestAddActiveEventPoolTx(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	arg := sqlc.AddActiveEventPoolParams{EventID: 1, Side: "red", Bucket: 2, Amount: 100}

	t.Run("success", func(t *testing.T) {
		rows := &mockRows{values: []driver.Value{int32(arg.EventID), arg.Side, int32(arg.Bucket), arg.Amount}}
		store := newMockStore(t, &mockConn{queryRows: rows})
		tx, err := store.BeginTx(ctx, nil)
		if err != nil {
			t.Fatalf("BeginTx: %v", err)
		}
		pool, err := store.AddActiveEventPoolTx(ctx, tx, arg)
		if err != nil {
			t.Fatalf("AddActiveEventPoolTx: %v", err)
		}
		if pool.EventID != arg.EventID || pool.Side != arg.Side || pool.Bucket != arg.Bucket || pool.Amount != arg.Amount {
			t.Errorf("returned pool mismatch: got %+v want %+v", pool, arg)
		}
		if err := tx.Commit(); err != nil {
			t.Fatalf("commit: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		store := newMockStore(t, &mockConn{queryErr: errors.New("fail")})
		tx, err := store.BeginTx(ctx, nil)
		if err != nil {
			t.Fatalf("BeginTx: %v", err)
		}
		pool, err := store.AddActiveEventPoolTx(ctx, tx, arg)
		if err == nil {
			t.Fatalf("expected error")
		}
		if (pool != sqlc.ActiveEventPool{}) {
			t.Fatalf("expected zero pool")
		}
		var dbErr *dbpkg.DBError
		if !errors.As(err, &dbErr) {
			t.Fatalf("expected DBError got %v", err)
		}
		if dbErr.Op != "add active event pool" {
			t.Fatalf("expected op 'add active event pool' got %q", dbErr.Op)
		}
		if err := tx.Rollback(); err != nil {
			t.Fatalf("rollback: %v", err)
		}
	})
}

func TestCreateActiveEventPoolTx(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	arg := sqlc.CreateActiveEventPoolParams{EventID: 1, Side: "red", Bucket: 2, Amount: 100}

	t.Run("success", func(t *testing.T) {
		rows := &mockRows{values: []driver.Value{int32(arg.EventID), arg.Side, int32(arg.Bucket), arg.Amount}}
		store := newMockStore(t, &mockConn{queryRows: rows})
		tx, err := store.BeginTx(ctx, nil)
		if err != nil {
			t.Fatalf("BeginTx: %v", err)
		}
		pool, err := store.CreateActiveEventPoolTx(ctx, tx, arg)
		if err != nil {
			t.Fatalf("CreateActiveEventPoolTx: %v", err)
		}
		if pool.EventID != arg.EventID || pool.Side != arg.Side || pool.Bucket != arg.Bucket || pool.Amount != arg.Amount {
			t.Errorf("returned pool mismatch: got %+v want %+v", pool, arg)
		}
		if err := tx.Commit(); err != nil {
			t.Fatalf("commit: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		store := newMockStore(t, &mockConn{queryErr: errors.New("fail")})
		tx, err := store.BeginTx(ctx, nil)
		if err != nil {
			t.Fatalf("BeginTx: %v", err)
		}
		pool, err := store.CreateActiveEventPoolTx(ctx, tx, arg)
		if err == nil {
			t.Fatalf("expected error")
		}
		if (pool != sqlc.ActiveEventPool{}) {
			t.Fatalf("expected zero pool")
		}
		var dbErr *dbpkg.DBError
		if !errors.As(err, &dbErr) {
			t.Fatalf("expected DBError got %v", err)
		}
		if dbErr.Op != "create active event pool" {
			t.Fatalf("expected op 'create active event pool' got %q", dbErr.Op)
		}
		if err := tx.Rollback(); err != nil {
			t.Fatalf("rollback: %v", err)
		}
	})
}

func TestCreditUserBalanceTx(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	arg := sqlc.CreditUserBalanceParams{ID: 1, Balance: 50}

	t.Run("success", func(t *testing.T) {
		expectedBalance := int64(150)
		rows := &mockRows{values: []driver.Value{int32(arg.ID), "alice", "alice@example.com", "pw", false, true, expectedBalance}}
		store := newMockStore(t, &mockConn{queryRows: rows})
		tx, err := store.BeginTx(ctx, nil)
		if err != nil {
			t.Fatalf("BeginTx: %v", err)
		}
		user, err := store.CreditUserBalanceTx(ctx, tx, arg)
		if err != nil {
			t.Fatalf("CreditUserBalanceTx: %v", err)
		}
		if user.ID != arg.ID || user.Balance != expectedBalance {
			t.Errorf("returned user mismatch: got %+v want ID %d balance %d", user, arg.ID, expectedBalance)
		}
		if err := tx.Commit(); err != nil {
			t.Fatalf("commit: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		store := newMockStore(t, &mockConn{queryErr: errors.New("fail")})
		tx, err := store.BeginTx(ctx, nil)
		if err != nil {
			t.Fatalf("BeginTx: %v", err)
		}
		user, err := store.CreditUserBalanceTx(ctx, tx, arg)
		if err == nil {
			t.Fatalf("expected error")
		}
		if (user != sqlc.User{}) {
			t.Fatalf("expected zero user")
		}
		var dbErr *dbpkg.DBError
		if !errors.As(err, &dbErr) {
			t.Fatalf("expected DBError got %v", err)
		}
		if dbErr.Op != "credit user balance" {
			t.Fatalf("expected op 'credit user balance' got %q", dbErr.Op)
		}
		if err := tx.Rollback(); err != nil {
			t.Fatalf("rollback: %v", err)
		}
	})
}

func TestDebitUserBalanceIfSufficientTx(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	arg := sqlc.DebitUserBalanceIfSufficientParams{ID: 1, Balance: 50}

	t.Run("success", func(t *testing.T) {
		expectedBalance := int64(50)
		rows := &mockRows{values: []driver.Value{int32(arg.ID), "alice", "alice@example.com", "pw", false, true, expectedBalance}}
		store := newMockStore(t, &mockConn{queryRows: rows})
		tx, err := store.BeginTx(ctx, nil)
		if err != nil {
			t.Fatalf("BeginTx: %v", err)
		}
		user, err := store.DebitUserBalanceIfSufficientTx(ctx, tx, arg)
		if err != nil {
			t.Fatalf("DebitUserBalanceIfSufficientTx: %v", err)
		}
		if user.ID != arg.ID || user.Balance != expectedBalance {
			t.Errorf("returned user mismatch: got %+v want ID %d balance %d", user, arg.ID, expectedBalance)
		}
		if err := tx.Commit(); err != nil {
			t.Fatalf("commit: %v", err)
		}
	})

	t.Run("insufficient funds", func(t *testing.T) {
		store := newMockStore(t, &mockConn{queryRows: &mockRows{returned: true}})
		tx, err := store.BeginTx(ctx, nil)
		if err != nil {
			t.Fatalf("BeginTx: %v", err)
		}
		user, err := store.DebitUserBalanceIfSufficientTx(ctx, tx, arg)
		if !errors.Is(err, dbpkg.ErrInsufficientBalance) {
			t.Fatalf("expected ErrInsufficientBalance got %v", err)
		}
		if (user != sqlc.User{}) {
			t.Fatalf("expected zero user")
		}
		if err := tx.Rollback(); err != nil {
			t.Fatalf("rollback: %v", err)
		}
	})

	t.Run("db error", func(t *testing.T) {
		store := newMockStore(t, &mockConn{queryErr: errors.New("fail")})
		tx, err := store.BeginTx(ctx, nil)
		if err != nil {
			t.Fatalf("BeginTx: %v", err)
		}
		user, err := store.DebitUserBalanceIfSufficientTx(ctx, tx, arg)
		if err == nil {
			t.Fatalf("expected error")
		}
		if (user != sqlc.User{}) {
			t.Fatalf("expected zero user")
		}
		var dbErr *dbpkg.DBError
		if !errors.As(err, &dbErr) {
			t.Fatalf("expected DBError got %v", err)
		}
		if dbErr.Op != "debit user balance if sufficient" {
			t.Fatalf("expected op 'debit user balance if sufficient' got %q", dbErr.Op)
		}
		if err := tx.Rollback(); err != nil {
			t.Fatalf("rollback: %v", err)
		}
	})
}

func TestAddUserSportEarningsTx(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	arg := sqlc.AddUserSportEarningsParams{UserID: 1, Sport: "nfl", Earnings: 50}

	t.Run("success", func(t *testing.T) {
		rows := &mockRows{values: []driver.Value{int32(arg.UserID), arg.Sport, arg.Earnings}}
		store := newMockStore(t, &mockConn{queryRows: rows})
		tx, err := store.BeginTx(ctx, nil)
		if err != nil {
			t.Fatalf("BeginTx: %v", err)
		}
		earning, err := store.AddUserSportEarningsTx(ctx, tx, arg)
		if err != nil {
			t.Fatalf("AddUserSportEarningsTx: %v", err)
		}
		if earning.UserID != arg.UserID || earning.Sport != arg.Sport || earning.Earnings != arg.Earnings {
			t.Errorf("returned earning mismatch: got %+v want %+v", earning, arg)
		}
		if err := tx.Commit(); err != nil {
			t.Fatalf("commit: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		store := newMockStore(t, &mockConn{queryErr: errors.New("fail")})
		tx, err := store.BeginTx(ctx, nil)
		if err != nil {
			t.Fatalf("BeginTx: %v", err)
		}
		earning, err := store.AddUserSportEarningsTx(ctx, tx, arg)
		if err == nil {
			t.Fatalf("expected error")
		}
		if (earning != sqlc.UserSportEarning{}) {
			t.Fatalf("expected zero earning")
		}
		var dbErr *dbpkg.DBError
		if !errors.As(err, &dbErr) {
			t.Fatalf("expected DBError got %v", err)
		}
		if dbErr.Op != "add user sport earnings" {
			t.Fatalf("expected op 'add user sport earnings' got %q", dbErr.Op)
		}
		if err := tx.Rollback(); err != nil {
			t.Fatalf("rollback: %v", err)
		}
	})
}

func TestCreateTransactionTx(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	now := time.Now()
	arg := sqlc.CreateTransactionParams{
		UserID: 1,
		Amount: 250,
		Type:   "Purchase",
	}

	t.Run("success", func(t *testing.T) {
		rows := &mockRows{values: []driver.Value{int32(1), int32(arg.UserID), arg.Amount, arg.Type, nil, nil, now}}
		store := newMockStore(t, &mockConn{queryRows: rows})
		tx, err := store.BeginTx(ctx, nil)
		if err != nil {
			t.Fatalf("BeginTx: %v", err)
		}
		txn, err := store.CreateTransactionTx(ctx, tx, arg)
		if err != nil {
			t.Fatalf("CreateTransactionTx: %v", err)
		}
		if txn.UserID != arg.UserID || txn.Amount != arg.Amount || txn.Type != arg.Type {
			t.Errorf("returned transaction mismatch: got %+v want user %d amount %d type %s", txn, arg.UserID, arg.Amount, arg.Type)
		}
		if txn.EventID.Valid || txn.BetID.Valid {
			t.Errorf("expected null event and bet IDs got %+v", txn)
		}
		if err := tx.Commit(); err != nil {
			t.Fatalf("commit: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		store := newMockStore(t, &mockConn{queryErr: errors.New("fail")})
		tx, err := store.BeginTx(ctx, nil)
		if err != nil {
			t.Fatalf("BeginTx: %v", err)
		}
		txn, err := store.CreateTransactionTx(ctx, tx, arg)
		if err == nil {
			t.Fatalf("expected error")
		}
		if (txn != sqlc.Transaction{}) {
			t.Fatalf("expected zero transaction")
		}
		var dbErr *dbpkg.DBError
		if !errors.As(err, &dbErr) {
			t.Fatalf("expected DBError got %v", err)
		}
		if dbErr.Op != "create transaction" {
			t.Fatalf("expected op 'create transaction' got %q", dbErr.Op)
		}
		if err := tx.Rollback(); err != nil {
			t.Fatalf("rollback: %v", err)
		}
	})
}
