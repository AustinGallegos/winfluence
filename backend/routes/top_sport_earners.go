package routes

import (
	"context"
	"net/http"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"

	"github.com/gin-gonic/gin"
)

type topSportEarnersQuerier interface {
	ListTopSportEarners(ctx context.Context, arg sqlc.ListTopSportEarnersParams) ([]sqlc.ListTopSportEarnersRow, error)
	GetSession(ctx context.Context, token string) (sqlc.Session, error)
	GetUserSportEarningsRank(ctx context.Context, arg sqlc.GetUserSportEarningsRankParams) (int64, error)
	GetUserSportEarnings(ctx context.Context, arg sqlc.GetUserSportEarningsParams) (sqlc.UserSportEarning, error)
}

type sportEarner struct {
	Username string `json:"username"`
	Earnings int64  `json:"earnings"`
}

func TopSportEarners(c *gin.Context, q topSportEarnersQuerier) {
	sport := c.Query("sport")
	if sport == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing sport"})
		return
	}

	ctx := c.Request.Context()
	pagination, ok := parsePagination(c)
	if !ok {
		return
	}

	limit := pagination.limit
	leaders, err := q.ListTopSportEarners(ctx, sqlc.ListTopSportEarnersParams{
		Sport:  sport,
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

	out := make([]sportEarner, len(leaders))
	for i, l := range leaders {
		out[i] = sportEarner{Username: l.Username, Earnings: l.Earnings}
	}

	resp := gin.H{"leaders": out, "hasMore": hasMore}

	if token, err := c.Cookie("session_token"); err == nil {
		session, err := q.GetSession(ctx, auth.HashToken(token))
		if err == nil {
			params := sqlc.GetUserSportEarningsRankParams{UserID: session.UserID, Sport: sport}
			if rank, err := q.GetUserSportEarningsRank(ctx, params); err == nil {
				if earning, err := q.GetUserSportEarnings(ctx, sqlc.GetUserSportEarningsParams{UserID: session.UserID, Sport: sport}); err == nil {
					resp["yourRank"] = rank
					resp["yourEarnings"] = earning.Earnings
				}
			}
		}
	}

	c.JSON(http.StatusOK, resp)
}
