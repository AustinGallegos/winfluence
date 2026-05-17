package routes

import (
	"context"
	"net/http"
	"strings"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"

	"github.com/gin-gonic/gin"
)

type verifyQuerier interface {
	GetVerificationToken(ctx context.Context, token string) (sqlc.VerificationToken, error)
	DeleteVerificationToken(ctx context.Context, token string) error
	MarkUserVerified(ctx context.Context, id int32) error
	sessionCreator
}

func VerifyEmail(c *gin.Context, queries verifyQuerier, homeURL string, cookieCfg CookieConfig) {
	token := c.Query("token")
	if token == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Missing token"})
		return
	}
	ctx := c.Request.Context()
	hashed := auth.HashToken(token)
	vt, err := queries.GetVerificationToken(ctx, hashed)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid or expired token"})
		return
	}
	if err := queries.MarkUserVerified(ctx, vt.UserID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to verify user"})
		return
	}
	if err := queries.DeleteVerificationToken(ctx, hashed); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete verification token"})
		return
	}

	if err := CreateSessionAndCookies(ctx, c, vt.UserID, queries, cookieCfg); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create session"})
		return
	}

	redirectURL := homeURL
	if !strings.HasSuffix(redirectURL, "/") {
		redirectURL += "/"
	}
	c.Redirect(http.StatusSeeOther, redirectURL)
}
