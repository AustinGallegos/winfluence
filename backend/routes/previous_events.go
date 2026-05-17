package routes

import (
	"context"
	"net/http"

	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"

	"github.com/gin-gonic/gin"
)

type previousEventsQuerier interface {
	ListPreviousEvents(ctx context.Context, arg sqlc.ListPreviousEventsParams) ([]sqlc.Event, error)
	ListEventPoolTotals(ctx context.Context, eventID int32) ([]sqlc.ListEventPoolTotalsRow, error)
	ListActiveEventPoolTotals(ctx context.Context, eventID int32) ([]sqlc.ListActiveEventPoolTotalsRow, error)
}

type poolTotal struct {
	Side   string
	Amount int64
}

func PreviousEvents(c *gin.Context, queries previousEventsQuerier) {
	ctx := c.Request.Context()
	sport := c.Query("sport")
	market := c.Query("market")
	pagination, ok := parsePagination(c)
	if !ok {
		return
	}

	limit := pagination.limit
	events, err := queries.ListPreviousEvents(ctx, sqlc.ListPreviousEventsParams{
		Sport:  sport,
		Market: market,
		Limit:  limit + 1,
		Offset: pagination.offset,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch previous events"})
		return
	}

	hasMore := false
	if len(events) > int(limit) {
		hasMore = true
		events = events[:limit]
	}

	res := make([]gin.H, 0, len(events))
	for _, e := range events {
		totals := []poolTotal{}
		if e.Market != "fixed" {
			settledTotals, err := queries.ListEventPoolTotals(ctx, e.ID)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch event pools"})
				return
			}

			totals = make([]poolTotal, 0, len(settledTotals))
			for _, t := range settledTotals {
				totals = append(totals, poolTotal{Side: t.Side, Amount: t.Amount})
			}

			if len(totals) == 0 {
				activeTotals, err := queries.ListActiveEventPoolTotals(ctx, e.ID)
				if err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch event pools"})
					return
				}
				for _, t := range activeTotals {
					totals = append(totals, poolTotal{Side: t.Side, Amount: t.Amount})
				}
			}
		}

		amounts := make(map[string]int64, len(totals))
		for _, t := range totals {
			amounts[t.Side] = t.Amount
		}
		sideAName := e.SideA
		sideBName := e.SideB
		if sideAName == "" && len(totals) > 0 {
			sideAName = totals[0].Side
		}
		if sideBName == "" && len(totals) > 1 {
			sideBName = totals[1].Side
		}
		pools := make([]gin.H, 0, 2)
		if e.Market != "fixed" {
			if sideAName != "" {
				pools = append(pools, gin.H{"side": sideAName, "amount": amounts[sideAName]})
			}
			if sideBName != "" {
				pools = append(pools, gin.H{"side": sideBName, "amount": amounts[sideBName]})
			}
		}

		winner := ""
		if e.Winner.Valid {
			winner = e.Winner.String
		}
		var sideAOdds any
		if e.SideAOdds.Valid {
			sideAOdds = e.SideAOdds.Int32
		}
		var sideBOdds any
		if e.SideBOdds.Valid {
			sideBOdds = e.SideBOdds.Int32
		}
		res = append(res, gin.H{
			"id":         e.ID,
			"event":      e.Name,
			"winner":     winner,
			"pools":      pools,
			"endTime":    e.EndTime.UnixMilli(),
			"sideA":      sideAName,
			"sideB":      sideBName,
			"sideAColor": fallbackColor(e.SideAColor, defaultSideAColor),
			"sideBColor": fallbackColor(e.SideBColor, defaultSideBColor),
			"sideAOdds":  sideAOdds,
			"sideBOdds":  sideBOdds,
		})
	}

	c.JSON(http.StatusOK, gin.H{"events": res, "hasMore": hasMore})
}
