package routes

import (
	"context"

	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"

	"github.com/gin-gonic/gin"
)

type upcomingEventsQuerier interface {
	ListUpcomingEvents(ctx context.Context, arg sqlc.ListUpcomingEventsParams) ([]sqlc.Event, error)
}

func UpcomingEvents(c *gin.Context, queries upcomingEventsQuerier) {
	ctx := c.Request.Context()
	sport := c.Query("sport")
	market := c.Query("market")
	pagination, ok := parsePagination(c)
	if !ok {
		return
	}

	limit := pagination.limit
	events, err := queries.ListUpcomingEvents(ctx, sqlc.ListUpcomingEventsParams{
		Sport:  sport,
		Market: market,
		Limit:  limit + 1,
		Offset: pagination.offset,
	})
	if err != nil {
		c.JSON(500, gin.H{"error": "failed to fetch upcoming events"})
		return
	}

	hasMore := false
	if len(events) > int(limit) {
		hasMore = true
		events = events[:limit]
	}

	res := make([]gin.H, 0, len(events))
	for _, e := range events {
		desc := ""
		if e.Description.Valid {
			desc = e.Description.String
		}
		res = append(res, gin.H{
			"id":          e.ID,
			"event":       e.Name,
			"description": desc,
			"startTime":   e.StartTime.UnixMilli(),
			"endTime":     e.EndTime.UnixMilli(),
			"sideA":       e.SideA,
			"sideB":       e.SideB,
			"sideAColor":  fallbackColor(e.SideAColor, defaultSideAColor),
			"sideBColor":  fallbackColor(e.SideBColor, defaultSideBColor),
		})
	}

	c.JSON(200, gin.H{"events": res, "hasMore": hasMore})
}
