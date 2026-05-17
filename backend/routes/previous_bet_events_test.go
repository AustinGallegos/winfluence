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

type previousBetEventsFakeQueries struct {
	session    sqlc.Session
	sessionErr error

	events    []sqlc.Event
	eventsErr error

	pools    map[int32][]sqlc.ListEventPoolTotalsRow
	poolsErr error
}

func (f *previousBetEventsFakeQueries) GetSession(ctx context.Context, token string) (sqlc.Session, error) {
	if f.sessionErr != nil {
		return sqlc.Session{}, f.sessionErr
	}
	return f.session, nil
}

func (f *previousBetEventsFakeQueries) ListEventsWithUserSettledBets(ctx context.Context, userID int32) ([]sqlc.Event, error) {
	if f.eventsErr != nil {
		return nil, f.eventsErr
	}
	return f.events, nil
}

func (f *previousBetEventsFakeQueries) ListEventPoolTotals(ctx context.Context, eventID int32) ([]sqlc.ListEventPoolTotalsRow, error) {
	if f.poolsErr != nil {
		return nil, f.poolsErr
	}
	return f.pools[eventID], nil
}

func TestPreviousBetEventsNoSession(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodGet, "/previous-bet-events", nil)

	routes.PreviousBetEvents(c, nil)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", w.Code)
	}
}

func TestPreviousBetEventsInvalidSession(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	queries := &previousBetEventsFakeQueries{sessionErr: errors.New("db")}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodGet, "/previous-bet-events", nil)
	c.Request.AddCookie(&http.Cookie{Name: "session_token", Value: "tok"})

	routes.PreviousBetEvents(c, queries)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", w.Code)
	}
}

func TestPreviousBetEventsQueryError(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	queries := &previousBetEventsFakeQueries{
		session:   sqlc.Session{UserID: 1, Token: auth.HashToken("tok")},
		eventsErr: errors.New("db"),
	}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodGet, "/previous-bet-events", nil)
	c.Request.AddCookie(&http.Cookie{Name: "session_token", Value: "tok"})

	routes.PreviousBetEvents(c, queries)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, w.Code)
	}
}

func TestPreviousBetEventsPoolError(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	queries := &previousBetEventsFakeQueries{
		session:  sqlc.Session{UserID: 1, Token: auth.HashToken("tok")},
		events:   []sqlc.Event{{ID: 1}},
		poolsErr: errors.New("db"),
	}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodGet, "/previous-bet-events", nil)
	c.Request.AddCookie(&http.Cookie{Name: "session_token", Value: "tok"})

	routes.PreviousBetEvents(c, queries)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, w.Code)
	}
}

func TestPreviousBetEvents(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	now := time.Now().Add(-time.Hour)
	event := sqlc.Event{
		ID:          1,
		Name:        "Finished Event",
		Description: sql.NullString{String: "desc", Valid: true},
		Winner:      sql.NullString{String: "Side A", Valid: true},
		EndTime:     now,
		SideA:       "Side A",
		SideB:       "Side B",
	}
	pools := map[int32][]sqlc.ListEventPoolTotalsRow{
		1: {
			{Side: "Side A", Amount: 1500},
			{Side: "Side B", Amount: 500},
		},
	}
	queries := &previousBetEventsFakeQueries{
		session: sqlc.Session{UserID: 1, Token: auth.HashToken("tok")},
		events:  []sqlc.Event{event},
		pools:   pools,
	}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodGet, "/previous-bet-events", nil)
	c.Request.AddCookie(&http.Cookie{Name: "session_token", Value: "tok"})

	routes.PreviousBetEvents(c, queries)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var resp struct {
		Events []struct {
			Event  string `json:"event"`
			Winner string `json:"winner"`
			Pools  []struct {
				Side   string `json:"side"`
				Amount int64  `json:"amount"`
			} `json:"pools"`
		} `json:"events"`
	}

	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if len(resp.Events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(resp.Events))
	}

	got := resp.Events[0]
	if got.Event != "Finished Event" || got.Winner != "Side A" {
		t.Fatalf("unexpected event: %+v", got)
	}

	if len(got.Pools) != 2 || got.Pools[0].Amount != 1500 {
		t.Fatalf("unexpected pools: %+v", got.Pools)
	}
}
