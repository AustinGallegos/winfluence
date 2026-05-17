package routes_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
	"github.com/AustinGallegos/Parimutuel/backend/routes"
)

type profileFakeQueries struct {
	session    sqlc.Session
	sessionErr error
	user       sqlc.User
	userErr    error
}

func (f *profileFakeQueries) GetSession(ctx context.Context, token string) (sqlc.Session, error) {
	return f.session, f.sessionErr
}

func (f *profileFakeQueries) GetUser(ctx context.Context, id int32) (sqlc.User, error) {
	return f.user, f.userErr
}

func TestProfile(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		queries  *profileFakeQueries
		cookie   *http.Cookie
		wantCode int
		check    func(t *testing.T, w *httptest.ResponseRecorder)
	}{
		{
			name: "success",
			queries: &profileFakeQueries{
				session: sqlc.Session{UserID: 1},
				user:    sqlc.User{ID: 1, Username: "alice", Email: "alice@example.com", Balance: 50, IsAdmin: true},
			},
			cookie:   &http.Cookie{Name: "session_token", Value: "token"},
			wantCode: http.StatusOK,
			check: func(t *testing.T, w *httptest.ResponseRecorder) {
				var resp struct {
					Username string `json:"username"`
					Email    string `json:"email"`
					Balance  int32  `json:"balance"`
					IsAdmin  bool   `json:"isAdmin"`
				}
				parseResponse(t, w, &resp)
				if resp.Username != "alice" || resp.Email != "alice@example.com" || resp.Balance != 50 || !resp.IsAdmin {
					t.Fatalf("unexpected profile response: %+v", resp)
				}
			},
		},
		{
			name:     "no session",
			queries:  &profileFakeQueries{},
			wantCode: http.StatusUnauthorized,
			check: func(t *testing.T, w *httptest.ResponseRecorder) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "No session" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
			},
		},
		{
			name: "invalid session",
			queries: &profileFakeQueries{
				sessionErr: fmt.Errorf("db error"),
			},
			cookie:   &http.Cookie{Name: "session_token", Value: "token"},
			wantCode: http.StatusUnauthorized,
			check: func(t *testing.T, w *httptest.ResponseRecorder) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Invalid session" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
			},
		},
		{
			name: "user not found",
			queries: &profileFakeQueries{
				session: sqlc.Session{UserID: 1},
				userErr: fmt.Errorf("not found"),
			},
			cookie:   &http.Cookie{Name: "session_token", Value: "token"},
			wantCode: http.StatusInternalServerError,
			check: func(t *testing.T, w *httptest.ResponseRecorder) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "User not found" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
			},
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var cookies []*http.Cookie
			if tt.cookie != nil {
				cookies = append(cookies, tt.cookie)
			}
			c, w := makeRequest(http.MethodGet, "/profile", "", cookies...)
			routes.Profile(c, tt.queries)
			if w.Code != tt.wantCode {
				t.Fatalf("expected status %d, got %d", tt.wantCode, w.Code)
			}
			tt.check(t, w)
		})
	}
}
