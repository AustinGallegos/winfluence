package routes

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
	"github.com/AustinGallegos/Parimutuel/backend/email"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

const signupBonusAmount int64 = 1000

type signupQuerier interface {
	GetUserByUsername(ctx context.Context, username string) (sqlc.User, error)
	GetUserByEmail(ctx context.Context, email string) (sqlc.User, error)
	CreateUser(ctx context.Context, arg sqlc.CreateUserParams) (sqlc.User, error)
	CreateVerificationToken(ctx context.Context, arg sqlc.CreateVerificationTokenParams) error
	CreditUserBalance(ctx context.Context, arg sqlc.CreditUserBalanceParams) (sqlc.User, error)
	CreateTransaction(ctx context.Context, arg sqlc.CreateTransactionParams) (sqlc.Transaction, error)
}

func Signup(c *gin.Context, queries signupQuerier, sender email.Sender, baseURL, logoURL string) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Email    string `json:"email" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	if !bindJSON(c, &req) {
		return
	}

	if !validateUsername(c, req.Username) {
		return
	}

	if !validateEmail(c, req.Email) {
		return
	}

	if !validatePassword(c, req.Password) {
		return
	}

	ctx := c.Request.Context()

	if _, err := queries.GetUserByUsername(ctx, req.Username); err == nil {
		respondError(c, http.StatusBadRequest, "Username already taken")
		return
	} else if err != sql.ErrNoRows {
		respondError(c, http.StatusInternalServerError, "Failed to check username")
		return
	}

	if _, err := queries.GetUserByEmail(ctx, req.Email); err == nil {
		respondError(c, http.StatusBadRequest, "Email already taken")
		return
	} else if err != sql.ErrNoRows {
		respondError(c, http.StatusInternalServerError, "Failed to check email")
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to secure password")
		return
	}

	user, err := queries.CreateUser(ctx, sqlc.CreateUserParams{
		Username:   req.Username,
		Email:      req.Email,
		Password:   string(hashedPassword),
		IsAdmin:    false,
		IsVerified: false,
	})
	if err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to create user")
		return
	}

	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to generate token")
		return
	}
	token := hex.EncodeToString(tokenBytes)
	hashed := auth.HashToken(token)

	if err := queries.CreateVerificationToken(ctx, sqlc.CreateVerificationTokenParams{Token: hashed, UserID: user.ID}); err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to store token")
		return
	}

	base := strings.TrimRight(baseURL, "/")
	if base == "" {
		base = "/"
	}
	link := fmt.Sprintf("%s/verify?token=%s", base, token)
	body, err := email.RenderSignupVerification(email.SignupVerificationTemplateData{
		Logo: logoURL,
		Link: link,
	})
	if err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to render verification email")
		return
	}
	if err := sender.Send(user.Email, "Verify your Account", body); err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to send verification email")
		return
	}

	if _, err := queries.CreditUserBalance(ctx, sqlc.CreditUserBalanceParams{ID: user.ID, Balance: signupBonusAmount}); err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to add signup bonus")
		return
	}

	if _, err := queries.CreateTransaction(ctx, sqlc.CreateTransactionParams{UserID: user.ID, Amount: signupBonusAmount, Type: TransactionTypeSignupBonus}); err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to record signup bonus")
		return
	}

	respondMessage(c, http.StatusOK, "Signup successful, please verify your email")
}
