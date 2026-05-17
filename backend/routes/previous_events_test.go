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

type prevFakeQueries struct {
	events      []sqlc.Event
	eventsErr   error
	pools       map[int32][]sqlc.ListEventPoolTotalsRow
	activePools map[int32][]sqlc.ListActiveEventPoolTotalsRow
	poolsErr    error
}

func (f *prevFakeQueries) ListPreviousEvents(ctx context.Context, arg sqlc.ListPreviousEventsParams) ([]sqlc.Event, error) {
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

func (f *prevFakeQueries) ListEventPoolTotals(ctx context.Context, eventID int32) ([]sqlc.ListEventPoolTotalsRow, error) {
	if f.poolsErr != nil {
		return nil, f.poolsErr
	}
	return f.pools[eventID], nil
}

func (f *prevFakeQueries) ListActiveEventPoolTotals(ctx context.Context, eventID int32) ([]sqlc.ListActiveEventPoolTotalsRow, error) {
	if f.poolsErr != nil {
		return nil, f.poolsErr
	}
	return f.activePools[eventID], nil
}

func TestPreviousEvents(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	et1 := time.Unix(1000, 0)
	et2 := time.Unix(2000, 0)
	ev1 := sqlc.Event{ID: 1, Name: "Past Event 1", Winner: sql.NullString{String: "A", Valid: true}, EndTime: et1, SideA: "A", SideB: "B"}
	ev2 := sqlc.Event{ID: 2, Name: "Past Event 2", Winner: sql.NullString{String: "B", Valid: true}, EndTime: et2, SideA: "A", SideB: "B"}
	pools := map[int32][]sqlc.ListEventPoolTotalsRow{
		1: {
			{Side: "A", Amount: 10},
			{Side: "B", Amount: 20},
		},
		2: {
			{Side: "A", Amount: 30},
			{Side: "B", Amount: 40},
		},
	}
	queries := &prevFakeQueries{events: []sqlc.Event{ev1, ev2}, pools: pools}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodGet, "/previous-events?sport=nfl", nil)

	routes.PreviousEvents(c, queries)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var resp struct {
		Events []struct {
			Event   string  `json:"event"`
			Winner  string  `json:"winner"`
			EndTime float64 `json:"endTime"`
			Pools   []struct {
				Side   string  `json:"side"`
				Amount float64 `json:"amount"`
			} `json:"pools"`
		} `json:"events"`
		HasMore bool `json:"hasMore"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}
	if len(resp.Events) != 2 {
		t.Fatalf("unexpected number of events: %+v", resp.Events)
	}
	if resp.HasMore {
		t.Fatalf("expected hasMore to be false")
	}

	type expectedPool struct {
		side   string
		amount float64
	}
	type expectedEvent struct {
		event   string
		winner  string
		endTime float64
		pools   []expectedPool
	}

	expected := []expectedEvent{
		{
			event:   "Past Event 1",
			winner:  "A",
			endTime: float64(et1.UnixMilli()),
			pools: []expectedPool{
				{side: "A", amount: 10},
				{side: "B", amount: 20},
			},
		},
		{
			event:   "Past Event 2",
			winner:  "B",
			endTime: float64(et2.UnixMilli()),
			pools: []expectedPool{
				{side: "A", amount: 30},
				{side: "B", amount: 40},
			},
		},
	}

	for i, exp := range expected {
		got := resp.Events[i]
		if got.Event != exp.event {
			t.Fatalf("unexpected event name: %v", got.Event)
		}
		if got.Winner != exp.winner {
			t.Fatalf("unexpected winner for event %s: %v", exp.event, got.Winner)
		}
		if got.EndTime != exp.endTime {
			t.Fatalf("unexpected endTime for event %s: %v", exp.event, got.EndTime)
		}
		if len(got.Pools) != len(exp.pools) {
			t.Fatalf("unexpected pools length for event %s: %+v", exp.event, got.Pools)
		}
		for j, p := range exp.pools {
			gp := got.Pools[j]
			if gp.Side != p.side || gp.Amount != p.amount {
				t.Fatalf("unexpected pool entry for event %s: %+v", exp.event, got.Pools)
			}
		}
	}
}

func TestPreviousEventsNoWinner(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	ev := sqlc.Event{ID: 1, Name: "Past Event", Winner: sql.NullString{Valid: false}, EndTime: time.Unix(0, 0), SideA: "A", SideB: "B"}
	pools := map[int32][]sqlc.ListEventPoolTotalsRow{
		1: {
			{Side: "A", Amount: 10},
		},
	}
	queries := &prevFakeQueries{events: []sqlc.Event{ev}, pools: pools}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodGet, "/previous-events?sport=nfl", nil)

	routes.PreviousEvents(c, queries)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var resp struct {
		Events []struct {
			Winner string `json:"winner"`
		} `json:"events"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}
	if len(resp.Events) != 1 {
		t.Fatalf("unexpected events length: %+v", resp.Events)
	}
	if resp.Events[0].Winner != "" {
		t.Fatalf("expected empty winner, got %v", resp.Events[0].Winner)
	}
}

func TestPreviousEventsNoWinnerActivePools(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	ev := sqlc.Event{ID: 1, Name: "Past Event", Winner: sql.NullString{Valid: false}, EndTime: time.Unix(0, 0), SideA: "A", SideB: "B"}
	queries := &prevFakeQueries{
		events: []sqlc.Event{ev},
		pools:  map[int32][]sqlc.ListEventPoolTotalsRow{},
		activePools: map[int32][]sqlc.ListActiveEventPoolTotalsRow{
			1: {
				{Side: "A", Amount: 10},
				{Side: "B", Amount: 20},
			},
		},
	}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodGet, "/previous-events?sport=nfl", nil)

	routes.PreviousEvents(c, queries)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var resp struct {
		Events []struct {
			Pools []struct {
				Side   string  `json:"side"`
				Amount float64 `json:"amount"`
			} `json:"pools"`
		} `json:"events"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}
	if len(resp.Events) != 1 {
		t.Fatalf("unexpected events length: %+v", resp.Events)
	}
	gotPools := resp.Events[0].Pools
	if len(gotPools) != 2 {
		t.Fatalf("unexpected pools: %+v", gotPools)
	}
	if gotPools[0].Side != "A" || gotPools[0].Amount != 10 {
		t.Fatalf("unexpected first pool: %+v", gotPools[0])
	}
	if gotPools[1].Side != "B" || gotPools[1].Amount != 20 {
		t.Fatalf("unexpected second pool: %+v", gotPools[1])
	}
}

func TestPreviousEventsHasMore(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	events := []sqlc.Event{
		{ID: 1, Name: "Event 1"},
		{ID: 2, Name: "Event 2"},
	}
	queries := &prevFakeQueries{events: events, pools: map[int32][]sqlc.ListEventPoolTotalsRow{1: {}, 2: {}}}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodGet, "/previous-events?sport=nfl&limit=1", nil)

	routes.PreviousEvents(c, queries)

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

func TestPreviousEventsMixedTotals(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	ev1 := sqlc.Event{ID: 1, Name: "Event 1", Winner: sql.NullString{String: "A", Valid: true}, EndTime: time.Unix(0, 0), SideA: "A", SideB: "B"}
	ev2 := sqlc.Event{ID: 2, Name: "Event 2", Winner: sql.NullString{Valid: false}, EndTime: time.Unix(0, 0), SideA: "A", SideB: "B"}
	queries := &prevFakeQueries{
		events: []sqlc.Event{ev1, ev2},
		pools: map[int32][]sqlc.ListEventPoolTotalsRow{
			1: {
				{Side: "A", Amount: 10},
				{Side: "B", Amount: 20},
			},
		},
		activePools: map[int32][]sqlc.ListActiveEventPoolTotalsRow{
			2: {
				{Side: "A", Amount: 5},
				{Side: "B", Amount: 15},
			},
		},
	}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodGet, "/previous-events?sport=nfl", nil)

	routes.PreviousEvents(c, queries)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var resp struct {
		Events []struct {
			Pools []struct {
				Side   string  `json:"side"`
				Amount float64 `json:"amount"`
			} `json:"pools"`
		} `json:"events"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}
	if len(resp.Events) != 2 {
		t.Fatalf("unexpected events length: %+v", resp.Events)
	}

	pools1 := resp.Events[0].Pools
	if len(pools1) != 2 || pools1[0].Side != "A" || pools1[0].Amount != 10 || pools1[1].Side != "B" || pools1[1].Amount != 20 {
		t.Fatalf("unexpected pools for event1: %+v", pools1)
	}

	pools2 := resp.Events[1].Pools
	if len(pools2) != 2 || pools2[0].Side != "A" || pools2[0].Amount != 5 || pools2[1].Side != "B" || pools2[1].Amount != 15 {
		t.Fatalf("unexpected pools for event2: %+v", pools2)
	}
}

func TestPreviousEventsError(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	queries := &prevFakeQueries{eventsErr: errors.New("db error")}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodGet, "/previous-events?sport=nfl", nil)

	routes.PreviousEvents(c, queries)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, w.Code)
	}
	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}
	if resp["error"] != "failed to fetch previous events" {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

func TestPreviousEventsPoolError(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	ev := sqlc.Event{ID: 1, Name: "Past Event", EndTime: time.Unix(0, 0), SideA: "A", SideB: "B"}
	queries := &prevFakeQueries{
		events:   []sqlc.Event{ev},
		poolsErr: errors.New("db error"),
	}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodGet, "/previous-events?sport=nfl", nil)

	routes.PreviousEvents(c, queries)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, w.Code)
	}
	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}
	if resp["error"] != "failed to fetch event pools" {
		t.Fatalf("unexpected response: %+v", resp)
	}
}
