package routes_test

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
	"github.com/AustinGallegos/Parimutuel/backend/routes"

	"golang.org/x/crypto/bcrypt"
)

type resetPasswordFakeQueries struct {
	token         sqlc.PasswordResetToken
	tokenErr      error
	updateArgs    sqlc.UpdateUserPasswordParams
	updateErr     error
	markErr       error
	deleteErr     error
	markedID      int32
	deletedUserID int32
}

func (f *resetPasswordFakeQueries) GetPasswordResetToken(ctx context.Context, tokenHash string) (sqlc.PasswordResetToken, error) {
	if f.token.TokenHash != tokenHash {
		return sqlc.PasswordResetToken{}, sql.ErrNoRows
	}
	return f.token, f.tokenErr
}

func (f *resetPasswordFakeQueries) MarkPasswordResetTokenUsed(ctx context.Context, id int32) error {
	f.markedID = id
	return f.markErr
}

func (f *resetPasswordFakeQueries) UpdateUserPassword(ctx context.Context, arg sqlc.UpdateUserPasswordParams) error {
	f.updateArgs = arg
	return f.updateErr
}

func (f *resetPasswordFakeQueries) DeleteSessionsByUser(ctx context.Context, userID int32) error {
	f.deletedUserID = userID
	return f.deleteErr
}

func TestResetPassword(t *testing.T) {
	t.Parallel()

	validToken := "validtoken"
	tokenHash := auth.HashToken(validToken)
	queries := &resetPasswordFakeQueries{
		token: sqlc.PasswordResetToken{ID: 2, UserID: 1, TokenHash: tokenHash, ExpiresAt: time.Now().Add(time.Hour)},
	}

	body := `{"token":"` + validToken + `","password":"Password1"}`
	c, w := makeRequest(http.MethodPost, "/reset-password", body)
	routes.ResetPassword(c, queries)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	if queries.updateArgs.ID != 1 {
		t.Fatalf("expected password update for user 1")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(queries.updateArgs.Password), []byte("Password1")); err != nil {
		t.Fatalf("stored password hash invalid: %v", err)
	}
	if queries.markedID != 2 {
		t.Fatalf("expected token marked used")
	}
	if queries.deletedUserID != 1 {
		t.Fatalf("expected user sessions revoked")
	}

	c2, w2 := makeRequest(http.MethodPost, "/reset-password", `{"token":"","password":"Password1"}`)
	routes.ResetPassword(c2, queries)
	if w2.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for empty token, got %d", w2.Code)
	}

	c3, w3 := makeRequest(http.MethodPost, "/reset-password", `{"token":"`+validToken+`","password":"short"}`)
	routes.ResetPassword(c3, queries)
	if w3.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for weak password, got %d", w3.Code)
	}

	missingQueries := &resetPasswordFakeQueries{token: sqlc.PasswordResetToken{TokenHash: tokenHash, ExpiresAt: time.Now().Add(time.Hour)}}
	c4, w4 := makeRequest(http.MethodPost, "/reset-password", `{"token":"wrong","password":"Password1"}`)
	routes.ResetPassword(c4, missingQueries)
	if w4.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing token, got %d", w4.Code)
	}

	expiredQueries := &resetPasswordFakeQueries{token: sqlc.PasswordResetToken{TokenHash: tokenHash, ExpiresAt: time.Now().Add(-time.Minute)}}
	c5, w5 := makeRequest(http.MethodPost, "/reset-password", body)
	routes.ResetPassword(c5, expiredQueries)
	if w5.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for expired token, got %d", w5.Code)
	}

	usedQueries := &resetPasswordFakeQueries{token: sqlc.PasswordResetToken{TokenHash: tokenHash, ExpiresAt: time.Now().Add(time.Hour), Used: true}}
	c6, w6 := makeRequest(http.MethodPost, "/reset-password", body)
	routes.ResetPassword(c6, usedQueries)
	if w6.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for used token, got %d", w6.Code)
	}

	updateFail := &resetPasswordFakeQueries{token: queries.token, updateErr: fmt.Errorf("db error")}
	c7, w7 := makeRequest(http.MethodPost, "/reset-password", body)
	routes.ResetPassword(c7, updateFail)
	if w7.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 for update failure, got %d", w7.Code)
	}

	markFail := &resetPasswordFakeQueries{token: queries.token, markErr: fmt.Errorf("db error")}
	c8, w8 := makeRequest(http.MethodPost, "/reset-password", body)
	routes.ResetPassword(c8, markFail)
	if w8.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 for mark failure, got %d", w8.Code)
	}

	deleteFail := &resetPasswordFakeQueries{token: queries.token, deleteErr: fmt.Errorf("db error")}
	c9, w9 := makeRequest(http.MethodPost, "/reset-password", body)
	routes.ResetPassword(c9, deleteFail)
	if w9.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 for delete failure, got %d", w9.Code)
	}
}

func TestVerifyResetToken(t *testing.T) {
	t.Parallel()

	validToken := "checktoken"
	tokenHash := auth.HashToken(validToken)
	queries := &resetPasswordFakeQueries{token: sqlc.PasswordResetToken{TokenHash: tokenHash, ExpiresAt: time.Now().Add(time.Hour)}}

	c, w := makeRequest(http.MethodGet, "/reset-password?token="+validToken, "")
	routes.VerifyResetToken(c, queries)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid token, got %d", w.Code)
	}

	c2, w2 := makeRequest(http.MethodGet, "/reset-password", "")
	routes.VerifyResetToken(c2, queries)
	if w2.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when token missing, got %d", w2.Code)
	}

	c3, w3 := makeRequest(http.MethodGet, "/reset-password?token=wrong", "")
	routes.VerifyResetToken(c3, queries)
	if w3.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid token, got %d", w3.Code)
	}

	expiredQueries := &resetPasswordFakeQueries{token: sqlc.PasswordResetToken{TokenHash: tokenHash, ExpiresAt: time.Now().Add(-time.Minute)}}
	c4, w4 := makeRequest(http.MethodGet, "/reset-password?token="+validToken, "")
	routes.VerifyResetToken(c4, expiredQueries)
	if w4.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for expired token, got %d", w4.Code)
	}
}
