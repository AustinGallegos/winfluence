package routes

import (
	"context"
	"net/http"
	"strings"

	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type loginQuerier interface {
	GetUserByUsername(ctx context.Context, username string) (sqlc.User, error)
	GetUserByEmail(ctx context.Context, email string) (sqlc.User, error)
	sessionCreator
}

func Login(c *gin.Context, queries loginQuerier, cookieCfg CookieConfig) {
	var req struct {
		Identifier string `json:"identifier" binding:"required"`
		Password   string `json:"password" binding:"required"`
	}

	if !bindJSON(c, &req) {
		return
	}

	ctx := c.Request.Context()

	identifier := strings.TrimSpace(req.Identifier)

	var (
		user sqlc.User
		err  error
	)

	if strings.Contains(identifier, "@") {
		user, err = queries.GetUserByEmail(ctx, identifier)
	} else {
		user, err = queries.GetUserByUsername(ctx, identifier)
	}

	if err != nil {
		if strings.Contains(identifier, "@") {
			user, err = queries.GetUserByUsername(ctx, identifier)
		} else {
			user, err = queries.GetUserByEmail(ctx, identifier)
		}
	}

	if err != nil || bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)) != nil {
		respondError(c, http.StatusUnauthorized, "Invalid credentials")
		return
	}
	if !user.IsVerified {
		respondError(c, http.StatusUnauthorized, "Email not verified")
		return
	}

	if err := CreateSessionAndCookies(ctx, c, user.ID, queries, cookieCfg); err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to create session")
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"username": user.Username,
		"email":    user.Email,
		"balance":  user.Balance,
		"isAdmin":  user.IsAdmin,
	})
}
