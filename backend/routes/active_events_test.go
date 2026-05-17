package routes_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
	"github.com/AustinGallegos/Parimutuel/backend/routes"

	"github.com/gin-gonic/gin"
)

type activeFakeQueries struct {
	events    []sqlc.Event
	eventsErr error
	pools     map[int32][]sqlc.ListActiveEventPoolTotalsRow
	poolsErr  error
}

func (f *activeFakeQueries) ListActiveEvents(ctx context.Context, arg sqlc.ListActiveEventsParams) ([]sqlc.Event, error) {
	if f.eventsErr != nil {
		return nil, f.eventsErr
	}
	start := int(arg.Offset)
	if start > len(f.events) {
		return []sqlc.Event{}, nil
	}
	end := start + int(arg.Limit)
	if end > len(f.events) {
		end = len(f.events)
	}
	result := make([]sqlc.Event, end-start)
	copy(result, f.events[start:end])
	return result, nil
}

func (f *activeFakeQueries) ListActiveEventPoolTotals(ctx context.Context, eventID int32) ([]sqlc.ListActiveEventPoolTotalsRow, error) {
	if f.poolsErr != nil {
		return nil, f.poolsErr
	}
	return f.pools[eventID], nil
}

func TestActiveEvents(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	now := time.Now().Add(time.Hour)
	ev := sqlc.Event{ID: 1, Name: "Active Event", Description: sql.NullString{String: "desc", Valid: true}, EndTime: now, SideA: "A", SideB: "B"}
	pools := map[int32][]sqlc.ListActiveEventPoolTotalsRow{
		1: {
			{Side: "A", Amount: 10},
			{Side: "B", Amount: 20},
		},
	}
	queries := &activeFakeQueries{events: []sqlc.Event{ev}, pools: pools}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodGet, "/active-events?sport=nfl", nil)

	routes.ActiveEvents(c, queries)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var resp struct {
		Events []struct {
			Event       string `json:"event"`
			Description string `json:"description"`
			EndTime     int64  `json:"endTime"`
			Pools       []struct {
				Side   string  `json:"side"`
				Amount float64 `json:"amount"`
			} `json:"pools"`
		} `json:"events"`
		HasMore bool `json:"hasMore"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}
	if len(resp.Events) != 1 {
		t.Fatalf("unexpected events length: %+v", resp.Events)
	}
	if resp.HasMore {
		t.Fatalf("expected hasMore to be false")
	}
	got := resp.Events[0]
	if got.Event != "Active Event" || got.Description != "desc" {
		t.Fatalf("unexpected event data: %+v", got)
	}
	if got.EndTime == 0 {
		t.Fatalf("expected endTime to be set")
	}
	if len(got.Pools) != 2 || got.Pools[0].Side != "A" || got.Pools[0].Amount != 10 {
		t.Fatalf("unexpected pools: %+v", got.Pools)
	}
}

func TestActiveEventsError(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)
	queries := &activeFakeQueries{eventsErr: errors.New("db error")}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodGet, "/active-events?sport=nfl", nil)

	routes.ActiveEvents(c, queries)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, w.Code)
	}
}

func TestActiveEventsPoolError(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)
	ev := sqlc.Event{ID: 1, Name: "Active Event", SideA: "A", SideB: "B"}
	queries := &activeFakeQueries{events: []sqlc.Event{ev}, poolsErr: errors.New("db error")}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodGet, "/active-events?sport=nfl", nil)

	routes.ActiveEvents(c, queries)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, w.Code)
	}
}

func TestActiveEventsHasMore(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	evs := []sqlc.Event{
		{ID: 1, Name: "Event 1"},
		{ID: 2, Name: "Event 2"},
	}
	pools := map[int32][]sqlc.ListActiveEventPoolTotalsRow{
		1: {},
		2: {},
	}
	queries := &activeFakeQueries{events: evs, pools: pools}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodGet, "/active-events?sport=nfl&limit=1", nil)

	routes.ActiveEvents(c, queries)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var resp struct {
		Events  []map[string]interface{} `json:"events"`
		HasMore bool                     `json:"hasMore"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}
	if !resp.HasMore {
		t.Fatalf("expected hasMore to be true")
	}
	if len(resp.Events) != 1 {
		t.Fatalf("expected a single event, got %d", len(resp.Events))
	}
}
