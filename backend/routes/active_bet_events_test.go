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

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
	"github.com/AustinGallegos/Parimutuel/backend/routes"

	"github.com/gin-gonic/gin"
)

type activeBetEventsFakeQueries struct {
	session    sqlc.Session
	sessionErr error

	events    []sqlc.Event
	eventsErr error

	pools    map[int32][]sqlc.ListActiveEventPoolTotalsRow
	poolsErr error
}

func (f *activeBetEventsFakeQueries) GetSession(ctx context.Context, token string) (sqlc.Session, error) {
	return f.session, f.sessionErr
}

func (f *activeBetEventsFakeQueries) ListEventsWithUserActiveBets(ctx context.Context, userID int32) ([]sqlc.Event, error) {
	return f.events, f.eventsErr
}

func (f *activeBetEventsFakeQueries) ListActiveEventPoolTotals(ctx context.Context, eventID int32) ([]sqlc.ListActiveEventPoolTotalsRow, error) {
	if f.poolsErr != nil {
		return nil, f.poolsErr
	}
	return f.pools[eventID], nil
}

func TestActiveBetEventsNoSession(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodGet, "/active-bet-events", nil)

	routes.ActiveBetEvents(c, nil)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", w.Code)
	}
}

func TestActiveBetEventsInvalidSession(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	queries := &activeBetEventsFakeQueries{sessionErr: errors.New("db")}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodGet, "/active-bet-events", nil)
	c.Request.AddCookie(&http.Cookie{Name: "session_token", Value: "tok"})

	routes.ActiveBetEvents(c, queries)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", w.Code)
	}
}

func TestActiveBetEvents(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	now := time.Now().Add(time.Hour)
	ev := sqlc.Event{ID: 1, Name: "Active Event", Description: sql.NullString{String: "desc", Valid: true}, EndTime: now, SideA: "A", SideB: "B", Sport: "nfl"}
	pools := map[int32][]sqlc.ListActiveEventPoolTotalsRow{
		1: {
			{Side: "A", Amount: 10},
			{Side: "B", Amount: 20},
		},
	}
	queries := &activeBetEventsFakeQueries{
		session: sqlc.Session{UserID: 1, Token: auth.HashToken("tok")},
		events:  []sqlc.Event{ev},
		pools:   pools,
	}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodGet, "/active-bet-events", nil)
	c.Request.AddCookie(&http.Cookie{Name: "session_token", Value: "tok"})

	routes.ActiveBetEvents(c, queries)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
	var resp struct {
		Events []struct {
			Event       string `json:"event"`
			Description string `json:"description"`
			EndTime     int64  `json:"endTime"`
			Sport       string `json:"sport"`
			Pools       []struct {
				Side   string `json:"side"`
				Amount int64  `json:"amount"`
			} `json:"pools"`
		} `json:"events"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(resp.Events) != 1 || resp.Events[0].Event != "Active Event" || resp.Events[0].Description != "desc" || resp.Events[0].Sport != "nfl" {
		t.Fatalf("unexpected response: %+v", resp.Events)
	}
}

func TestActiveBetEventsPoolError(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	ev := sqlc.Event{ID: 1, Name: "Active Event", SideA: "A", SideB: "B"}
	queries := &activeBetEventsFakeQueries{
		session:  sqlc.Session{UserID: 1, Token: auth.HashToken("tok")},
		events:   []sqlc.Event{ev},
		poolsErr: errors.New("db"),
	}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodGet, "/active-bet-events", nil)
	c.Request.AddCookie(&http.Cookie{Name: "session_token", Value: "tok"})

	routes.ActiveBetEvents(c, queries)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, w.Code)
	}
}
