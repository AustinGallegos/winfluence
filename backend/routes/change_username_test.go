package routes_test

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
	"github.com/AustinGallegos/Parimutuel/backend/routes"
)

type changeUsernameFakeQueries struct {
	session    sqlc.Session
	sessionErr error
	user       sqlc.User
	userErr    error
	updated    sqlc.UpdateUsernameParams
	updateErr  error
	gotToken   string
}

func (f *changeUsernameFakeQueries) GetSession(ctx context.Context, token string) (sqlc.Session, error) {
	f.gotToken = token
	return f.session, f.sessionErr
}

func (f *changeUsernameFakeQueries) GetUserByUsername(ctx context.Context, username string) (sqlc.User, error) {
	return f.user, f.userErr
}

func (f *changeUsernameFakeQueries) UpdateUsername(ctx context.Context, arg sqlc.UpdateUsernameParams) error {
	f.updated = arg
	return f.updateErr
}

func TestChangeUsername(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		body     string
		queries  *changeUsernameFakeQueries
		cookie   *http.Cookie
		wantCode int
		check    func(t *testing.T, w *httptest.ResponseRecorder, q *changeUsernameFakeQueries)
	}{
		{
			name: "success",
			body: `{"username":"newname"}`,
			queries: &changeUsernameFakeQueries{
				session: sqlc.Session{UserID: 1},
				userErr: sql.ErrNoRows,
			},
			cookie:   &http.Cookie{Name: "session_token", Value: "token"},
			wantCode: http.StatusOK,
			check: func(t *testing.T, w *httptest.ResponseRecorder, q *changeUsernameFakeQueries) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["message"] != "Username updated" {
					t.Fatalf("unexpected message: %v", resp["message"])
				}
				if q.gotToken != auth.HashToken("token") {
					t.Fatalf("expected hashed token to be used for GetSession")
				}
				if q.updated.ID != 1 || q.updated.Username != "newname" {
					t.Fatalf("username not updated correctly")
				}
			},
		},
		{
			name: "username taken",
			body: `{"username":"taken"}`,
			queries: &changeUsernameFakeQueries{
				session: sqlc.Session{UserID: 1},
				user:    sqlc.User{ID: 2},
				userErr: nil,
			},
			cookie:   &http.Cookie{Name: "session_token", Value: "token"},
			wantCode: http.StatusBadRequest,
			check: func(t *testing.T, w *httptest.ResponseRecorder, q *changeUsernameFakeQueries) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Username already taken" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
			},
		},
		{
			name:     "invalid username",
			body:     `{"username":"!!"}`,
			queries:  &changeUsernameFakeQueries{},
			cookie:   &http.Cookie{Name: "session_token", Value: "token"},
			wantCode: http.StatusBadRequest,
			check: func(t *testing.T, w *httptest.ResponseRecorder, q *changeUsernameFakeQueries) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Invalid username format" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
			},
		},
		{
			name:     "no session",
			body:     `{"username":"newname"}`,
			queries:  &changeUsernameFakeQueries{},
			wantCode: http.StatusUnauthorized,
			check: func(t *testing.T, w *httptest.ResponseRecorder, q *changeUsernameFakeQueries) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "No session" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
			},
		},
		{
			name:     "invalid session",
			body:     `{"username":"newname"}`,
			queries:  &changeUsernameFakeQueries{sessionErr: fmt.Errorf("not found")},
			cookie:   &http.Cookie{Name: "session_token", Value: "token"},
			wantCode: http.StatusUnauthorized,
			check: func(t *testing.T, w *httptest.ResponseRecorder, q *changeUsernameFakeQueries) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Invalid session" {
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
			c, w := makeRequest(http.MethodPost, "/change-username", tt.body, cookies...)
			routes.ChangeUsername(c, tt.queries)
			if w.Code != tt.wantCode {
				t.Fatalf("expected status %d, got %d", tt.wantCode, w.Code)
			}
			tt.check(t, w, tt.queries)
		})
	}
}
