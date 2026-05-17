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

type topSportWinsFakeQueries struct {
	leaders    []sqlc.ListTopSportWinsRow
	leadersErr error
	session    sqlc.Session
	sessionErr error
	rank       int64
	rankErr    error
	wins       int64
	winsErr    error
	token      string
	rankParams sqlc.GetUserSportWinRankParams
	params     sqlc.ListTopSportWinsParams
}

func (f *topSportWinsFakeQueries) ListTopSportWins(ctx context.Context, arg sqlc.ListTopSportWinsParams) ([]sqlc.ListTopSportWinsRow, error) {
	f.params = arg
	return f.leaders, f.leadersErr
}

func (f *topSportWinsFakeQueries) GetSession(ctx context.Context, token string) (sqlc.Session, error) {
	f.token = token
	return f.session, f.sessionErr
}

func (f *topSportWinsFakeQueries) GetUserSportWinRank(ctx context.Context, arg sqlc.GetUserSportWinRankParams) (int64, error) {
	f.rankParams = arg
	return f.rank, f.rankErr
}

func (f *topSportWinsFakeQueries) GetUserSportWins(ctx context.Context, arg sqlc.GetUserSportWinsParams) (int64, error) {
	return f.wins, f.winsErr
}

func TestTopSportWins(t *testing.T) {
	t.Parallel()
	leaders := []sqlc.ListTopSportWinsRow{{Username: "alice", Wins: 7}, {Username: "bob", Wins: 5}}
	tests := []struct {
		name     string
		path     string
		cookies  []*http.Cookie
		queries  *topSportWinsFakeQueries
		wantCode int
		check    func(t *testing.T, w *httptest.ResponseRecorder, q *topSportWinsFakeQueries)
	}{
		{
			name:     "missing sport",
			path:     "/top-sport-wins",
			queries:  &topSportWinsFakeQueries{},
			wantCode: http.StatusBadRequest,
			check: func(t *testing.T, w *httptest.ResponseRecorder, _ *topSportWinsFakeQueries) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] == "" {
					t.Fatalf("expected error message")
				}
			},
		},
		{
			name:     "list error",
			path:     "/top-sport-wins?sport=nba",
			queries:  &topSportWinsFakeQueries{leadersErr: errors.New("db error")},
			wantCode: http.StatusInternalServerError,
			check: func(t *testing.T, w *httptest.ResponseRecorder, _ *topSportWinsFakeQueries) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] == "" {
					t.Fatalf("expected error message")
				}
			},
		},
		{
			name:     "success no session",
			path:     "/top-sport-wins?sport=nba",
			queries:  &topSportWinsFakeQueries{leaders: leaders},
			wantCode: http.StatusOK,
			check: func(t *testing.T, w *httptest.ResponseRecorder, q *topSportWinsFakeQueries) {
				var resp struct {
					Leaders []struct {
						Username string `json:"username"`
						Wins     int64  `json:"wins"`
					} `json:"leaders"`
					HasMore  bool   `json:"hasMore"`
					YourRank *int64 `json:"yourRank"`
					YourWins *int64 `json:"yourWins"`
				}
				parseResponse(t, w, &resp)
				if len(resp.Leaders) != 2 || resp.Leaders[0].Username != "alice" || resp.Leaders[0].Wins != 7 {
					t.Fatalf("unexpected leaders: %#v", resp.Leaders)
				}
				if resp.HasMore {
					t.Fatalf("expected hasMore false")
				}
				if resp.YourRank != nil {
					t.Fatalf("unexpected yourRank: %v", *resp.YourRank)
				}
				if resp.YourWins != nil {
					t.Fatalf("unexpected yourWins: %v", *resp.YourWins)
				}
				if q.params.Sport != "nba" || q.params.Limit != 11 || q.params.Offset != 0 {
					t.Fatalf("unexpected params: %#v", q.params)
				}
			},
		},
		{
			name:     "success with rank",
			path:     "/top-sport-wins?sport=nba",
			cookies:  []*http.Cookie{{Name: "session_token", Value: "tok"}},
			queries:  &topSportWinsFakeQueries{leaders: leaders, session: sqlc.Session{UserID: 2}, rank: 6, wins: 18},
			wantCode: http.StatusOK,
			check: func(t *testing.T, w *httptest.ResponseRecorder, q *topSportWinsFakeQueries) {
				var resp struct {
					Leaders []struct {
						Username string `json:"username"`
						Wins     int64  `json:"wins"`
					} `json:"leaders"`
					HasMore  bool   `json:"hasMore"`
					YourRank *int64 `json:"yourRank"`
					YourWins *int64 `json:"yourWins"`
				}
				parseResponse(t, w, &resp)
				if resp.YourRank == nil || *resp.YourRank != 6 {
					t.Fatalf("expected yourRank 6, got %v", resp.YourRank)
				}
				if resp.YourWins == nil || *resp.YourWins != 18 {
					t.Fatalf("expected yourWins 18, got %v", resp.YourWins)
				}
				if q.token != auth.HashToken("tok") {
					t.Fatalf("expected hashed token passed to GetSession")
				}
				if q.rankParams.Sport != "nba" || q.rankParams.UserID != 2 {
					t.Fatalf("unexpected rank params: %#v", q.rankParams)
				}
			},
		},
		{
			name:     "rank error",
			path:     "/top-sport-wins?sport=nba",
			cookies:  []*http.Cookie{{Name: "session_token", Value: "tok"}},
			queries:  &topSportWinsFakeQueries{leaders: leaders, session: sqlc.Session{UserID: 2}, rankErr: errors.New("db error")},
			wantCode: http.StatusOK,
			check: func(t *testing.T, w *httptest.ResponseRecorder, q *topSportWinsFakeQueries) {
				var resp struct {
					Leaders []struct {
						Username string `json:"username"`
						Wins     int64  `json:"wins"`
					} `json:"leaders"`
					HasMore  bool   `json:"hasMore"`
					YourRank *int64 `json:"yourRank"`
					YourWins *int64 `json:"yourWins"`
				}
				parseResponse(t, w, &resp)
				if resp.YourRank != nil {
					t.Fatalf("unexpected yourRank present")
				}
				if resp.YourWins != nil {
					t.Fatalf("unexpected yourWins present")
				}
				if q.token != auth.HashToken("tok") {
					t.Fatalf("expected hashed token passed to GetSession")
				}
			},
		},
		{
			name:     "wins error",
			path:     "/top-sport-wins?sport=nba",
			cookies:  []*http.Cookie{{Name: "session_token", Value: "tok"}},
			queries:  &topSportWinsFakeQueries{leaders: leaders, session: sqlc.Session{UserID: 2}, rank: 3, winsErr: errors.New("db error")},
			wantCode: http.StatusOK,
			check: func(t *testing.T, w *httptest.ResponseRecorder, _ *topSportWinsFakeQueries) {
				var resp struct {
					Leaders []struct {
						Username string `json:"username"`
						Wins     int64  `json:"wins"`
					} `json:"leaders"`
					HasMore  bool   `json:"hasMore"`
					YourRank *int64 `json:"yourRank"`
					YourWins *int64 `json:"yourWins"`
				}
				parseResponse(t, w, &resp)
				if resp.YourRank != nil {
					t.Fatalf("unexpected yourRank present")
				}
				if resp.YourWins != nil {
					t.Fatalf("unexpected yourWins present")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			c, w := makeRequest(http.MethodGet, tt.path, "", tt.cookies...)
			routes.TopSportWins(c, tt.queries)
			if w.Code != tt.wantCode {
				t.Fatalf("expected status %d, got %d", tt.wantCode, w.Code)
			}
			tt.check(t, w, tt.queries)
		})
	}
}
