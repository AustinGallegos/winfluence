package routes

import (
	"context"
	"net/http"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"

	"github.com/gin-gonic/gin"
)

type topSportWinsQuerier interface {
	ListTopSportWins(ctx context.Context, arg sqlc.ListTopSportWinsParams) ([]sqlc.ListTopSportWinsRow, error)
	GetSession(ctx context.Context, token string) (sqlc.Session, error)
	GetUserSportWinRank(ctx context.Context, arg sqlc.GetUserSportWinRankParams) (int64, error)
	GetUserSportWins(ctx context.Context, arg sqlc.GetUserSportWinsParams) (int64, error)
}

func TopSportWins(c *gin.Context, q topSportWinsQuerier) {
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
	leaders, err := q.ListTopSportWins(ctx, sqlc.ListTopSportWinsParams{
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

	out := make([]winLeader, len(leaders))
	for i, l := range leaders {
		out[i] = winLeader{Username: l.Username, Wins: l.Wins}
	}

	resp := gin.H{"leaders": out, "hasMore": hasMore}

	if token, err := c.Cookie("session_token"); err == nil {
		session, err := q.GetSession(ctx, auth.HashToken(token))
		if err == nil {
			params := sqlc.GetUserSportWinRankParams{Sport: sport, UserID: session.UserID}
			if rank, err := q.GetUserSportWinRank(ctx, params); err == nil {
				if wins, err := q.GetUserSportWins(ctx, sqlc.GetUserSportWinsParams{Sport: sport, UserID: session.UserID}); err == nil {
					resp["yourRank"] = rank
					resp["yourWins"] = wins
				}
			}
		}
	}

	c.JSON(http.StatusOK, resp)
}
