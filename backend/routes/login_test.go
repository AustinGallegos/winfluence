package routes_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
	"github.com/AustinGallegos/Parimutuel/backend/routes"

	"golang.org/x/crypto/bcrypt"
)

type loginFakeQueries struct {
	user       sqlc.User
	userErr    error
	emailUser  *sqlc.User
	emailErr   error
	sessionErr error
}

func (f *loginFakeQueries) GetUserByUsername(ctx context.Context, username string) (sqlc.User, error) {
	return f.user, f.userErr
}

func (f *loginFakeQueries) GetUserByEmail(ctx context.Context, email string) (sqlc.User, error) {
	if f.emailUser != nil {
		return *f.emailUser, f.emailErr
	}
	return sqlc.User{}, fmt.Errorf("not found")
}

func (f *loginFakeQueries) CreateSession(ctx context.Context, arg sqlc.CreateSessionParams) (sqlc.Session, error) {
	return sqlc.Session{UserID: arg.UserID, Token: arg.Token, CsrfToken: arg.CsrfToken}, f.sessionErr
}

func TestLogin(t *testing.T) {
	t.Parallel()
	hashed, err := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("failed to hash password: %v", err)
	}

	tests := []struct {
		name     string
		body     string
		queries  *loginFakeQueries
		wantCode int
		check    func(t *testing.T, w *httptest.ResponseRecorder)
	}{
		{
			name:     "success",
			body:     `{"identifier":"test","password":"password"}`,
			queries:  &loginFakeQueries{user: sqlc.User{ID: 1, Username: "test", Email: "test@example.com", Password: string(hashed), IsVerified: true, Balance: 2500, IsAdmin: true}},
			wantCode: http.StatusOK,
			check: func(t *testing.T, w *httptest.ResponseRecorder) {
				var resp struct {
					Username string `json:"username"`
					Email    string `json:"email"`
					Balance  int64  `json:"balance"`
					IsAdmin  bool   `json:"isAdmin"`
				}
				parseResponse(t, w, &resp)
				if resp.Username != "test" {
					t.Fatalf("unexpected username: %v", resp.Username)
				}
				if resp.Email != "test@example.com" {
					t.Fatalf("unexpected email: %v", resp.Email)
				}
				if resp.Balance != 2500 {
					t.Fatalf("unexpected balance: %v", resp.Balance)
				}
				if !resp.IsAdmin {
					t.Fatalf("expected isAdmin true")
				}
				cookies := w.Result().Cookies()
				var sessionCookie, csrfCookie bool
				for _, cookie := range cookies {
					if cookie.Name == "session_token" && cookie.Value != "" {
						sessionCookie = true
					}
					if cookie.Name == "csrf_token" && cookie.Value != "" {
						csrfCookie = true
					}
				}
				if !sessionCookie || !csrfCookie {
					t.Fatalf("expected session and csrf cookies to be set")
				}
			},
		},
		{
			name:     "invalid credentials",
			body:     `{"identifier":"wrong","password":"pass"}`,
			queries:  &loginFakeQueries{userErr: fmt.Errorf("not found")},
			wantCode: http.StatusUnauthorized,
			check: func(t *testing.T, w *httptest.ResponseRecorder) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Invalid credentials" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
			},
		},
		{
			name:     "wrong password",
			body:     `{"identifier":"test","password":"wrong"}`,
			queries:  &loginFakeQueries{user: sqlc.User{ID: 1, Username: "test", Password: string(hashed), IsVerified: true}},
			wantCode: http.StatusUnauthorized,
			check: func(t *testing.T, w *httptest.ResponseRecorder) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Invalid credentials" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
			},
		},
		{
			name:     "unverified",
			body:     `{"identifier":"test","password":"password"}`,
			queries:  &loginFakeQueries{user: sqlc.User{ID: 1, Username: "test", Password: string(hashed)}},
			wantCode: http.StatusUnauthorized,
			check: func(t *testing.T, w *httptest.ResponseRecorder) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Email not verified" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
			},
		},
		{
			name:     "invalid json",
			body:     `{"identifier"`,
			queries:  &loginFakeQueries{},
			wantCode: http.StatusBadRequest,
			check: func(t *testing.T, w *httptest.ResponseRecorder) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Invalid request" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
			},
		},
		{
			name:     "create session error",
			body:     `{"identifier":"test","password":"password"}`,
			queries:  &loginFakeQueries{user: sqlc.User{ID: 1, Username: "test", Password: string(hashed), IsVerified: true}, sessionErr: fmt.Errorf("db error")},
			wantCode: http.StatusInternalServerError,
			check: func(t *testing.T, w *httptest.ResponseRecorder) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Failed to create session" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
			},
		},
		{
			name: "success with email",
			body: `{"identifier":"test@example.com","password":"password"}`,
			queries: &loginFakeQueries{
				userErr:   fmt.Errorf("not found"),
				emailUser: &sqlc.User{ID: 2, Username: "tester", Email: "test@example.com", Password: string(hashed), IsVerified: true, Balance: 1000},
			},
			wantCode: http.StatusOK,
			check: func(t *testing.T, w *httptest.ResponseRecorder) {
				var resp struct {
					Username string `json:"username"`
					Email    string `json:"email"`
					Balance  int64  `json:"balance"`
					IsAdmin  bool   `json:"isAdmin"`
				}
				parseResponse(t, w, &resp)
				if resp.Username != "tester" {
					t.Fatalf("unexpected username: %v", resp.Username)
				}
				if resp.Email != "test@example.com" {
					t.Fatalf("unexpected email: %v", resp.Email)
				}
				if resp.Balance != 1000 {
					t.Fatalf("unexpected balance: %v", resp.Balance)
				}
				if resp.IsAdmin {
					t.Fatalf("expected isAdmin false")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			c, w := makeRequest(http.MethodPost, "/login", tt.body)
			routes.Login(c, tt.queries, routes.CookieConfig{})
			if w.Code != tt.wantCode {
				t.Fatalf("expected status %d, got %d", tt.wantCode, w.Code)
			}
			tt.check(t, w)
		})
	}
}
