package routes

import (
	"context"
	"net/http"
	"time"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"

	"github.com/gin-gonic/gin"
)

const (
	rewardAmount int64 = 100
	rewardLimit        = 3
	rewardWindow       = 8 * time.Hour
)

type rewardQuerier interface {
	GetSession(ctx context.Context, token string) (sqlc.Session, error)
	CountRecentRewardTransactions(ctx context.Context, userID int32) (int64, error)
	FirstRecentRewardTransaction(ctx context.Context, userID int32) (time.Time, error)
	CreditUserBalance(ctx context.Context, arg sqlc.CreditUserBalanceParams) (sqlc.User, error)
	CreateTransaction(ctx context.Context, arg sqlc.CreateTransactionParams) (sqlc.Transaction, error)
}

type rewardStatusQuerier interface {
	GetSession(ctx context.Context, token string) (sqlc.Session, error)
	CountRecentRewardTransactions(ctx context.Context, userID int32) (int64, error)
	FirstRecentRewardTransaction(ctx context.Context, userID int32) (time.Time, error)
}

func Reward(c *gin.Context, queries rewardQuerier) {
	token, err := c.Cookie("session_token")
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid session"})
		return
	}

	ctx := c.Request.Context()
	session, err := queries.GetSession(ctx, auth.HashToken(token))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid session"})
		return
	}

	count, err := queries.CountRecentRewardTransactions(ctx, session.UserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check rewards"})
		return
	}
	if count >= 3 {
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "Reward already claimed 3 times in the last 8 hours"})
		return
	}

	user, err := queries.CreditUserBalance(ctx, sqlc.CreditUserBalanceParams{ID: session.UserID, Balance: rewardAmount})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update balance"})
		return
	}

	if _, err := queries.CreateTransaction(ctx, sqlc.CreateTransactionParams{UserID: session.UserID, Amount: rewardAmount, Type: TransactionTypeAdReward}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to record transaction"})
		return
	}

	remaining := rewardLimit - int(count) - 1
	resp := gin.H{"balance": user.Balance, "remaining": remaining}
	if remaining <= 0 {
		ts, err := queries.FirstRecentRewardTransaction(ctx, session.UserID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check rewards"})
			return
		}
		resp["next"] = ts.Add(rewardWindow).Format(time.RFC3339)
	}

	c.JSON(http.StatusOK, resp)
}

func RewardStatus(c *gin.Context, queries rewardStatusQuerier) {
	token, err := c.Cookie("session_token")
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid session"})
		return
	}

	ctx := c.Request.Context()
	session, err := queries.GetSession(ctx, auth.HashToken(token))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid session"})
		return
	}

	count, err := queries.CountRecentRewardTransactions(ctx, session.UserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check rewards"})
		return
	}

	remaining := rewardLimit - int(count)
	resp := gin.H{"remaining": remaining}
	if remaining <= 0 {
		ts, err := queries.FirstRecentRewardTransaction(ctx, session.UserID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check rewards"})
			return
		}
		resp["next"] = ts.Add(rewardWindow).Format(time.RFC3339)
	}

	c.JSON(http.StatusOK, resp)
}
