package routes_test

import (
	"context"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	"github.com/AustinGallegos/Parimutuel/backend/db"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
	"github.com/AustinGallegos/Parimutuel/backend/internal/testdb"
	"github.com/AustinGallegos/Parimutuel/backend/routes"
)

func setupBetEnv(t *testing.T) (*db.Store, sqlc.Event, sqlc.User, string, func()) {
	t.Helper()
	return setupBetEnvWithWindow(t, time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
}

func setupBetEnvWithWindow(t *testing.T, startTime, endTime time.Time) (*db.Store, sqlc.Event, sqlc.User, string, func()) {
	t.Helper()

	conn, cleanup := testdb.SetupTestDB(t)
	store := db.NewStore(conn)
	ctx := context.Background()

	user, err := store.CreateUser(ctx, sqlc.CreateUserParams{Username: "user", Email: "u@example.com", Password: "p", IsAdmin: false, IsVerified: true})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	user, err = store.CreditUserBalance(ctx, sqlc.CreditUserBalanceParams{ID: user.ID, Balance: 100})
	if err != nil {
		t.Fatalf("add balance: %v", err)
	}
	token := "tok"
	_, err = store.CreateSession(ctx, sqlc.CreateSessionParams{UserID: user.ID, Token: auth.HashToken(token), CsrfToken: "csrf"})
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	event, err := store.CreateEvent(ctx, sqlc.CreateEventParams{Name: "e", StartTime: startTime, EndTime: endTime, SideA: "A", SideB: "B"})
	if err != nil {
		t.Fatalf("create event: %v", err)
	}
	for i := 0; i < 100; i++ {
		_, err = store.CreateActiveEventPool(ctx, sqlc.CreateActiveEventPoolParams{EventID: event.ID, Side: "A", Bucket: int32(i), Amount: 0})
		if err != nil {
			t.Fatalf("create pool A: %v", err)
		}
		_, err = store.CreateActiveEventPool(ctx, sqlc.CreateActiveEventPoolParams{EventID: event.ID, Side: "B", Bucket: int32(i), Amount: 0})
		if err != nil {
			t.Fatalf("create pool B: %v", err)
		}
	}
	return store, event, user, token, cleanup
}

func TestPlaceBetTransaction(t *testing.T) {
	t.Parallel()
	t.Run("commit on success", func(t *testing.T) {
		t.Parallel()
		store, event, user, token, cleanup := setupBetEnv(t)
		defer cleanup()
		c, w := makeRequest(http.MethodPost, "/bet?eventId=1", `{"side":"A","amount":10}`, &http.Cookie{Name: "session_token", Value: token})
		routes.PlaceBet(c, store)
		if w.Code != http.StatusOK {
			t.Fatalf("expected status OK, got %d", w.Code)
		}
		bets, err := store.GetBetsByUserEvent(context.Background(), sqlc.GetBetsByUserEventParams{UserID: user.ID, EventID: event.ID})
		if err != nil || len(bets) != 1 {
			t.Fatalf("expected 1 bet, got %v err %v", len(bets), err)
		}
		totals, err := store.ListActiveEventPoolTotals(context.Background(), event.ID)
		if err != nil {
			t.Fatalf("totals: %v", err)
		}
		var totalA int64
		for _, trow := range totals {
			if trow.Side == "A" {
				totalA = trow.Amount
			}
		}
		if totalA != 10 {
			t.Fatalf("expected totalA 10, got %v", totalA)
		}
		u, err := store.GetUser(context.Background(), user.ID)
		if err != nil {
			t.Fatalf("get user: %v", err)
		}
		if u.Balance != 90 {
			t.Fatalf("expected balance 90, got %d", u.Balance)
		}
	})

	t.Run("rollback on failure", func(t *testing.T) {
		t.Parallel()
		store, event, user, token, cleanup := setupBetEnv(t)
		defer cleanup()
		c, w := makeRequest(http.MethodPost, "/bet?eventId=1", `{"side":"X","amount":10}`, &http.Cookie{Name: "session_token", Value: token})
		routes.PlaceBet(c, store)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected bad request, got %d", w.Code)
		}
		bets, err := store.GetBetsByUserEvent(context.Background(), sqlc.GetBetsByUserEventParams{UserID: user.ID, EventID: event.ID})
		if err != nil {
			t.Fatalf("get bets: %v", err)
		}
		if len(bets) != 0 {
			t.Fatalf("expected 0 bets, got %d", len(bets))
		}
		totals, err := store.ListActiveEventPoolTotals(context.Background(), event.ID)
		if err != nil {
			t.Fatalf("totals: %v", err)
		}
		for _, tr := range totals {
			if tr.Amount != 0 {
				t.Fatalf("expected zero totals, got %v", tr.Amount)
			}
		}
		u, err := store.GetUser(context.Background(), user.ID)
		if err != nil {
			t.Fatalf("get user: %v", err)
		}
		if u.Balance != 100 {
			t.Fatalf("expected balance 100, got %d", u.Balance)
		}
	})

	t.Run("rejects ended event without writes", func(t *testing.T) {
		t.Parallel()
		store, event, user, token, cleanup := setupBetEnvWithWindow(t, time.Now().Add(-2*time.Hour), time.Now().Add(-time.Hour))
		defer cleanup()
		c, w := makeRequest(http.MethodPost, "/bet?eventId=1", `{"side":"A","amount":10}`, &http.Cookie{Name: "session_token", Value: token})
		routes.PlaceBet(c, store)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected bad request, got %d", w.Code)
		}
		var resp map[string]string
		parseResponse(t, w, &resp)
		if resp["error"] != "Event is not active for betting" {
			t.Fatalf("unexpected error message: %v", resp["error"])
		}
		bets, err := store.GetBetsByUserEvent(context.Background(), sqlc.GetBetsByUserEventParams{UserID: user.ID, EventID: event.ID})
		if err != nil {
			t.Fatalf("get bets: %v", err)
		}
		if len(bets) != 0 {
			t.Fatalf("expected 0 bets, got %d", len(bets))
		}
		totals, err := store.ListActiveEventPoolTotals(context.Background(), event.ID)
		if err != nil {
			t.Fatalf("totals: %v", err)
		}
		for _, tr := range totals {
			if tr.Amount != 0 {
				t.Fatalf("expected zero totals, got %v", tr.Amount)
			}
		}
		u, err := store.GetUser(context.Background(), user.ID)
		if err != nil {
			t.Fatalf("get user: %v", err)
		}
		if u.Balance != 100 {
			t.Fatalf("expected balance 100, got %d", u.Balance)
		}
	})

	t.Run("rejects future event without writes", func(t *testing.T) {
		t.Parallel()
		store, event, user, token, cleanup := setupBetEnvWithWindow(t, time.Now().Add(time.Hour), time.Now().Add(2*time.Hour))
		defer cleanup()
		c, w := makeRequest(http.MethodPost, "/bet?eventId=1", `{"side":"A","amount":10}`, &http.Cookie{Name: "session_token", Value: token})
		routes.PlaceBet(c, store)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected bad request, got %d", w.Code)
		}
		var resp map[string]string
		parseResponse(t, w, &resp)
		if resp["error"] != "Event is not active for betting" {
			t.Fatalf("unexpected error message: %v", resp["error"])
		}
		bets, err := store.GetBetsByUserEvent(context.Background(), sqlc.GetBetsByUserEventParams{UserID: user.ID, EventID: event.ID})
		if err != nil {
			t.Fatalf("get bets: %v", err)
		}
		if len(bets) != 0 {
			t.Fatalf("expected 0 bets, got %d", len(bets))
		}
		totals, err := store.ListActiveEventPoolTotals(context.Background(), event.ID)
		if err != nil {
			t.Fatalf("totals: %v", err)
		}
		for _, tr := range totals {
			if tr.Amount != 0 {
				t.Fatalf("expected zero totals, got %v", tr.Amount)
			}
		}
		u, err := store.GetUser(context.Background(), user.ID)
		if err != nil {
			t.Fatalf("get user: %v", err)
		}
		if u.Balance != 100 {
			t.Fatalf("expected balance 100, got %d", u.Balance)
		}
	})

	t.Run("concurrent debits never overdraw", func(t *testing.T) {
		store, event, user, token, cleanup := setupBetEnv(t)
		defer cleanup()

		var wg sync.WaitGroup
		var successCount atomic.Int32
		var insufficientCount atomic.Int32

		place := func() {
			defer wg.Done()
			c, w := makeRequest(http.MethodPost, "/bet?eventId=1", `{"side":"A","amount":80}`, &http.Cookie{Name: "session_token", Value: token})
			routes.PlaceBet(c, store)
			switch w.Code {
			case http.StatusOK:
				successCount.Add(1)
			case http.StatusBadRequest:
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Insufficient balance" {
					t.Errorf("unexpected error: %v", resp["error"])
				}
				insufficientCount.Add(1)
			default:
				t.Errorf("unexpected status code: %d", w.Code)
			}
		}

		wg.Add(2)
		go place()
		go place()
		wg.Wait()

		if successCount.Load() != 1 || insufficientCount.Load() != 1 {
			t.Fatalf("expected one success and one insufficient balance, got success=%d insufficient=%d", successCount.Load(), insufficientCount.Load())
		}

		bets, err := store.GetBetsByUserEvent(context.Background(), sqlc.GetBetsByUserEventParams{UserID: user.ID, EventID: event.ID})
		if err != nil {
			t.Fatalf("get bets: %v", err)
		}
		if len(bets) != 1 {
			t.Fatalf("expected 1 bet, got %d", len(bets))
		}

		u, err := store.GetUser(context.Background(), user.ID)
		if err != nil {
			t.Fatalf("get user: %v", err)
		}
		if u.Balance != 20 {
			t.Fatalf("expected balance 20, got %d", u.Balance)
		}
	})
}
