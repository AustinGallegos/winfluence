package routes

import (
	"context"
	"database/sql"
	"net/http"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"

	"github.com/gin-gonic/gin"
)

type changeUsernameQuerier interface {
	GetSession(ctx context.Context, token string) (sqlc.Session, error)
	GetUserByUsername(ctx context.Context, username string) (sqlc.User, error)
	UpdateUsername(ctx context.Context, arg sqlc.UpdateUsernameParams) error
}

func ChangeUsername(c *gin.Context, queries changeUsernameQuerier) {
	token, err := c.Cookie("session_token")
	if err != nil {
		respondError(c, http.StatusUnauthorized, "No session")
		return
	}

	var req struct {
		Username string `json:"username" binding:"required"`
	}
	if !bindJSON(c, &req) {
		return
	}

	if !validateUsername(c, req.Username) {
		return
	}

	ctx := c.Request.Context()
	hashed := auth.HashToken(token)
	session, err := queries.GetSession(ctx, hashed)
	if err != nil {
		respondError(c, http.StatusUnauthorized, "Invalid session")
		return
	}

	if _, err := queries.GetUserByUsername(ctx, req.Username); err == nil {
		respondError(c, http.StatusBadRequest, "Username already taken")
		return
	} else if err != sql.ErrNoRows {
		respondError(c, http.StatusInternalServerError, "Failed to check username")
		return
	}

	if err := queries.UpdateUsername(ctx, sqlc.UpdateUsernameParams{ID: session.UserID, Username: req.Username}); err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to update username")
		return
	}

	respondMessage(c, http.StatusOK, "Username updated")
}
