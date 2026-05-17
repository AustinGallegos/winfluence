package routes_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
	"github.com/AustinGallegos/Parimutuel/backend/routes"

	"github.com/gin-gonic/gin"
)

type fakeVerifyQueries struct {
	vt        sqlc.VerificationToken
	getErr    error
	markErr   error
	deleteErr error
	createErr error

	getCalled    bool
	deleteCalled bool
	markCalled   bool
	createCalled bool

	lastToken string
}

func (f *fakeVerifyQueries) GetVerificationToken(ctx context.Context, token string) (sqlc.VerificationToken, error) {
	f.getCalled = true
	f.lastToken = token
	if f.getErr != nil {
		return sqlc.VerificationToken{}, f.getErr
	}
	return f.vt, nil
}

func (f *fakeVerifyQueries) DeleteVerificationToken(ctx context.Context, token string) error {
	f.deleteCalled = true
	if f.deleteErr != nil {
		return f.deleteErr
	}
	return nil
}

func (f *fakeVerifyQueries) MarkUserVerified(ctx context.Context, id int32) error {
	f.markCalled = true
	if f.markErr != nil {
		return f.markErr
	}
	return nil
}

func (f *fakeVerifyQueries) CreateSession(ctx context.Context, arg sqlc.CreateSessionParams) (sqlc.Session, error) {
	f.createCalled = true
	if f.createErr != nil {
		return sqlc.Session{}, f.createErr
	}
	return sqlc.Session{}, nil
}

func TestVerifyEmail(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	token := "token123"
	hashed := auth.HashToken(token)
	frontendURL := "http://localhost:5173"

	tests := []struct {
		name         string
		token        string
		queries      *fakeVerifyQueries
		wantStatus   int
		wantBody     map[string]string
		wantLocation string
		check        func(t *testing.T, q *fakeVerifyQueries, w *httptest.ResponseRecorder)
	}{
		{
			name:       "missing token",
			queries:    &fakeVerifyQueries{},
			wantStatus: http.StatusBadRequest,
			wantBody:   map[string]string{"error": "Missing token"},
			check: func(t *testing.T, q *fakeVerifyQueries, w *httptest.ResponseRecorder) {
				if q.getCalled || q.markCalled || q.deleteCalled || q.createCalled {
					t.Fatalf("no queries should be called when token is missing")
				}
			},
		},
		{
			name:       "invalid token",
			token:      token,
			queries:    &fakeVerifyQueries{getErr: errors.New("not found")},
			wantStatus: http.StatusBadRequest,
			wantBody:   map[string]string{"error": "Invalid or expired token"},
			check: func(t *testing.T, q *fakeVerifyQueries, w *httptest.ResponseRecorder) {
				if !q.getCalled {
					t.Fatalf("GetVerificationToken not called")
				}
				if q.lastToken != hashed {
					t.Fatalf("expected hashed token %s, got %s", hashed, q.lastToken)
				}
				if q.markCalled || q.deleteCalled || q.createCalled {
					t.Fatalf("unexpected additional queries on invalid token")
				}
				if len(w.Result().Cookies()) != 0 {
					t.Fatalf("no cookies expected on error")
				}
			},
		},
		{
			name:       "token deletion failure",
			token:      token,
			queries:    &fakeVerifyQueries{vt: sqlc.VerificationToken{UserID: 7}, deleteErr: errors.New("db error")},
			wantStatus: http.StatusInternalServerError,
			wantBody:   map[string]string{"error": "Failed to delete verification token"},
			check: func(t *testing.T, q *fakeVerifyQueries, w *httptest.ResponseRecorder) {
				if !q.getCalled || !q.markCalled || !q.deleteCalled {
					t.Fatalf("expected get, mark, and delete to be called on delete failure")
				}
				if q.createCalled {
					t.Fatalf("CreateSession should not be called when token deletion fails")
				}
				if q.lastToken != hashed {
					t.Fatalf("expected hashed token %s, got %s", hashed, q.lastToken)
				}
				if len(w.Result().Cookies()) != 0 {
					t.Fatalf("no cookies expected on delete failure")
				}
			},
		},
		{
			name:       "session creation failure",
			token:      token,
			queries:    &fakeVerifyQueries{vt: sqlc.VerificationToken{UserID: 7}, createErr: errors.New("db error")},
			wantStatus: http.StatusInternalServerError,
			wantBody:   map[string]string{"error": "Failed to create session"},
			check: func(t *testing.T, q *fakeVerifyQueries, w *httptest.ResponseRecorder) {
				if !q.getCalled || !q.markCalled || !q.deleteCalled || !q.createCalled {
					t.Fatalf("expected all queries to be called on session failure")
				}
				if q.lastToken != hashed {
					t.Fatalf("expected hashed token %s, got %s", hashed, q.lastToken)
				}
				if len(w.Result().Cookies()) != 0 {
					t.Fatalf("no cookies expected on session failure")
				}
			},
		},
		{
			name:         "success",
			token:        token,
			queries:      &fakeVerifyQueries{vt: sqlc.VerificationToken{UserID: 7}},
			wantStatus:   http.StatusSeeOther,
			wantLocation: frontendURL + "/",
			check: func(t *testing.T, q *fakeVerifyQueries, w *httptest.ResponseRecorder) {
				if !q.getCalled || !q.markCalled || !q.deleteCalled || !q.createCalled {
					t.Fatalf("expected all queries to be called on success")
				}
				if q.lastToken != hashed {
					t.Fatalf("expected hashed token %s, got %s", hashed, q.lastToken)
				}
				var sessionCookie, csrfCookie bool
				for _, c := range w.Result().Cookies() {
					if c.Name == "session_token" {
						sessionCookie = true
					}
					if c.Name == "csrf_token" {
						csrfCookie = true
					}
				}
				if !sessionCookie || !csrfCookie {
					t.Fatalf("expected session and csrf cookies to be set")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)

			url := "/verify"
			if tt.token != "" {
				url += "?token=" + tt.token
			}
			req := httptest.NewRequest(http.MethodGet, url, nil)
			c.Request = req

			routes.VerifyEmail(c, tt.queries, frontendURL, routes.CookieConfig{})

			if w.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d", tt.wantStatus, w.Code)
			}

			if tt.wantLocation != "" {
				if loc := w.Header().Get("Location"); loc != tt.wantLocation {
					t.Fatalf("expected redirect to %q, got %q", tt.wantLocation, loc)
				}
			}
			if tt.wantBody != nil {
				var resp map[string]string
				if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
					t.Fatalf("parse response: %v", err)
				}
				for k, v := range tt.wantBody {
					if resp[k] != v {
						t.Fatalf("expected %s %q, got %q", k, v, resp[k])
					}
				}
			}

			tt.check(t, tt.queries, w)
		})
	}
}
