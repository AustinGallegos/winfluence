package routes

import (
	"context"
	"net/http"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type changePasswordQuerier interface {
	GetSession(ctx context.Context, token string) (sqlc.Session, error)
	GetUser(ctx context.Context, id int32) (sqlc.User, error)
	UpdateUserPassword(ctx context.Context, arg sqlc.UpdateUserPasswordParams) error
	DeleteSession(ctx context.Context, token string) error
}

func ChangePassword(c *gin.Context, queries changePasswordQuerier, cookieCfg CookieConfig) {
	token, err := c.Cookie("session_token")
	if err != nil {
		respondError(c, http.StatusUnauthorized, "No session")
		return
	}

	var req struct {
		OldPassword string `json:"old_password" binding:"required"`
		NewPassword string `json:"new_password" binding:"required"`
	}
	if !bindJSON(c, &req) {
		return
	}

	if !validatePassword(c, req.NewPassword) {
		return
	}

	ctx := c.Request.Context()
	hashedToken := auth.HashToken(token)
	session, err := queries.GetSession(ctx, hashedToken)
	if err != nil {
		respondError(c, http.StatusUnauthorized, "Invalid session")
		return
	}

	user, err := queries.GetUser(ctx, session.UserID)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "User not found")
		return
	}

	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.OldPassword)) != nil {
		respondError(c, http.StatusUnauthorized, "Incorrect current password")
		return
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to hash password")
		return
	}

	if err := queries.UpdateUserPassword(ctx, sqlc.UpdateUserPasswordParams{ID: user.ID, Password: string(hashed)}); err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to update password")
		return
	}

	if err := queries.DeleteSession(ctx, hashedToken); err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to delete session")
		return
	}

	writeCookie(c, "session_token", "", -1, true, cookieCfg)
	writeCookie(c, "csrf_token", "", -1, false, cookieCfg)

	respondMessage(c, http.StatusOK, "Password updated")
}
