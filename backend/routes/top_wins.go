package routes

import (
	"context"
	"net/http"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"

	"github.com/gin-gonic/gin"
)

type topWinsQuerier interface {
	ListTopWins(ctx context.Context, arg sqlc.ListTopWinsParams) ([]sqlc.ListTopWinsRow, error)
	GetSession(ctx context.Context, token string) (sqlc.Session, error)
	GetUserWinRank(ctx context.Context, userID int32) (int64, error)
	GetUserWins(ctx context.Context, userID int32) (int64, error)
}

type winLeader struct {
	Username string `json:"username"`
	Wins     int64  `json:"wins"`
}

func TopWins(c *gin.Context, q topWinsQuerier) {
	ctx := c.Request.Context()
	pagination, ok := parsePagination(c)
	if !ok {
		return
	}

	limit := pagination.limit
	leaders, err := q.ListTopWins(ctx, sqlc.ListTopWinsParams{
		Limit:  limit + 1,
		Offset: pagination.offset,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch leaderboard"})
		return
	}

	hasMore := false
	if len(leaders) > int(limit) {
		hasMore = true
		leaders = leaders[:limit]
	}

	out := make([]winLeader, len(leaders))
	for i, l := range leaders {
		out[i] = winLeader{Username: l.Username, Wins: l.Wins}
	}

	resp := gin.H{"leaders": out, "hasMore": hasMore}

	if token, err := c.Cookie("session_token"); err == nil {
		session, err := q.GetSession(ctx, auth.HashToken(token))
		if err == nil {
			if rank, err := q.GetUserWinRank(ctx, session.UserID); err == nil {
				if wins, err := q.GetUserWins(ctx, session.UserID); err == nil {
					resp["yourRank"] = rank
					resp["yourWins"] = wins
				}
			}
		}
	}

	c.JSON(http.StatusOK, resp)
}
