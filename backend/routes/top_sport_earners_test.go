package routes_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
	"github.com/AustinGallegos/Parimutuel/backend/routes"
)

type topSportEarnersFakeQueries struct {
	leaders    []sqlc.ListTopSportEarnersRow
	leadersErr error
	session    sqlc.Session
	sessionErr error
	rank       int64
	rankErr    error
	token      string
	rankParams sqlc.GetUserSportEarningsRankParams
	earning    sqlc.UserSportEarning
	earningErr error
	params     sqlc.ListTopSportEarnersParams
}

func (f *topSportEarnersFakeQueries) ListTopSportEarners(ctx context.Context, arg sqlc.ListTopSportEarnersParams) ([]sqlc.ListTopSportEarnersRow, error) {
	f.params = arg
	return f.leaders, f.leadersErr
}

func (f *topSportEarnersFakeQueries) GetSession(ctx context.Context, token string) (sqlc.Session, error) {
	f.token = token
	return f.session, f.sessionErr
}

func (f *topSportEarnersFakeQueries) GetUserSportEarningsRank(ctx context.Context, arg sqlc.GetUserSportEarningsRankParams) (int64, error) {
	f.rankParams = arg
	return f.rank, f.rankErr
}

func (f *topSportEarnersFakeQueries) GetUserSportEarnings(ctx context.Context, arg sqlc.GetUserSportEarningsParams) (sqlc.UserSportEarning, error) {
	return f.earning, f.earningErr
}

func TestTopSportEarners(t *testing.T) {
	t.Parallel()
	leaders := []sqlc.ListTopSportEarnersRow{{Username: "alice", Earnings: 100}, {Username: "bob", Earnings: 80}}
	tests := []struct {
		name     string
		path     string
		cookies  []*http.Cookie
		queries  *topSportEarnersFakeQueries
		wantCode int
		check    func(t *testing.T, w *httptest.ResponseRecorder, q *topSportEarnersFakeQueries)
	}{
		{
			name:     "missing sport",
			path:     "/top-sport-earners",
			queries:  &topSportEarnersFakeQueries{},
			wantCode: http.StatusBadRequest,
			check: func(t *testing.T, w *httptest.ResponseRecorder, _ *topSportEarnersFakeQueries) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] == "" {
					t.Fatalf("expected error message")
				}
			},
		},
		{
			name:     "list error",
			path:     "/top-sport-earners?sport=basketball",
			queries:  &topSportEarnersFakeQueries{leadersErr: errors.New("db error")},
			wantCode: http.StatusInternalServerError,
			check: func(t *testing.T, w *httptest.ResponseRecorder, _ *topSportEarnersFakeQueries) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] == "" {
					t.Fatalf("expected error message")
				}
			},
		},
		{
			name:     "success no session",
			path:     "/top-sport-earners?sport=basketball",
			queries:  &topSportEarnersFakeQueries{leaders: leaders},
			wantCode: http.StatusOK,
			check: func(t *testing.T, w *httptest.ResponseRecorder, q *topSportEarnersFakeQueries) {
				var resp struct {
					Leaders []struct {
						Username string `json:"username"`
						Earnings int64  `json:"earnings"`
					} `json:"leaders"`
					HasMore      bool   `json:"hasMore"`
					YourRank     *int64 `json:"yourRank"`
					YourEarnings *int64 `json:"yourEarnings"`
				}
				parseResponse(t, w, &resp)
				if len(resp.Leaders) != 2 || resp.Leaders[0].Username != "alice" || resp.Leaders[0].Earnings != 100 {
					t.Fatalf("unexpected leaders: %#v", resp.Leaders)
				}
				if resp.HasMore {
					t.Fatalf("expected hasMore false")
				}
				if resp.YourRank != nil {
					t.Fatalf("unexpected yourRank: %v", *resp.YourRank)
				}
				if resp.YourEarnings != nil {
					t.Fatalf("unexpected yourEarnings: %v", *resp.YourEarnings)
				}
				if q.params.Sport != "basketball" || q.params.Limit != 11 || q.params.Offset != 0 {
					t.Fatalf("unexpected params: %#v", q.params)
				}
			},
		},
		{
			name:     "success with rank",
			path:     "/top-sport-earners?sport=basketball",
			cookies:  []*http.Cookie{{Name: "session_token", Value: "tok"}},
			queries:  &topSportEarnersFakeQueries{leaders: leaders, session: sqlc.Session{UserID: 1}, rank: 3, earning: sqlc.UserSportEarning{Earnings: 700}},
			wantCode: http.StatusOK,
			check: func(t *testing.T, w *httptest.ResponseRecorder, q *topSportEarnersFakeQueries) {
				var resp struct {
					Leaders []struct {
						Username string `json:"username"`
						Earnings int64  `json:"earnings"`
					} `json:"leaders"`
					HasMore      bool   `json:"hasMore"`
					YourRank     *int64 `json:"yourRank"`
					YourEarnings *int64 `json:"yourEarnings"`
				}
				parseResponse(t, w, &resp)
				if resp.YourRank == nil || *resp.YourRank != 3 {
					t.Fatalf("expected yourRank 3, got %v", resp.YourRank)
				}
				if resp.YourEarnings == nil || *resp.YourEarnings != 700 {
					t.Fatalf("expected yourEarnings 700, got %v", resp.YourEarnings)
				}
				if q.token != auth.HashToken("tok") {
					t.Fatalf("expected hashed token passed to GetSession")
				}
				if q.rankParams.UserID != 1 || q.rankParams.Sport != "basketball" {
					t.Fatalf("unexpected rank params: %#v", q.rankParams)
				}
				if q.params.Sport != "basketball" || q.params.Limit != 11 || q.params.Offset != 0 {
					t.Fatalf("unexpected params: %#v", q.params)
				}
			},
		},
		{
			name:     "rank error",
			path:     "/top-sport-earners?sport=basketball",
			cookies:  []*http.Cookie{{Name: "session_token", Value: "tok"}},
			queries:  &topSportEarnersFakeQueries{leaders: leaders, session: sqlc.Session{UserID: 1}, rankErr: errors.New("db error")},
			wantCode: http.StatusOK,
			check: func(t *testing.T, w *httptest.ResponseRecorder, q *topSportEarnersFakeQueries) {
				var resp struct {
					Leaders []struct {
						Username string `json:"username"`
						Earnings int64  `json:"earnings"`
					} `json:"leaders"`
					HasMore      bool   `json:"hasMore"`
					YourRank     *int64 `json:"yourRank"`
					YourEarnings *int64 `json:"yourEarnings"`
				}
				parseResponse(t, w, &resp)
				if resp.YourRank != nil {
					t.Fatalf("unexpected yourRank present")
				}
				if resp.YourEarnings != nil {
					t.Fatalf("unexpected yourEarnings present")
				}
				if q.token != auth.HashToken("tok") {
					t.Fatalf("expected hashed token passed to GetSession")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			c, w := makeRequest(http.MethodGet, tt.path, "", tt.cookies...)
			routes.TopSportEarners(c, tt.queries)
			if w.Code != tt.wantCode {
				t.Fatalf("expected status %d, got %d", tt.wantCode, w.Code)
			}
			tt.check(t, w, tt.queries)
		})
	}
}
