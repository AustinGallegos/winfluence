package routes

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
	"github.com/AustinGallegos/Parimutuel/backend/email"

	"github.com/gin-gonic/gin"
)

const passwordResetTokenTTL = time.Hour

var generateResetToken = func() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

type forgotPasswordQuerier interface {
	GetUserByEmail(ctx context.Context, email string) (sqlc.User, error)
	InvalidatePasswordResetTokensForUser(ctx context.Context, userID int32) error
	CreatePasswordResetToken(ctx context.Context, arg sqlc.CreatePasswordResetTokenParams) (sqlc.PasswordResetToken, error)
}

func ForgotPassword(c *gin.Context, queries forgotPasswordQuerier, sender email.Sender, frontendURL, logoURL string) {
	var req struct {
		Email string `json:"email" binding:"required"`
	}

	if !bindJSON(c, &req) {
		return
	}

	emailAddress := strings.TrimSpace(req.Email)
	if emailAddress == "" {
		respondError(c, http.StatusBadRequest, "Please provide your email.")
		return
	}

	if !validateEmail(c, emailAddress) {
		return
	}

	ctx := c.Request.Context()

	user, err := queries.GetUserByEmail(ctx, emailAddress)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			respondMessage(c, http.StatusOK, "If an account exists for the provided email then you'll receive a message with steps to reset your password.")
			return
		}
		respondError(c, http.StatusInternalServerError, "Failed to look up account")
		return
	}

	if user.Email == "" {
		respondMessage(c, http.StatusOK, "If an account exists for the provided details, you'll receive an email with steps to reset your password.")
		return
	}

	if !user.IsVerified {
		respondMessage(c, http.StatusOK, "If an account exists for the provided details, you'll receive an email with steps to reset your password.")
		return
	}

	if err := queries.InvalidatePasswordResetTokensForUser(ctx, user.ID); err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to create reset token")
		return
	}

	token, err := generateResetToken()
	if err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to create reset token")
		return
	}

	hashed := auth.HashToken(token)
	expiresAt := time.Now().Add(passwordResetTokenTTL)
	if _, err := queries.CreatePasswordResetToken(ctx, sqlc.CreatePasswordResetTokenParams{UserID: user.ID, TokenHash: hashed, ExpiresAt: expiresAt}); err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to create reset token")
		return
	}

	if sender != nil {
		base := strings.TrimRight(frontendURL, "/")
		if base == "" {
			base = "/"
		}
		link := fmt.Sprintf("%s/reset-password?token=%s", base, token)
		body, err := email.RenderForgotPassword(email.ForgotPasswordTemplateData{
			Logo:    logoURL,
			Minutes: int(passwordResetTokenTTL.Minutes()),
			Link:    link,
		})
		if err != nil {
			respondError(c, http.StatusInternalServerError, "Failed to render reset email")
			return
		}
		if err := sender.Send(user.Email, "Password Reset Request", body); err != nil {
			respondError(c, http.StatusInternalServerError, "Failed to send reset email")
			return
		}
	}

	respondMessage(c, http.StatusOK, "If an account exists for the provided details, you'll receive an email with steps to reset your password.")
}
