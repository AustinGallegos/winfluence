package routes

import (
	"context"
	"net/http"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"

	"github.com/gin-gonic/gin"
)

type activeBetEventsQuerier interface {
	GetSession(ctx context.Context, token string) (sqlc.Session, error)
	ListEventsWithUserActiveBets(ctx context.Context, userID int32) ([]sqlc.Event, error)
	ListActiveEventPoolTotals(ctx context.Context, eventID int32) ([]sqlc.ListActiveEventPoolTotalsRow, error)
}

func ActiveBetEvents(c *gin.Context, queries activeBetEventsQuerier) {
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

	events, err := queries.ListEventsWithUserActiveBets(ctx, session.UserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch events"})
		return
	}

	res := make([]gin.H, 0, len(events))
	for _, e := range events {
		totals, err := queries.ListActiveEventPoolTotals(ctx, e.ID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch event pools"})
			return
		}
		amounts := make(map[string]int64, len(totals))
		for _, t := range totals {
			amounts[t.Side] = t.Amount
		}
		sideA := e.SideA
		sideB := e.SideB
		if sideA == "" && len(totals) > 0 {
			sideA = totals[0].Side
		}
		if sideB == "" && len(totals) > 1 {
			sideB = totals[1].Side
		}
		pools := make([]gin.H, 0, 2)
		if sideA != "" {
			pools = append(pools, gin.H{"side": sideA, "amount": amounts[sideA]})
		}
		if sideB != "" {
			pools = append(pools, gin.H{"side": sideB, "amount": amounts[sideB]})
		}
		desc := ""
		if e.Description.Valid {
			desc = e.Description.String
		}
		var sideAOdds any
		if e.SideAOdds.Valid {
			sideAOdds = e.SideAOdds.Int32
		}
		var sideBOdds any
		if e.SideBOdds.Valid {
			sideBOdds = e.SideBOdds.Int32
		}
		sideAColor := fallbackColor(e.SideAColor, defaultSideAColor)
		sideBColor := fallbackColor(e.SideBColor, defaultSideBColor)
		res = append(res, gin.H{
			"id":          e.ID,
			"event":       e.Name,
			"description": desc,
			"endTime":     e.EndTime.UnixMilli(),
			"sideA":       sideA,
			"sideB":       sideB,
			"sideAColor":  sideAColor,
			"sideBColor":  sideBColor,
			"sideAOdds":   sideAOdds,
			"sideBOdds":   sideBOdds,
			"sport":       e.Sport,
			"pools":       pools,
		})
	}

	c.JSON(http.StatusOK, gin.H{"events": res})
}
