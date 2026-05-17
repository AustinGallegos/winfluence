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

type fakeUpcomingEventsQueries struct {
	events []sqlc.Event
	err    error
}

func (f *fakeUpcomingEventsQueries) ListUpcomingEvents(ctx context.Context, arg sqlc.ListUpcomingEventsParams) ([]sqlc.Event, error) {
	if f.err != nil {
		return nil, f.err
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

func TestUpcomingEvents(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	ev := sqlc.Event{ID: 1, Name: "Future Event", StartTime: time.Now().Add(time.Hour), EndTime: time.Now().Add(2 * time.Hour)}
	expectedStart := ev.StartTime.UnixMilli()
	expectedEnd := ev.EndTime.UnixMilli()
	queries := &fakeUpcomingEventsQueries{events: []sqlc.Event{ev}}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodGet, "/upcoming-events?sport=nfl", nil)

	routes.UpcomingEvents(c, queries)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	type upcomingEventsResponse struct {
		Events []struct {
			Event     string `json:"event"`
			StartTime int64  `json:"startTime"`
			EndTime   int64  `json:"endTime"`
		} `json:"events"`
		HasMore bool `json:"hasMore"`
	}
	var resp upcomingEventsResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}
	if len(resp.Events) != 1 || resp.Events[0].Event != "Future Event" {
		t.Fatalf("unexpected response: %+v", resp)
	}
	if resp.HasMore {
		t.Fatalf("expected hasMore to be false")
	}
	if resp.Events[0].StartTime != expectedStart {
		t.Fatalf("unexpected startTime: got %d want %d", resp.Events[0].StartTime, expectedStart)
	}
	if resp.Events[0].EndTime != expectedEnd {
		t.Fatalf("unexpected endTime: got %d want %d", resp.Events[0].EndTime, expectedEnd)
	}
}

func TestUpcomingEventsError(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	queries := &fakeUpcomingEventsQueries{err: errors.New("db error")}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodGet, "/upcoming-events?sport=nfl", nil)

	routes.UpcomingEvents(c, queries)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, w.Code)
	}

	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}
	if resp["error"] != "failed to fetch upcoming events" {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

func TestUpcomingEventsDescription(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	t.Run("description present", func(t *testing.T) {
		t.Parallel()
		ev := sqlc.Event{
			ID:          1,
			Name:        "Future Event",
			StartTime:   time.Now().Add(time.Hour),
			EndTime:     time.Now().Add(2 * time.Hour),
			Description: sql.NullString{String: "Exciting", Valid: true},
		}
		queries := &fakeUpcomingEventsQueries{events: []sqlc.Event{ev}}

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request, _ = http.NewRequest(http.MethodGet, "/upcoming-events?sport=nfl", nil)

		routes.UpcomingEvents(c, queries)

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
		if resp.HasMore {
			t.Fatalf("expected hasMore to be false")
		}
		if resp.Events[0]["description"] != "Exciting" {
			t.Fatalf("expected description 'Exciting' got %v", resp.Events[0]["description"])
		}
	})

	t.Run("description missing", func(t *testing.T) {
		t.Parallel()
		ev := sqlc.Event{
			ID:          2,
			Name:        "Future Event",
			StartTime:   time.Now().Add(time.Hour),
			EndTime:     time.Now().Add(2 * time.Hour),
			Description: sql.NullString{Valid: false},
		}
		queries := &fakeUpcomingEventsQueries{events: []sqlc.Event{ev}}

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request, _ = http.NewRequest(http.MethodGet, "/upcoming-events?sport=nfl", nil)

		routes.UpcomingEvents(c, queries)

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
		if resp.HasMore {
			t.Fatalf("expected hasMore to be false")
		}
		if resp.Events[0]["description"] != "" {
			t.Fatalf("expected empty description got %v", resp.Events[0]["description"])
		}
	})
}

func TestUpcomingEventsMultipleEvents(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	ev1 := sqlc.Event{ID: 1, Name: "Event One", StartTime: time.Now().Add(time.Hour), EndTime: time.Now().Add(2 * time.Hour)}
	ev2 := sqlc.Event{ID: 2, Name: "Event Two", StartTime: time.Now().Add(3 * time.Hour), EndTime: time.Now().Add(4 * time.Hour)}
	queries := &fakeUpcomingEventsQueries{events: []sqlc.Event{ev1, ev2}}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodGet, "/upcoming-events?sport=nfl", nil)

	routes.UpcomingEvents(c, queries)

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

	if resp.HasMore {
		t.Fatalf("expected hasMore to be false")
	}
	events := resp.Events
	if len(events) != 2 || events[0]["event"] != "Event One" || events[1]["event"] != "Event Two" {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

func TestUpcomingEventsNoEvents(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	queries := &fakeUpcomingEventsQueries{events: []sqlc.Event{}}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodGet, "/upcoming-events", nil)

	routes.UpcomingEvents(c, queries)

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
	if len(resp.Events) != 0 {
		t.Fatalf("expected empty events, got: %+v", resp)
	}
	if resp.HasMore {
		t.Fatalf("expected hasMore to be false")
	}
}

func TestUpcomingEventsHasMore(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	events := []sqlc.Event{{ID: 1, Name: "Event 1"}, {ID: 2, Name: "Event 2"}}
	queries := &fakeUpcomingEventsQueries{events: events}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodGet, "/upcoming-events?sport=nfl&limit=1", nil)

	routes.UpcomingEvents(c, queries)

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
		t.Fatalf("expected one event, got %d", len(resp.Events))
	}
}
