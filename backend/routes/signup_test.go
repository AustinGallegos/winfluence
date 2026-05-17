package routes_test

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
	"github.com/AustinGallegos/Parimutuel/backend/routes"

	"golang.org/x/crypto/bcrypt"
)

type signupFakeQueries struct {
	userByUsername sqlc.User
	userByEmail    sqlc.User
	userErr        error
	emailErr       error
	createErr      error
	tokenErr       error
	createArg      sqlc.CreateUserParams
	tokenArg       sqlc.CreateVerificationTokenParams
	addBalanceArg  sqlc.CreditUserBalanceParams
	addBalanceErr  error
	createTxnArg   sqlc.CreateTransactionParams
	createTxnErr   error
}

func (f *signupFakeQueries) GetUserByUsername(ctx context.Context, username string) (sqlc.User, error) {
	return f.userByUsername, f.userErr
}

func (f *signupFakeQueries) GetUserByEmail(ctx context.Context, email string) (sqlc.User, error) {
	return f.userByEmail, f.emailErr
}

func (f *signupFakeQueries) CreateUser(ctx context.Context, arg sqlc.CreateUserParams) (sqlc.User, error) {
	f.createArg = arg
	return sqlc.User{ID: 1, Username: arg.Username, Email: arg.Email, Password: arg.Password, IsAdmin: arg.IsAdmin, IsVerified: arg.IsVerified}, f.createErr
}

func (f *signupFakeQueries) CreateVerificationToken(ctx context.Context, arg sqlc.CreateVerificationTokenParams) error {
	f.tokenArg = arg
	return f.tokenErr
}

func (f *signupFakeQueries) CreditUserBalance(ctx context.Context, arg sqlc.CreditUserBalanceParams) (sqlc.User, error) {
	f.addBalanceArg = arg
	return sqlc.User{ID: arg.ID}, f.addBalanceErr
}

func (f *signupFakeQueries) CreateTransaction(ctx context.Context, arg sqlc.CreateTransactionParams) (sqlc.Transaction, error) {
	f.createTxnArg = arg
	return sqlc.Transaction{}, f.createTxnErr
}

type fakeSender struct {
	to, subject, body string
	err               error
}

func (f *fakeSender) Send(to, subject, body string) error {
	f.to = to
	f.subject = subject
	f.body = body
	return f.err
}

func TestSignup(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		body     string
		queries  *signupFakeQueries
		sender   *fakeSender
		wantCode int
		check    func(t *testing.T, w *httptest.ResponseRecorder, q *signupFakeQueries, s *fakeSender)
	}{
		{
			name:     "success",
			body:     `{"username":"new","email":"a@b.com","password":"Password1"}`,
			queries:  &signupFakeQueries{userErr: sql.ErrNoRows, emailErr: sql.ErrNoRows},
			sender:   &fakeSender{},
			wantCode: http.StatusOK,
			check: func(t *testing.T, w *httptest.ResponseRecorder, q *signupFakeQueries, s *fakeSender) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["message"] != "Signup successful, please verify your email" {
					t.Fatalf("unexpected message: %v", resp["message"])
				}
				if q.createArg.Username != "new" || q.createArg.Email != "a@b.com" {
					t.Fatalf("expected params passed to CreateUser")
				}
				if q.createArg.IsAdmin || q.createArg.IsVerified {
					t.Fatalf("expected flags false")
				}
				if q.createArg.Password == "Password1" {
					t.Fatalf("expected password to be hashed")
				}
				if err := bcrypt.CompareHashAndPassword([]byte(q.createArg.Password), []byte("Password1")); err != nil {
					t.Fatalf("stored password hash invalid: %v", err)
				}
				if q.tokenArg.UserID != 1 || q.tokenArg.Token == "" {
					t.Fatalf("token not stored correctly")
				}
				if s.to != "a@b.com" {
					t.Fatalf("email not sent")
				}
				if !strings.Contains(s.body, "Verify Email") {
					t.Fatalf("expected verification CTA in email body")
				}
				if !strings.Contains(s.body, "http://localhost:8080/verify?token=") {
					t.Fatalf("expected verification link in email body")
				}
				if q.addBalanceArg.ID != 1 || q.addBalanceArg.Balance != 1000 {
					t.Fatalf("unexpected AddUserBalance params: %+v", q.addBalanceArg)
				}
				if q.createTxnArg.UserID != 1 || q.createTxnArg.Amount != 1000 || q.createTxnArg.Type != routes.TransactionTypeSignupBonus {
					t.Fatalf("unexpected CreateTransaction params: %+v", q.createTxnArg)
				}
			},
		},
		{
			name:     "invalid username",
			body:     `{"username":"in","email":"a@b.com","password":"Password1"}`,
			queries:  &signupFakeQueries{},
			sender:   &fakeSender{},
			wantCode: http.StatusBadRequest,
			check: func(t *testing.T, w *httptest.ResponseRecorder, _ *signupFakeQueries, _ *fakeSender) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Invalid username format" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
			},
		},
		{
			name:     "invalid password",
			body:     `{"username":"new","email":"a@b.com","password":"short"}`,
			queries:  &signupFakeQueries{},
			sender:   &fakeSender{},
			wantCode: http.StatusBadRequest,
			check: func(t *testing.T, w *httptest.ResponseRecorder, _ *signupFakeQueries, _ *fakeSender) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Password must be at least 8 characters and include uppercase, lowercase, and number" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
			},
		},
		{
			name:     "user exists",
			body:     `{"username":"existing","email":"a@b.com","password":"Password1"}`,
			queries:  &signupFakeQueries{userByUsername: sqlc.User{ID: 1}, userErr: nil},
			sender:   &fakeSender{},
			wantCode: http.StatusBadRequest,
			check: func(t *testing.T, w *httptest.ResponseRecorder, _ *signupFakeQueries, _ *fakeSender) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Username already taken" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
			},
		},
		{
			name:     "email exists",
			body:     `{"username":"new","email":"a@b.com","password":"Password1"}`,
			queries:  &signupFakeQueries{userErr: sql.ErrNoRows, userByEmail: sqlc.User{ID: 1}, emailErr: nil},
			sender:   &fakeSender{},
			wantCode: http.StatusBadRequest,
			check: func(t *testing.T, w *httptest.ResponseRecorder, _ *signupFakeQueries, _ *fakeSender) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Email already taken" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
			},
		},
		{
			name:     "db error username",
			body:     `{"username":"new","email":"a@b.com","password":"Password1"}`,
			queries:  &signupFakeQueries{userErr: fmt.Errorf("db error")},
			sender:   &fakeSender{},
			wantCode: http.StatusInternalServerError,
			check: func(t *testing.T, w *httptest.ResponseRecorder, _ *signupFakeQueries, _ *fakeSender) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Failed to check username" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
			},
		},
		{
			name:     "db error email",
			body:     `{"username":"new","email":"a@b.com","password":"Password1"}`,
			queries:  &signupFakeQueries{userErr: sql.ErrNoRows, emailErr: fmt.Errorf("db error")},
			sender:   &fakeSender{},
			wantCode: http.StatusInternalServerError,
			check: func(t *testing.T, w *httptest.ResponseRecorder, _ *signupFakeQueries, _ *fakeSender) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Failed to check email" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
			},
		},
		{
			name:     "create user error",
			body:     `{"username":"new","email":"a@b.com","password":"Password1"}`,
			queries:  &signupFakeQueries{userErr: sql.ErrNoRows, emailErr: sql.ErrNoRows, createErr: fmt.Errorf("db error")},
			sender:   &fakeSender{},
			wantCode: http.StatusInternalServerError,
			check: func(t *testing.T, w *httptest.ResponseRecorder, _ *signupFakeQueries, _ *fakeSender) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Failed to create user" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
			},
		},
		{
			name:     "send error",
			body:     `{"username":"new","email":"a@b.com","password":"Password1"}`,
			queries:  &signupFakeQueries{userErr: sql.ErrNoRows, emailErr: sql.ErrNoRows},
			sender:   &fakeSender{err: fmt.Errorf("send fail")},
			wantCode: http.StatusInternalServerError,
			check: func(t *testing.T, w *httptest.ResponseRecorder, _ *signupFakeQueries, _ *fakeSender) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Failed to send verification email" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
			},
		},
		{
			name:     "add balance error",
			body:     `{"username":"new","email":"a@b.com","password":"Password1"}`,
			queries:  &signupFakeQueries{userErr: sql.ErrNoRows, emailErr: sql.ErrNoRows, addBalanceErr: fmt.Errorf("db error")},
			sender:   &fakeSender{},
			wantCode: http.StatusInternalServerError,
			check: func(t *testing.T, w *httptest.ResponseRecorder, q *signupFakeQueries, s *fakeSender) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Failed to add signup bonus" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
				if q.addBalanceArg.ID != 1 || q.addBalanceArg.Balance != 1000 {
					t.Fatalf("unexpected AddUserBalance params: %+v", q.addBalanceArg)
				}
			},
		},
		{
			name:     "transaction error",
			body:     `{"username":"new","email":"a@b.com","password":"Password1"}`,
			queries:  &signupFakeQueries{userErr: sql.ErrNoRows, emailErr: sql.ErrNoRows, createTxnErr: fmt.Errorf("db error")},
			sender:   &fakeSender{},
			wantCode: http.StatusInternalServerError,
			check: func(t *testing.T, w *httptest.ResponseRecorder, q *signupFakeQueries, s *fakeSender) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Failed to record signup bonus" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
				if q.addBalanceArg.ID != 1 || q.addBalanceArg.Balance != 1000 {
					t.Fatalf("unexpected AddUserBalance params: %+v", q.addBalanceArg)
				}
				if q.createTxnArg.UserID != 1 || q.createTxnArg.Amount != 1000 || q.createTxnArg.Type != routes.TransactionTypeSignupBonus {
					t.Fatalf("unexpected CreateTransaction params: %+v", q.createTxnArg)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			c, w := makeRequest(http.MethodPost, "/signup", tt.body)
			routes.Signup(c, tt.queries, tt.sender, "http://localhost:8080", "https://example.com/logo.png")
			if w.Code != tt.wantCode {
				t.Fatalf("expected status %d, got %d", tt.wantCode, w.Code)
			}
			tt.check(t, w, tt.queries, tt.sender)
		})
	}
}
