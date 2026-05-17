package routes_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
	"github.com/AustinGallegos/Parimutuel/backend/routes"
)

type rewardFakeQueries struct {
	session         sqlc.Session
	sessionErr      error
	sessionToken    string
	count           int64
	countErr        error
	countCalled     bool
	countUserID     int32
	user            sqlc.User
	addErr          error
	addBalanceArg   sqlc.CreditUserBalanceParams
	addCalled       bool
	createTxnArg    sqlc.CreateTransactionParams
	createTxnErr    error
	createTxnCalled bool
	first           time.Time
	firstErr        error
	firstCalled     bool
	firstUserID     int32
}

func (f *rewardFakeQueries) GetSession(ctx context.Context, token string) (sqlc.Session, error) {
	f.sessionToken = token
	return f.session, f.sessionErr
}

func (f *rewardFakeQueries) CountRecentRewardTransactions(ctx context.Context, userID int32) (int64, error) {
	f.countCalled = true
	f.countUserID = userID
	return f.count, f.countErr
}

func (f *rewardFakeQueries) CreditUserBalance(ctx context.Context, arg sqlc.CreditUserBalanceParams) (sqlc.User, error) {
	f.addCalled = true
	f.addBalanceArg = arg
	return f.user, f.addErr
}

func (f *rewardFakeQueries) CreateTransaction(ctx context.Context, arg sqlc.CreateTransactionParams) (sqlc.Transaction, error) {
	f.createTxnCalled = true
	f.createTxnArg = arg
	return sqlc.Transaction{}, f.createTxnErr
}

func (f *rewardFakeQueries) FirstRecentRewardTransaction(ctx context.Context, userID int32) (time.Time, error) {
	f.firstCalled = true
	f.firstUserID = userID
	return f.first, f.firstErr
}

func TestReward(t *testing.T) {
	t.Parallel()
	now := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		name     string
		cookies  []*http.Cookie
		queries  *rewardFakeQueries
		wantCode int
		check    func(t *testing.T, w *httptest.ResponseRecorder, q *rewardFakeQueries)
	}{
		{
			name:     "no session",
			wantCode: http.StatusUnauthorized,
			check: func(t *testing.T, w *httptest.ResponseRecorder, _ *rewardFakeQueries) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Invalid session" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
			},
		},
		{
			name:     "invalid session",
			cookies:  []*http.Cookie{{Name: "session_token", Value: "token"}},
			queries:  &rewardFakeQueries{sessionErr: errors.New("db error")},
			wantCode: http.StatusUnauthorized,
			check: func(t *testing.T, w *httptest.ResponseRecorder, q *rewardFakeQueries) {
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
			name:     "add balance error",
			cookies:  []*http.Cookie{{Name: "session_token", Value: "token"}},
			queries:  &rewardFakeQueries{session: sqlc.Session{UserID: 1}, count: 0, addErr: errors.New("db error")},
			wantCode: http.StatusInternalServerError,
			check: func(t *testing.T, w *httptest.ResponseRecorder, q *rewardFakeQueries) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Failed to update balance" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
				if q.sessionToken != auth.HashToken("token") {
					t.Fatalf("expected hashed token passed to GetSession")
				}
				if !q.countCalled || q.countUserID != 1 {
					t.Fatalf("CountRecentRewardTransactions not called or wrong userID")
				}
				if q.addBalanceArg.ID != 1 || q.addBalanceArg.Balance != 100 {
					t.Fatalf("unexpected AddUserBalance params: %+v", q.addBalanceArg)
				}
			},
		},
		{
			name:     "too many requests",
			cookies:  []*http.Cookie{{Name: "session_token", Value: "token"}},
			queries:  &rewardFakeQueries{session: sqlc.Session{UserID: 1}, count: 3},
			wantCode: http.StatusTooManyRequests,
			check: func(t *testing.T, w *httptest.ResponseRecorder, q *rewardFakeQueries) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Reward already claimed 3 times in the last 8 hours" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
				if !q.countCalled || q.countUserID != 1 {
					t.Fatalf("CountRecentRewardTransactions not called or wrong userID")
				}
				if q.addCalled || q.createTxnCalled {
					t.Fatalf("unexpected AddUserBalance or CreateTransaction call")
				}
			},
		},
		{
			name:     "success",
			cookies:  []*http.Cookie{{Name: "session_token", Value: "token"}},
			queries:  &rewardFakeQueries{session: sqlc.Session{UserID: 1}, count: 0, user: sqlc.User{ID: 1, Balance: 200}},
			wantCode: http.StatusOK,
			check: func(t *testing.T, w *httptest.ResponseRecorder, q *rewardFakeQueries) {
				var resp map[string]interface{}
				parseResponse(t, w, &resp)
				if resp["balance"].(float64) != 200 {
					t.Fatalf("unexpected balance: %v", resp["balance"])
				}
				if resp["remaining"].(float64) != 2 {
					t.Fatalf("unexpected remaining: %v", resp["remaining"])
				}
				if _, ok := resp["next"]; ok {
					t.Fatalf("unexpected next: %v", resp["next"])
				}
				if q.sessionToken != auth.HashToken("token") {
					t.Fatalf("expected hashed token passed to GetSession")
				}
				if !q.countCalled || q.countUserID != 1 {
					t.Fatalf("CountRecentRewardTransactions not called or wrong userID")
				}
				if q.addBalanceArg.ID != 1 || q.addBalanceArg.Balance != 100 {
					t.Fatalf("unexpected AddUserBalance params: %+v", q.addBalanceArg)
				}
				if !q.createTxnCalled {
					t.Fatalf("CreateTransaction not called")
				}
				if q.createTxnArg.UserID != 1 || q.createTxnArg.Amount != 100 || q.createTxnArg.Type != routes.TransactionTypeAdReward {
					t.Fatalf("unexpected CreateTransaction params: %+v", q.createTxnArg)
				}
				if q.firstCalled {
					t.Fatalf("FirstRecentRewardTransaction should not be called")
				}
			},
		},
		{
			name:     "limit reached",
			cookies:  []*http.Cookie{{Name: "session_token", Value: "token"}},
			queries:  &rewardFakeQueries{session: sqlc.Session{UserID: 1}, count: 2, user: sqlc.User{ID: 1, Balance: 200}, first: now},
			wantCode: http.StatusOK,
			check: func(t *testing.T, w *httptest.ResponseRecorder, q *rewardFakeQueries) {
				var resp map[string]interface{}
				parseResponse(t, w, &resp)
				if resp["balance"].(float64) != 200 {
					t.Fatalf("unexpected balance: %v", resp["balance"])
				}
				if resp["remaining"].(float64) != 0 {
					t.Fatalf("unexpected remaining: %v", resp["remaining"])
				}
				expected := now.Add(8 * time.Hour).Format(time.RFC3339)
				if resp["next"].(string) != expected {
					t.Fatalf("unexpected next: %v", resp["next"])
				}
				if q.sessionToken != auth.HashToken("token") {
					t.Fatalf("expected hashed token passed to GetSession")
				}
				if !q.countCalled || q.countUserID != 1 {
					t.Fatalf("CountRecentRewardTransactions not called or wrong userID")
				}
				if q.addBalanceArg.ID != 1 || q.addBalanceArg.Balance != 100 {
					t.Fatalf("unexpected AddUserBalance params: %+v", q.addBalanceArg)
				}
				if !q.firstCalled || q.firstUserID != 1 {
					t.Fatalf("FirstRecentRewardTransaction not called or wrong userID")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			c, w := makeRequest(http.MethodPost, "/reward", "", tt.cookies...)
			routes.Reward(c, tt.queries)
			if w.Code != tt.wantCode {
				t.Fatalf("expected status %d, got %d", tt.wantCode, w.Code)
			}
			tt.check(t, w, tt.queries)
		})
	}
}

func TestRewardStatus(t *testing.T) {
	t.Parallel()
	now := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		name     string
		cookies  []*http.Cookie
		queries  *rewardFakeQueries
		wantCode int
		check    func(t *testing.T, w *httptest.ResponseRecorder, q *rewardFakeQueries)
	}{
		{
			name:     "no session",
			wantCode: http.StatusUnauthorized,
			check: func(t *testing.T, w *httptest.ResponseRecorder, _ *rewardFakeQueries) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Invalid session" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
			},
		},
		{
			name:     "invalid session",
			cookies:  []*http.Cookie{{Name: "session_token", Value: "token"}},
			queries:  &rewardFakeQueries{sessionErr: errors.New("db error")},
			wantCode: http.StatusUnauthorized,
			check: func(t *testing.T, w *httptest.ResponseRecorder, q *rewardFakeQueries) {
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
			name:     "count error",
			cookies:  []*http.Cookie{{Name: "session_token", Value: "token"}},
			queries:  &rewardFakeQueries{session: sqlc.Session{UserID: 1}, countErr: errors.New("db error")},
			wantCode: http.StatusInternalServerError,
			check: func(t *testing.T, w *httptest.ResponseRecorder, q *rewardFakeQueries) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Failed to check rewards" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
				if !q.countCalled || q.countUserID != 1 {
					t.Fatalf("CountRecentRewardTransactions not called or wrong userID")
				}
			},
		},
		{
			name:     "remaining rewards",
			cookies:  []*http.Cookie{{Name: "session_token", Value: "token"}},
			queries:  &rewardFakeQueries{session: sqlc.Session{UserID: 1}, count: 1},
			wantCode: http.StatusOK,
			check: func(t *testing.T, w *httptest.ResponseRecorder, q *rewardFakeQueries) {
				var resp map[string]interface{}
				parseResponse(t, w, &resp)
				if resp["remaining"].(float64) != 2 {
					t.Fatalf("unexpected remaining: %v", resp["remaining"])
				}
				if q.firstCalled {
					t.Fatalf("FirstRecentRewardTransaction should not be called")
				}
			},
		},
		{
			name:     "no rewards left",
			cookies:  []*http.Cookie{{Name: "session_token", Value: "token"}},
			queries:  &rewardFakeQueries{session: sqlc.Session{UserID: 1}, count: 3, first: now},
			wantCode: http.StatusOK,
			check: func(t *testing.T, w *httptest.ResponseRecorder, q *rewardFakeQueries) {
				var resp map[string]interface{}
				parseResponse(t, w, &resp)
				if resp["remaining"].(float64) != 0 {
					t.Fatalf("unexpected remaining: %v", resp["remaining"])
				}
				expected := now.Add(8 * time.Hour).Format(time.RFC3339)
				if resp["next"].(string) != expected {
					t.Fatalf("unexpected next: %v", resp["next"])
				}
				if !q.firstCalled || q.firstUserID != 1 {
					t.Fatalf("FirstRecentRewardTransaction not called or wrong userID")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			c, w := makeRequest(http.MethodGet, "/reward", "", tt.cookies...)
			routes.RewardStatus(c, tt.queries)
			if w.Code != tt.wantCode {
				t.Fatalf("expected status %d, got %d", tt.wantCode, w.Code)
			}
			tt.check(t, w, tt.queries)
		})
	}
}
