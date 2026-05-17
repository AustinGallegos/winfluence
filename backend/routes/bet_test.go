package routes_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	dbpkg "github.com/AustinGallegos/Parimutuel/backend/db"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
	"github.com/AustinGallegos/Parimutuel/backend/routes"
)

type stubDriver struct{ commitErr error }

func (d stubDriver) Open(name string) (driver.Conn, error) {
	return &stubConn{commitErr: d.commitErr}, nil
}

type stubConn struct{ commitErr error }

func (c *stubConn) Begin() (driver.Tx, error)           { return &stubTx{commitErr: c.commitErr}, nil }
func (c *stubConn) Close() error                        { return nil }
func (c *stubConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("not implemented") }

type stubTx struct{ commitErr error }

func (tx *stubTx) Commit() error   { return tx.commitErr }
func (tx *stubTx) Rollback() error { return nil }

var fakeTxDriverCounter int64

func newFakeTx(commitErr error) *sql.Tx {
	id := atomic.AddInt64(&fakeTxDriverCounter, 1)
	name := fmt.Sprintf("stub-%d", id)
	sql.Register(name, stubDriver{commitErr: commitErr})
	db, _ := sql.Open(name, "")
	tx, _ := db.Begin()
	return tx
}

type betFakeStore struct {
	session      sqlc.Session
	sessionErr   error
	sessionToken string

	event    sqlc.Event
	eventErr error

	eventByID    sqlc.Event
	eventByIDErr error
	eventIDParam int32

	tx       *sql.Tx
	beginErr error

	createBetErr error
	addErr       error

	latestSnapshot    sqlc.EventOddsSnapshot
	latestSnapshotErr error
	createSnapshotArg sqlc.CreateEventOddsSnapshotParams
	createSnapshotErr error

	addBalanceArg       sqlc.DebitUserBalanceIfSufficientParams
	addBalanceErr       error
	addSportEarningsArg sqlc.AddUserSportEarningsParams
	addSportEarningsErr error

	createTxnArg sqlc.CreateTransactionParams
	createTxnErr error

	totals    []sqlc.ListActiveEventPoolTotalsRow
	totalsErr error
}

func activeMockEvent(id int32) sqlc.Event {
	return sqlc.Event{
		ID:        id,
		StartTime: time.Now().Add(-time.Hour),
		EndTime:   time.Now().Add(time.Hour),
	}
}

func (f *betFakeStore) BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error) {
	return f.tx, f.beginErr
}

func (f *betFakeStore) CreateBetTx(ctx context.Context, tx *sql.Tx, arg sqlc.CreateBetParams) (sqlc.Bet, error) {
	return sqlc.Bet{}, f.createBetErr
}

func (f *betFakeStore) CreateEventOddsSnapshotTx(ctx context.Context, tx *sql.Tx, arg sqlc.CreateEventOddsSnapshotParams) (sqlc.EventOddsSnapshot, error) {
	f.createSnapshotArg = arg
	return sqlc.EventOddsSnapshot{}, f.createSnapshotErr
}

func (f *betFakeStore) AddActiveEventPoolTx(ctx context.Context, tx *sql.Tx, arg sqlc.AddActiveEventPoolParams) (sqlc.ActiveEventPool, error) {
	return sqlc.ActiveEventPool{}, f.addErr
}

func (f *betFakeStore) DebitUserBalanceIfSufficientTx(ctx context.Context, tx *sql.Tx, arg sqlc.DebitUserBalanceIfSufficientParams) (sqlc.User, error) {
	f.addBalanceArg = arg
	return sqlc.User{}, f.addBalanceErr
}

func (f *betFakeStore) AddUserSportEarningsTx(ctx context.Context, tx *sql.Tx, arg sqlc.AddUserSportEarningsParams) (sqlc.UserSportEarning, error) {
	f.addSportEarningsArg = arg
	return sqlc.UserSportEarning{}, f.addSportEarningsErr
}

func (f *betFakeStore) CreateTransactionTx(ctx context.Context, tx *sql.Tx, arg sqlc.CreateTransactionParams) (sqlc.Transaction, error) {
	f.createTxnArg = arg
	return sqlc.Transaction{}, f.createTxnErr
}

func (f *betFakeStore) GetLatestEventOddsSnapshotTx(ctx context.Context, tx *sql.Tx, eventID int32) (sqlc.EventOddsSnapshot, error) {
	return f.latestSnapshot, f.latestSnapshotErr
}

func (f *betFakeStore) GetSession(ctx context.Context, token string) (sqlc.Session, error) {
	f.sessionToken = token
	return f.session, f.sessionErr
}

func (f *betFakeStore) GetEvent(ctx context.Context, id int32) (sqlc.Event, error) {
	f.eventIDParam = id
	return f.eventByID, f.eventByIDErr
}

func (f *betFakeStore) ListActiveEventPoolTotals(ctx context.Context, eventID int32) ([]sqlc.ListActiveEventPoolTotalsRow, error) {
	return f.totals, f.totalsErr
}

func TestPlaceBet(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		body     string
		cookies  []*http.Cookie
		store    *betFakeStore
		wantCode int
		check    func(t *testing.T, w *httptest.ResponseRecorder, q *betFakeStore)
	}{
		{
			name:     "invalid format",
			body:     `{`,
			wantCode: http.StatusBadRequest,
			check: func(t *testing.T, w *httptest.ResponseRecorder, _ *betFakeStore) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Invalid bet format" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
			},
		},
		{
			name:     "negative amount",
			body:     `{"side":"A","amount":0}`,
			wantCode: http.StatusBadRequest,
			check: func(t *testing.T, w *httptest.ResponseRecorder, _ *betFakeStore) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Amount must be positive" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
			},
		},
		{
			name:     "fractional amount",
			body:     `{"side":"A","amount":10.5}`,
			wantCode: http.StatusBadRequest,
			check: func(t *testing.T, w *httptest.ResponseRecorder, _ *betFakeStore) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Invalid bet format" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
			},
		},
		{
			name:     "no session",
			body:     `{"side":"A","amount":10}`,
			wantCode: http.StatusUnauthorized,
			check: func(t *testing.T, w *httptest.ResponseRecorder, _ *betFakeStore) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Invalid session" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
			},
		},
		{
			name:     "invalid session",
			body:     `{"side":"A","amount":10}`,
			cookies:  []*http.Cookie{{Name: "session_token", Value: "token"}},
			store:    &betFakeStore{sessionErr: sql.ErrNoRows},
			wantCode: http.StatusUnauthorized,
			check: func(t *testing.T, w *httptest.ResponseRecorder, q *betFakeStore) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Invalid session" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
				if q.sessionToken != auth.HashToken("token") {
					t.Fatalf("expected hashed token passed to GetSession")
				}
			},
		},
		{
			name:     "session fetch error",
			body:     `{"side":"A","amount":10}`,
			cookies:  []*http.Cookie{{Name: "session_token", Value: "token"}},
			store:    &betFakeStore{sessionErr: errors.New("db down")},
			wantCode: http.StatusInternalServerError,
			check: func(t *testing.T, w *httptest.ResponseRecorder, _ *betFakeStore) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Failed to fetch session" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
			},
		},
		{
			name:     "missing eventId",
			body:     `{"side":"A","amount":10}`,
			cookies:  []*http.Cookie{{Name: "session_token", Value: "token"}},
			store:    &betFakeStore{session: sqlc.Session{UserID: 1}},
			wantCode: http.StatusBadRequest,
			check: func(t *testing.T, w *httptest.ResponseRecorder, _ *betFakeStore) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Missing eventId" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
			},
		},
		{
			name:     "invalid eventId",
			body:     `{"side":"A","amount":10}`,
			cookies:  []*http.Cookie{{Name: "session_token", Value: "token"}},
			store:    &betFakeStore{session: sqlc.Session{UserID: 1}},
			wantCode: http.StatusBadRequest,
			check: func(t *testing.T, w *httptest.ResponseRecorder, _ *betFakeStore) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Invalid event ID" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
			},
		},
		{
			name:     "no active event",
			body:     `{"side":"A","amount":10}`,
			cookies:  []*http.Cookie{{Name: "session_token", Value: "token"}},
			store:    &betFakeStore{session: sqlc.Session{UserID: 1}, eventByIDErr: sql.ErrNoRows},
			wantCode: http.StatusBadRequest,
			check: func(t *testing.T, w *httptest.ResponseRecorder, _ *betFakeStore) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Event not found" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
			},
		},
		{
			name:     "active event fetch error",
			body:     `{"side":"A","amount":10}`,
			cookies:  []*http.Cookie{{Name: "session_token", Value: "token"}},
			store:    &betFakeStore{session: sqlc.Session{UserID: 1}, eventByIDErr: errors.New("db")},
			wantCode: http.StatusInternalServerError,
			check: func(t *testing.T, w *httptest.ResponseRecorder, _ *betFakeStore) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Failed to fetch event" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
			},
		},
		{
			name:     "insufficient balance",
			body:     `{"side":"A","amount":10}`,
			cookies:  []*http.Cookie{{Name: "session_token", Value: "token"}},
			store:    &betFakeStore{session: sqlc.Session{UserID: 1}, eventByID: activeMockEvent(1), tx: newFakeTx(nil), addBalanceErr: dbpkg.ErrInsufficientBalance},
			wantCode: http.StatusBadRequest,
			check: func(t *testing.T, w *httptest.ResponseRecorder, _ *betFakeStore) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Insufficient balance" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
			},
		},
		{
			name:    "future event",
			body:    `{"side":"A","amount":10}`,
			cookies: []*http.Cookie{{Name: "session_token", Value: "token"}},
			store: &betFakeStore{
				session:   sqlc.Session{UserID: 1},
				eventByID: sqlc.Event{ID: 1, StartTime: time.Now().Add(time.Hour), EndTime: time.Now().Add(2 * time.Hour)},
			},
			wantCode: http.StatusBadRequest,
			check: func(t *testing.T, w *httptest.ResponseRecorder, _ *betFakeStore) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Event is not active for betting" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
			},
		},
		{
			name:    "ended event",
			body:    `{"side":"A","amount":10}`,
			cookies: []*http.Cookie{{Name: "session_token", Value: "token"}},
			store: &betFakeStore{
				session:   sqlc.Session{UserID: 1},
				eventByID: sqlc.Event{ID: 1, StartTime: time.Now().Add(-2 * time.Hour), EndTime: time.Now().Add(-time.Minute)},
			},
			wantCode: http.StatusBadRequest,
			check: func(t *testing.T, w *httptest.ResponseRecorder, _ *betFakeStore) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Event is not active for betting" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			path := "/bet?eventId=1"
			if tt.name == "missing eventId" {
				path = "/bet"
			} else if tt.name == "invalid eventId" {
				path = "/bet?eventId=bad"
			}
			c, w := makeRequest(http.MethodPost, path, tt.body, tt.cookies...)
			routes.PlaceBet(c, tt.store)
			if w.Code != tt.wantCode {
				t.Fatalf("expected status %d, got %d", tt.wantCode, w.Code)
			}
			tt.check(t, w, tt.store)
		})
	}

	t.Run("BeginTx error", func(t *testing.T) {
		t.Parallel()
		store := &betFakeStore{
			session:   sqlc.Session{UserID: 1},
			eventByID: activeMockEvent(1),
			beginErr:  errors.New("boom"),
		}
		c, w := makeRequest(http.MethodPost, "/bet?eventId=1", `{"side":"A","amount":10}`, &http.Cookie{Name: "session_token", Value: "tok"})
		routes.PlaceBet(c, store)
		if w.Code != http.StatusInternalServerError {
			t.Fatalf("expected status 500, got %d", w.Code)
		}
		var resp map[string]string
		parseResponse(t, w, &resp)
		if resp["error"] != "Failed to start transaction" {
			t.Fatalf("unexpected error message: %v", resp["error"])
		}
	})

	t.Run("CreateBetTx error", func(t *testing.T) {
		t.Parallel()
		tx := newFakeTx(nil)
		store := &betFakeStore{
			session:      sqlc.Session{UserID: 1},
			eventByID:    activeMockEvent(1),
			tx:           tx,
			createBetErr: errors.New("fail"),
		}
		c, w := makeRequest(http.MethodPost, "/bet?eventId=1", `{"side":"A","amount":10}`, &http.Cookie{Name: "session_token", Value: "tok"})
		routes.PlaceBet(c, store)
		if w.Code != http.StatusInternalServerError {
			t.Fatalf("expected status 500, got %d", w.Code)
		}
		var resp map[string]string
		parseResponse(t, w, &resp)
		if resp["error"] != "Failed to record bet" {
			t.Fatalf("unexpected error message: %v", resp["error"])
		}
	})

	t.Run("AddActiveEventPoolTx error", func(t *testing.T) {
		t.Parallel()
		tx := newFakeTx(nil)
		store := &betFakeStore{
			session:   sqlc.Session{UserID: 1},
			eventByID: activeMockEvent(1),
			tx:        tx,
			addErr:    errors.New("fail"),
		}
		c, w := makeRequest(http.MethodPost, "/bet?eventId=1", `{"side":"A","amount":10}`, &http.Cookie{Name: "session_token", Value: "tok"})
		routes.PlaceBet(c, store)
		if w.Code != http.StatusInternalServerError {
			t.Fatalf("expected status 500, got %d", w.Code)
		}
		var resp map[string]string
		parseResponse(t, w, &resp)
		if resp["error"] != "Failed to update totals" {
			t.Fatalf("unexpected error message: %v", resp["error"])
		}
	})

	t.Run("DebitUserBalanceIfSufficientTx error", func(t *testing.T) {
		t.Parallel()
		tx := newFakeTx(nil)
		store := &betFakeStore{
			session:       sqlc.Session{UserID: 1},
			eventByID:     activeMockEvent(1),
			tx:            tx,
			addBalanceErr: errors.New("fail"),
		}
		c, w := makeRequest(http.MethodPost, "/bet?eventId=1", `{"side":"A","amount":10}`, &http.Cookie{Name: "session_token", Value: "tok"})
		routes.PlaceBet(c, store)
		if w.Code != http.StatusInternalServerError {
			t.Fatalf("expected status 500, got %d", w.Code)
		}
		var resp map[string]string
		parseResponse(t, w, &resp)
		if resp["error"] != "Failed to update balance" {
			t.Fatalf("unexpected error message: %v", resp["error"])
		}
	})

	t.Run("AddUserSportEarningsTx error", func(t *testing.T) {
		t.Parallel()
		tx := newFakeTx(nil)
		store := &betFakeStore{
			session:             sqlc.Session{UserID: 1},
			eventByID:           activeMockEvent(1),
			tx:                  tx,
			addSportEarningsErr: errors.New("fail"),
		}
		c, w := makeRequest(http.MethodPost, "/bet?eventId=1", `{"side":"A","amount":10}`, &http.Cookie{Name: "session_token", Value: "tok"})
		routes.PlaceBet(c, store)
		if w.Code != http.StatusInternalServerError {
			t.Fatalf("expected status 500, got %d", w.Code)
		}
		var resp map[string]string
		parseResponse(t, w, &resp)
		if resp["error"] != "Failed to update sport earnings" {
			t.Fatalf("unexpected error message: %v", resp["error"])
		}
	})

	t.Run("Commit failure", func(t *testing.T) {
		t.Parallel()
		tx := newFakeTx(errors.New("commit"))
		store := &betFakeStore{
			session:   sqlc.Session{UserID: 1},
			eventByID: activeMockEvent(1),
			tx:        tx,
		}
		c, w := makeRequest(http.MethodPost, "/bet?eventId=1", `{"side":"A","amount":10}`, &http.Cookie{Name: "session_token", Value: "tok"})
		routes.PlaceBet(c, store)
		if w.Code != http.StatusInternalServerError {
			t.Fatalf("expected status 500, got %d", w.Code)
		}
		var resp map[string]string
		parseResponse(t, w, &resp)
		if resp["error"] != "Failed to finalize bet" {
			t.Fatalf("unexpected error message: %v", resp["error"])
		}
	})

	t.Run("ListActiveEventPoolTotals failure", func(t *testing.T) {
		t.Parallel()
		tx := newFakeTx(nil)
		store := &betFakeStore{
			session:   sqlc.Session{UserID: 1},
			eventByID: activeMockEvent(1),
			tx:        tx,
			totalsErr: errors.New("fail"),
		}
		c, w := makeRequest(http.MethodPost, "/bet?eventId=1", `{"side":"A","amount":10}`, &http.Cookie{Name: "session_token", Value: "tok"})
		routes.PlaceBet(c, store)
		if w.Code != http.StatusInternalServerError {
			t.Fatalf("expected status 500, got %d", w.Code)
		}
		var resp map[string]string
		parseResponse(t, w, &resp)
		if resp["error"] != "Failed to fetch totals" {
			t.Fatalf("unexpected error message: %v", resp["error"])
		}
	})

	t.Run("successful bet", func(t *testing.T) {
		t.Parallel()
		tx := newFakeTx(nil)
		store := &betFakeStore{
			session:   sqlc.Session{UserID: 1},
			eventByID: sqlc.Event{ID: 1, Sport: "NFL", StartTime: time.Now().Add(-time.Hour), EndTime: time.Now().Add(time.Hour)},
			tx:        tx,
			totals: []sqlc.ListActiveEventPoolTotalsRow{
				{Side: "A", Amount: 10},
				{Side: "B", Amount: 15},
			},
		}
		c, w := makeRequest(http.MethodPost, "/bet?eventId=1", `{"side":"B","amount":5}`, &http.Cookie{Name: "session_token", Value: "tok"})
		routes.PlaceBet(c, store)
		if w.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d", w.Code)
		}
		var resp map[string]any
		parseResponse(t, w, &resp)
		if resp["message"] != "Bet placed successfully" {
			t.Fatalf("unexpected message: %v", resp["message"])
		}
		if resp["side"] != "B" {
			t.Fatalf("unexpected side: %v", resp["side"])
		}
		if resp["amount"].(float64) != 5 {
			t.Fatalf("unexpected amount: %v", resp["amount"])
		}
		if resp["totalA"].(float64) != 10 {
			t.Fatalf("unexpected totalA: %v", resp["totalA"])
		}
		if resp["totalB"].(float64) != 15 {
			t.Fatalf("unexpected totalB: %v", resp["totalB"])
		}
		if store.addBalanceArg.ID != 1 || store.addBalanceArg.Balance != 5 {
			t.Fatalf("unexpected balance update: %+v", store.addBalanceArg)
		}
		if store.addSportEarningsArg.UserID != 1 || store.addSportEarningsArg.Sport != "NFL" || store.addSportEarningsArg.Earnings != -5 {
			t.Fatalf("unexpected sport earnings update: %+v", store.addSportEarningsArg)
		}
	})

	t.Run("successful bet using eventId", func(t *testing.T) {
		t.Parallel()
		tx := newFakeTx(nil)
		store := &betFakeStore{
			session:   sqlc.Session{UserID: 2},
			eventByID: sqlc.Event{ID: 42, Sport: "MLB", StartTime: time.Now().Add(-time.Hour), EndTime: time.Now().Add(time.Hour)},
			tx:        tx,
			totals:    []sqlc.ListActiveEventPoolTotalsRow{{Side: "A", Amount: 25}},
		}
		c, w := makeRequest(http.MethodPost, "/bet?eventId=42", `{"side":"A","amount":25}`, &http.Cookie{Name: "session_token", Value: "tok"})
		routes.PlaceBet(c, store)
		if w.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d", w.Code)
		}
		if store.eventIDParam != 42 {
			t.Fatalf("expected GetEvent called with 42, got %d", store.eventIDParam)
		}
		if store.addSportEarningsArg.Sport != "MLB" {
			t.Fatalf("expected sport earnings recorded against MLB, got %s", store.addSportEarningsArg.Sport)
		}
	})
}
