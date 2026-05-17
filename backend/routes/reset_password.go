package routes

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type resetPasswordQuerier interface {
	GetPasswordResetToken(ctx context.Context, tokenHash string) (sqlc.PasswordResetToken, error)
	MarkPasswordResetTokenUsed(ctx context.Context, id int32) error
	UpdateUserPassword(ctx context.Context, arg sqlc.UpdateUserPasswordParams) error
	DeleteSessionsByUser(ctx context.Context, userID int32) error
}

var errInvalidResetToken = errors.New("invalid or expired reset token")

func loadValidResetToken(ctx context.Context, queries resetPasswordQuerier, token string) (sqlc.PasswordResetToken, error) {
	hashed := auth.HashToken(token)
	record, err := queries.GetPasswordResetToken(ctx, hashed)
	if err != nil {
		if err == sql.ErrNoRows {
			return sqlc.PasswordResetToken{}, errInvalidResetToken
		}
		return sqlc.PasswordResetToken{}, err
	}

	if record.Used || record.ExpiresAt.Before(time.Now()) {
		return sqlc.PasswordResetToken{}, errInvalidResetToken
	}

	return record, nil
}

func ResetPassword(c *gin.Context, queries resetPasswordQuerier) {
	var req struct {
		Token    string `json:"token" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	if !bindJSON(c, &req) {
		return
	}

	token := strings.TrimSpace(req.Token)
	if token == "" {
		respondError(c, http.StatusBadRequest, "Invalid or expired reset token")
		return
	}

	if !validatePassword(c, req.Password) {
		return
	}

	ctx := c.Request.Context()
	record, err := loadValidResetToken(ctx, queries, token)
	if err != nil {
		if errors.Is(err, errInvalidResetToken) {
			respondError(c, http.StatusBadRequest, "Invalid or expired reset token")
			return
		}
		respondError(c, http.StatusInternalServerError, "Failed to verify reset token")
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to update password")
		return
	}

	if err := queries.UpdateUserPassword(ctx, sqlc.UpdateUserPasswordParams{ID: record.UserID, Password: string(hashedPassword)}); err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to update password")
		return
	}

	if err := queries.MarkPasswordResetTokenUsed(ctx, record.ID); err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to update password")
		return
	}

	if err := queries.DeleteSessionsByUser(ctx, record.UserID); err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to update password")
		return
	}

	respondMessage(c, http.StatusOK, "Password updated")
}

func VerifyResetToken(c *gin.Context, queries resetPasswordQuerier) {
	token := strings.TrimSpace(c.Query("token"))
	if token == "" {
		respondError(c, http.StatusBadRequest, "Invalid or expired reset token")
		return
	}

	ctx := c.Request.Context()
	if _, err := loadValidResetToken(ctx, queries, token); err != nil {
		if errors.Is(err, errInvalidResetToken) {
			respondError(c, http.StatusBadRequest, "Invalid or expired reset token")
			return
		}
		respondError(c, http.StatusInternalServerError, "Failed to verify reset token")
		return
	}

	respondMessage(c, http.StatusOK, "Token is valid")
}
