package routes_test

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
	"github.com/AustinGallegos/Parimutuel/backend/routes"
)

type forgotPasswordFakeQueries struct {
	emailUser     sqlc.User
	emailErr      error
	invalidateID  int32
	invalidateErr error
	createParams  sqlc.CreatePasswordResetTokenParams
	createErr     error
}

func (f *forgotPasswordFakeQueries) GetUserByEmail(ctx context.Context, email string) (sqlc.User, error) {
	return f.emailUser, f.emailErr
}

func (f *forgotPasswordFakeQueries) InvalidatePasswordResetTokensForUser(ctx context.Context, userID int32) error {
	f.invalidateID = userID
	return f.invalidateErr
}

func (f *forgotPasswordFakeQueries) CreatePasswordResetToken(ctx context.Context, arg sqlc.CreatePasswordResetTokenParams) (sqlc.PasswordResetToken, error) {
	f.createParams = arg
	return sqlc.PasswordResetToken{ID: 1, UserID: arg.UserID, TokenHash: arg.TokenHash, ExpiresAt: arg.ExpiresAt}, f.createErr
}

type forgotPasswordFakeSender struct {
	to, subject, body string
	err               error
}

func (f *forgotPasswordFakeSender) Send(to, subject, body string) error {
	f.to = to
	f.subject = subject
	f.body = body
	return f.err
}

func TestForgotPassword(t *testing.T) {
	t.Parallel()

	successQueries := &forgotPasswordFakeQueries{emailUser: sqlc.User{ID: 1, Email: "user@example.com", IsVerified: true}}
	sender := &forgotPasswordFakeSender{}
	c, w := makeRequest(http.MethodPost, "/forgot-password", `{"email":"user@example.com"}`)
	routes.ForgotPassword(c, successQueries, sender, "https://app.winfluence.test", "https://example.com/logo.png")

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var resp map[string]string
	parseResponse(t, w, &resp)
	if resp["message"] == "" {
		t.Fatalf("expected success message")
	}

	if successQueries.invalidateID != 1 {
		t.Fatalf("expected invalidate called for user 1")
	}

	if successQueries.createParams.UserID != 1 {
		t.Fatalf("expected create called for user 1")
	}

	if sender.to != "user@example.com" || sender.subject == "" {
		t.Fatalf("expected email to be sent")
	}

	if !strings.Contains(sender.body, "Choose a New Password") {
		t.Fatalf("expected reset CTA in email body")
	}

	linkPrefix := "https://app.winfluence.test/reset-password?token="
	idx := strings.Index(sender.body, linkPrefix)
	if idx == -1 {
		t.Fatalf("reset link not found in email: %s", sender.body)
	}

	start := idx + len(linkPrefix)
	remaining := sender.body[start:]
	end := len(remaining)
	for i, r := range remaining {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') && (r < 'A' || r > 'F') {
			end = i
			break
		}
	}
	token := strings.TrimSpace(remaining[:end])

	if token == "" {
		t.Fatalf("extracted token is empty")
	}

	if successQueries.createParams.TokenHash != auth.HashToken(token) {
		t.Fatalf("token hash does not match extracted token")
	}

	if d := time.Until(successQueries.createParams.ExpiresAt); d < 59*time.Minute || d > 61*time.Minute {
		t.Fatalf("unexpected expiry duration: %v", d)
	}

	// Unverified users should not receive reset emails.
	unverifiedQueries := &forgotPasswordFakeQueries{emailUser: sqlc.User{ID: 2, Email: "new@example.com", IsVerified: false}}
	unverifiedSender := &forgotPasswordFakeSender{}
	c6, w6 := makeRequest(http.MethodPost, "/forgot-password", `{"email":"new@example.com"}`)
	routes.ForgotPassword(c6, unverifiedQueries, unverifiedSender, "https://app.winfluence.test", "https://example.com/logo.png")

	if w6.Code != http.StatusOK {
		t.Fatalf("expected 200 for unverified user, got %d", w6.Code)
	}

	if unverifiedQueries.invalidateID != 0 {
		t.Fatalf("did not expect invalidate for unverified user")
	}

	if unverifiedQueries.createParams.UserID != 0 {
		t.Fatalf("did not expect reset token for unverified user")
	}

	if unverifiedSender.to != "" || unverifiedSender.subject != "" || unverifiedSender.body != "" {
		t.Fatalf("did not expect email for unverified user")
	}

	// User not found should still return 200 and not attempt to create tokens.
	missingQueries := &forgotPasswordFakeQueries{emailErr: sql.ErrNoRows}
	c2, w2 := makeRequest(http.MethodPost, "/forgot-password", `{"email":"missing@example.com"}`)
	routes.ForgotPassword(c2, missingQueries, sender, "https://app.winfluence.test", "https://example.com/logo.png")

	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200 for missing user, got %d", w2.Code)
	}
	if missingQueries.invalidateID != 0 {
		t.Fatalf("did not expect invalidate for missing user")
	}

	c3, w3 := makeRequest(http.MethodPost, "/forgot-password", `{"email":""}`)
	routes.ForgotPassword(c3, &forgotPasswordFakeQueries{}, sender, "https://app.winfluence.test", "https://example.com/logo.png")
	if w3.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for empty identifier, got %d", w3.Code)
	}

	errorQueries := &forgotPasswordFakeQueries{emailErr: fmt.Errorf("db failure")}
	c4, w4 := makeRequest(http.MethodPost, "/forgot-password", `{"email":"user@example.com"}`)
	routes.ForgotPassword(c4, errorQueries, sender, "https://app.winfluence.test", "https://example.com/logo.png")
	if w4.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 for db error, got %d", w4.Code)
	}

	failureSender := &forgotPasswordFakeSender{err: fmt.Errorf("smtp failure")}
	c5, w5 := makeRequest(http.MethodPost, "/forgot-password", `{"email":"user@example.com"}`)
	routes.ForgotPassword(c5, successQueries, failureSender, "https://app.winfluence.test", "https://example.com/logo.png")
	if w5.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 when email send fails, got %d", w5.Code)
	}
}
