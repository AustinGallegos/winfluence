package routes

import (
	"context"
	"database/sql"
	"net/http"
	"strconv"
	"time"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"

	"github.com/gin-gonic/gin"
)

type ledgerQuerier interface {
	GetSession(ctx context.Context, token string) (sqlc.Session, error)
	ListTransactionsByUser(ctx context.Context, arg sqlc.ListTransactionsByUserParams) ([]sqlc.Transaction, error)
}

func Ledger(c *gin.Context, queries ledgerQuerier) {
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

	offset := int32(0)
	if o := c.Query("offset"); o != "" {
		if val, err := strconv.ParseInt(o, 10, 32); err == nil && val >= 0 {
			offset = int32(val)
		}
	}

	txs, err := queries.ListTransactionsByUser(ctx, sqlc.ListTransactionsByUserParams{
		UserID: session.UserID,
		Offset: offset,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch ledger"})
		return
	}

	type txResp struct {
		ID        int32         `json:"id"`
		Amount    int64         `json:"amount"`
		Type      string        `json:"type"`
		EventID   sql.NullInt32 `json:"event_id"`
		BetID     sql.NullInt32 `json:"bet_id"`
		CreatedAt time.Time     `json:"created_at"`
	}
	resp := make([]txResp, len(txs))
	for i, t := range txs {
		resp[i] = txResp{
			ID:        t.ID,
			Amount:    t.Amount,
			Type:      t.Type,
			EventID:   t.EventID,
			BetID:     t.BetID,
			CreatedAt: t.CreatedAt,
		}
	}

	c.JSON(http.StatusOK, gin.H{"transactions": resp})
}
