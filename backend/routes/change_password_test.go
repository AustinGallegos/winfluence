package routes_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
	"github.com/AustinGallegos/Parimutuel/backend/routes"

	"golang.org/x/crypto/bcrypt"
)

type changePasswordFakeQueries struct {
	session      sqlc.Session
	sessionErr   error
	user         sqlc.User
	userErr      error
	updateErr    error
	deleteErr    error
	updated      sqlc.UpdateUserPasswordParams
	deletedToken string
}

func (f *changePasswordFakeQueries) GetSession(ctx context.Context, token string) (sqlc.Session, error) {
	return f.session, f.sessionErr
}

func (f *changePasswordFakeQueries) GetUser(ctx context.Context, id int32) (sqlc.User, error) {
	return f.user, f.userErr
}

func (f *changePasswordFakeQueries) UpdateUserPassword(ctx context.Context, arg sqlc.UpdateUserPasswordParams) error {
	f.updated = arg
	return f.updateErr
}

func (f *changePasswordFakeQueries) DeleteSession(ctx context.Context, token string) error {
	f.deletedToken = token
	return f.deleteErr
}

func TestChangePassword(t *testing.T) {
	t.Parallel()

	hashedOld, err := bcrypt.GenerateFromPassword([]byte("OldPass1"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("failed to hash password: %v", err)
	}

	tests := []struct {
		name     string
		body     string
		queries  *changePasswordFakeQueries
		cookie   *http.Cookie
		wantCode int
		check    func(t *testing.T, w *httptest.ResponseRecorder, q *changePasswordFakeQueries)
	}{
		{
			name: "success",
			body: `{"old_password":"OldPass1","new_password":"NewPass1"}`,
			queries: &changePasswordFakeQueries{
				session: sqlc.Session{UserID: 1},
				user:    sqlc.User{ID: 1, Password: string(hashedOld)},
			},
			cookie:   &http.Cookie{Name: "session_token", Value: "token"},
			wantCode: http.StatusOK,
			check: func(t *testing.T, w *httptest.ResponseRecorder, q *changePasswordFakeQueries) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["message"] != "Password updated" {
					t.Fatalf("unexpected message: %v", resp["message"])
				}
				if q.updated.ID != 1 || bcrypt.CompareHashAndPassword([]byte(q.updated.Password), []byte("NewPass1")) != nil {
					t.Fatalf("password not updated correctly")
				}
				if q.deletedToken != auth.HashToken("token") {
					t.Fatalf("expected hashed token to be used for DeleteSession")
				}
				cookies := w.Result().Cookies()
				var sessionCookie, csrfCookie *http.Cookie
				for _, cookie := range cookies {
					if cookie.Name == "session_token" {
						sessionCookie = cookie
					}
					if cookie.Name == "csrf_token" {
						csrfCookie = cookie
					}
				}
				if sessionCookie == nil || sessionCookie.Value != "" || sessionCookie.MaxAge >= 0 {
					t.Fatalf("expected expired session_token cookie")
				}
				if csrfCookie == nil || csrfCookie.Value != "" || csrfCookie.MaxAge >= 0 {
					t.Fatalf("expected expired csrf_token cookie")
				}
			},
		},
		{
			name: "incorrect current password",
			body: `{"old_password":"Wrong1","new_password":"NewPass1"}`,
			queries: &changePasswordFakeQueries{
				session: sqlc.Session{UserID: 1},
				user:    sqlc.User{ID: 1, Password: string(hashedOld)},
			},
			cookie:   &http.Cookie{Name: "session_token", Value: "token"},
			wantCode: http.StatusUnauthorized,
			check: func(t *testing.T, w *httptest.ResponseRecorder, q *changePasswordFakeQueries) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Incorrect current password" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
			},
		},
		{
			name:     "invalid new password",
			body:     `{"old_password":"OldPass1","new_password":"short"}`,
			queries:  &changePasswordFakeQueries{},
			cookie:   &http.Cookie{Name: "session_token", Value: "token"},
			wantCode: http.StatusBadRequest,
			check: func(t *testing.T, w *httptest.ResponseRecorder, q *changePasswordFakeQueries) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Password must be at least 8 characters and include uppercase, lowercase, and number" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
			},
		},
		{
			name:     "no session",
			body:     `{"old_password":"OldPass1","new_password":"NewPass1"}`,
			queries:  &changePasswordFakeQueries{},
			wantCode: http.StatusUnauthorized,
			check: func(t *testing.T, w *httptest.ResponseRecorder, q *changePasswordFakeQueries) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "No session" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
			},
		},
		{
			name:     "invalid session",
			body:     `{"old_password":"OldPass1","new_password":"NewPass1"}`,
			queries:  &changePasswordFakeQueries{sessionErr: fmt.Errorf("not found")},
			cookie:   &http.Cookie{Name: "session_token", Value: "token"},
			wantCode: http.StatusUnauthorized,
			check: func(t *testing.T, w *httptest.ResponseRecorder, q *changePasswordFakeQueries) {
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
			c, w := makeRequest(http.MethodPost, "/change-password", tt.body, cookies...)
			routes.ChangePassword(c, tt.queries, routes.CookieConfig{})
			if w.Code != tt.wantCode {
				t.Fatalf("expected status %d, got %d", tt.wantCode, w.Code)
			}
			tt.check(t, w, tt.queries)
		})
	}
}
