package routes_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
	"github.com/AustinGallegos/Parimutuel/backend/routes"

	"github.com/gin-gonic/gin"
)

type ledgerFakeQueries struct {
	session       sqlc.Session
	getSessionErr error
	receivedToken string
	listParams    sqlc.ListTransactionsByUserParams
	listTxs       []sqlc.Transaction
	listErr       error
}

func (f *ledgerFakeQueries) GetSession(_ context.Context, token string) (sqlc.Session, error) {
	f.receivedToken = token
	if f.getSessionErr != nil {
		return sqlc.Session{}, f.getSessionErr
	}
	return f.session, nil
}

func (f *ledgerFakeQueries) ListTransactionsByUser(_ context.Context, arg sqlc.ListTransactionsByUserParams) ([]sqlc.Transaction, error) {
	f.listParams = arg
	if f.listErr != nil {
		return nil, f.listErr
	}
	return f.listTxs, nil
}

func TestLedgerNoSession(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	queries := &ledgerFakeQueries{}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodGet, "/ledger", nil)

	routes.Ledger(c, queries)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", w.Code)
	}

	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp["error"] != "Invalid session" {
		t.Fatalf("unexpected error message: %v", resp["error"])
	}
}

func TestLedgerInvalidSession(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	queries := &ledgerFakeQueries{getSessionErr: errors.New("not found")}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodGet, "/ledger", nil)
	c.Request.AddCookie(&http.Cookie{Name: "session_token", Value: "token"})

	routes.Ledger(c, queries)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", w.Code)
	}
	if queries.receivedToken != auth.HashToken("token") {
		t.Fatalf("expected hashed token passed to GetSession")
	}
}

func TestLedgerListTransactionsError(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	queries := &ledgerFakeQueries{
		session: sqlc.Session{UserID: 42},
		listErr: errors.New("db error"),
	}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodGet, "/ledger", nil)
	c.Request.AddCookie(&http.Cookie{Name: "session_token", Value: "token"})

	routes.Ledger(c, queries)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", w.Code)
	}
	if queries.receivedToken != auth.HashToken("token") {
		t.Fatalf("expected hashed token passed to GetSession")
	}
	if queries.listParams.UserID != 42 {
		t.Fatalf("expected user id 42, got %d", queries.listParams.UserID)
	}
	if queries.listParams.Offset != 0 {
		t.Fatalf("expected offset 0 by default, got %d", queries.listParams.Offset)
	}
}

func TestLedgerSuccess(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	now := time.Unix(1700000000, 0)
	queries := &ledgerFakeQueries{
		session: sqlc.Session{UserID: 7},
		listTxs: []sqlc.Transaction{
			{
				ID:        1,
				UserID:    7,
				Amount:    2500,
				Type:      "credit",
				EventID:   sql.NullInt32{Int32: 4, Valid: true},
				BetID:     sql.NullInt32{Int32: 9, Valid: true},
				CreatedAt: now,
			},
			{
				ID:        2,
				UserID:    7,
				Amount:    -1000,
				Type:      "debit",
				EventID:   sql.NullInt32{Valid: false},
				BetID:     sql.NullInt32{Valid: false},
				CreatedAt: now.Add(time.Hour),
			},
		},
	}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req, _ := http.NewRequest(http.MethodGet, "/ledger?offset=5", nil)
	req.AddCookie(&http.Cookie{Name: "session_token", Value: "token"})
	c.Request = req

	routes.Ledger(c, queries)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
	if queries.receivedToken != auth.HashToken("token") {
		t.Fatalf("expected hashed token passed to GetSession")
	}
	if queries.listParams.UserID != 7 {
		t.Fatalf("expected user id 7, got %d", queries.listParams.UserID)
	}
	if queries.listParams.Offset != 5 {
		t.Fatalf("expected offset 5 from query string, got %d", queries.listParams.Offset)
	}

	var resp struct {
		Transactions []struct {
			ID        int32         `json:"id"`
			Amount    int64         `json:"amount"`
			Type      string        `json:"type"`
			EventID   sql.NullInt32 `json:"event_id"`
			BetID     sql.NullInt32 `json:"bet_id"`
			CreatedAt time.Time     `json:"created_at"`
		} `json:"transactions"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(resp.Transactions) != 2 {
		t.Fatalf("expected 2 transactions, got %d", len(resp.Transactions))
	}
	if resp.Transactions[0].ID != 1 || resp.Transactions[0].Amount != 2500 || !resp.Transactions[0].EventID.Valid || resp.Transactions[0].EventID.Int32 != 4 {
		t.Fatalf("unexpected first transaction: %+v", resp.Transactions[0])
	}
	if resp.Transactions[1].BetID.Valid {
		t.Fatalf("expected second transaction bet id to be null")
	}
}

func TestLedgerFormatsTransactionType(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	now := time.Unix(1700000000, 0)
	queries := &ledgerFakeQueries{
		session: sqlc.Session{UserID: 11},
		listTxs: []sqlc.Transaction{
			{ID: 1, UserID: 11, Amount: 100, Type: routes.TransactionTypeAdReward, CreatedAt: now},
			{ID: 2, UserID: 11, Amount: 1000, Type: routes.TransactionTypeSignupBonus, CreatedAt: now.Add(30 * time.Second)},
			{ID: 3, UserID: 11, Amount: -500, Type: routes.TransactionTypeBet, CreatedAt: now.Add(time.Minute)},
		},
	}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req, _ := http.NewRequest(http.MethodGet, "/ledger", nil)
	req.AddCookie(&http.Cookie{Name: "session_token", Value: "token"})
	c.Request = req

	routes.Ledger(c, queries)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var resp struct {
		Transactions []struct {
			Type string `json:"type"`
		} `json:"transactions"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	wantTypes := []string{
		routes.TransactionTypeAdReward,
		routes.TransactionTypeSignupBonus,
		routes.TransactionTypeBet,
	}
	if len(resp.Transactions) != len(wantTypes) {
		t.Fatalf("expected %d transactions, got %d", len(wantTypes), len(resp.Transactions))
	}

	for i, want := range wantTypes {
		if resp.Transactions[i].Type != want {
			t.Fatalf("transaction %d: expected type %q, got %q", i, want, resp.Transactions[i].Type)
		}
	}
}
