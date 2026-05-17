package routes_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
	"github.com/AustinGallegos/Parimutuel/backend/routes"

	"github.com/gin-gonic/gin"
)

type myBetsFakeQueries struct {
	session      sqlc.Session
	sessionErr   error
	sessionToken string

	selectedEvent    sqlc.Event
	selectedEventErr error
	selectedEventID  int32

	bets    []sqlc.Bet
	betsErr error

	snapshot    sqlc.EventOddsSnapshot
	snapshotErr error

	totalsActive []sqlc.ListActiveEventPoolTotalsRow
	totals       []sqlc.ListEventPoolTotalsRow
	totalsErr    error
}

func (f *myBetsFakeQueries) GetSession(ctx context.Context, token string) (sqlc.Session, error) {
	f.sessionToken = token
	return f.session, f.sessionErr
}

func (f *myBetsFakeQueries) GetEvent(ctx context.Context, id int32) (sqlc.Event, error) {
	f.selectedEventID = id
	return f.selectedEvent, f.selectedEventErr
}

func (f *myBetsFakeQueries) GetBetsByUserEvent(ctx context.Context, arg sqlc.GetBetsByUserEventParams) ([]sqlc.Bet, error) {
	return f.bets, f.betsErr
}

func (f *myBetsFakeQueries) GetEventOddsSnapshot(ctx context.Context, id int32) (sqlc.EventOddsSnapshot, error) {
	return f.snapshot, f.snapshotErr
}

func (f *myBetsFakeQueries) ListActiveEventPoolTotals(ctx context.Context, eventID int32) ([]sqlc.ListActiveEventPoolTotalsRow, error) {
	return f.totalsActive, f.totalsErr
}

func (f *myBetsFakeQueries) ListEventPoolTotals(ctx context.Context, eventID int32) ([]sqlc.ListEventPoolTotalsRow, error) {
	return f.totals, f.totalsErr
}

func TestMyBetsNoSession(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodGet, "/mybets?eventID=1", nil)

	routes.MyBets(c, nil, newStubNotifier())

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", w.Code)
	}
	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp["error"] != "Invalid session" {
		t.Fatalf("unexpected error message: %v", resp["error"])
	}
}

func TestMyBetsInvalidSession(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	queries := &myBetsFakeQueries{sessionErr: sql.ErrNoRows}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodGet, "/mybets?eventID=1", nil)
	c.Request.AddCookie(&http.Cookie{Name: "session_token", Value: "token"})

	routes.MyBets(c, queries, newStubNotifier())

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", w.Code)
	}
	if queries.sessionToken != auth.HashToken("token") {
		t.Fatalf("expected hashed token passed to GetSession")
	}
	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp["error"] != "Invalid session" {
		t.Fatalf("unexpected error message: %v", resp["error"])
	}
}

func TestMyBetsSuccess(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	totals := []sqlc.ListActiveEventPoolTotalsRow{
		{Side: "A", Amount: 100},
		{Side: "B", Amount: 50},
	}
	bets := []sqlc.Bet{{ID: 1, Side: "A", Amount: 10}}
	queries := &myBetsFakeQueries{
		session:       sqlc.Session{UserID: 1},
		selectedEvent: sqlc.Event{ID: 1, StartTime: time.Now().Add(-time.Hour), EndTime: time.Now().Add(time.Hour), Winner: sql.NullString{}},
		bets:          bets,
		totalsActive:  totals,
	}

	notifier := newStubNotifier()

	c, w, cancel := makeStreamRequest("/mybets?eventID=1")
	c.Request.AddCookie(&http.Cookie{Name: "session_token", Value: "token"})

	done := make(chan struct{})
	go func() {
		routes.MyBets(c, queries, notifier)
		close(done)
	}()

	<-w.wrote
	cancel()
	<-done

	resp := parseSSE(t, w.Body.String())
	betsResp, ok := resp["bets"].([]interface{})
	if !ok {
		t.Fatalf("expected bets array, got %T", resp["bets"])
	}
	if len(betsResp) != 1 {
		t.Fatalf("expected 1 bet, got %d", len(betsResp))
	}
	bet, ok := betsResp[0].(map[string]interface{})
	if !ok {
		t.Fatalf("expected bet object, got %T", betsResp[0])
	}
	if bet["id"] != float64(1) || bet["side"] != "A" || bet["amount"] != float64(10) || bet["payout"] != float64(15) {
		t.Fatalf("unexpected bet response: %+v", bet)
	}
}

func TestMyBetsWithEventID(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	totals := []sqlc.ListActiveEventPoolTotalsRow{
		{Side: "A", Amount: 100},
		{Side: "B", Amount: 50},
	}
	bets := []sqlc.Bet{{ID: 1, Side: "A", Amount: 10}}
	queries := &myBetsFakeQueries{
		session:       sqlc.Session{UserID: 1},
		selectedEvent: sqlc.Event{ID: 2, StartTime: time.Now().Add(-time.Hour), EndTime: time.Now().Add(time.Hour), Winner: sql.NullString{}},
		bets:          bets,
		totalsActive:  totals,
	}

	notifier := newStubNotifier()

	c, w, cancel := makeStreamRequest("/mybets?eventID=2&sport=nfl")
	c.Request.AddCookie(&http.Cookie{Name: "session_token", Value: "token"})

	done := make(chan struct{})
	go func() {
		routes.MyBets(c, queries, notifier)
		close(done)
	}()

	<-w.wrote
	cancel()
	<-done

	if queries.selectedEventID != 2 {
		t.Fatalf("expected GetEvent called with 2, got %d", queries.selectedEventID)
	}

	resp := parseSSE(t, w.Body.String())
	betsResp, ok := resp["bets"].([]interface{})
	if !ok {
		t.Fatalf("expected bets array, got %T", resp["bets"])
	}
	if len(betsResp) != 1 {
		t.Fatalf("expected 1 bet, got %d", len(betsResp))
	}
	bet, ok := betsResp[0].(map[string]interface{})
	if !ok {
		t.Fatalf("expected bet object, got %T", betsResp[0])
	}
	if bet["id"] != float64(1) || bet["side"] != "A" || bet["amount"] != float64(10) || bet["payout"] != float64(15) {
		t.Fatalf("unexpected bet response: %+v", bet)
	}
}

func TestMyBetsPreviousEventNoWinner(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	totals := []sqlc.ListActiveEventPoolTotalsRow{
		{Side: "A", Amount: 100},
		{Side: "B", Amount: 50},
	}
	bets := []sqlc.Bet{{ID: 1, Side: "A", Amount: 10}}
	queries := &myBetsFakeQueries{
		session:       sqlc.Session{UserID: 1},
		selectedEvent: sqlc.Event{ID: 3, StartTime: time.Now().Add(-2 * time.Hour), EndTime: time.Now().Add(-time.Hour), Winner: sql.NullString{}},
		bets:          bets,
		totals:        []sqlc.ListEventPoolTotalsRow{},
		totalsActive:  totals,
	}

	notifier := newStubNotifier()

	c, w, cancel := makeStreamRequest("/mybets?eventID=3&sport=nfl")
	c.Request.AddCookie(&http.Cookie{Name: "session_token", Value: "token"})

	done := make(chan struct{})
	go func() {
		routes.MyBets(c, queries, notifier)
		close(done)
	}()

	<-w.wrote
	cancel()
	<-done

	resp := parseSSE(t, w.Body.String())
	betsResp, ok := resp["bets"].([]interface{})
	if !ok {
		t.Fatalf("expected bets array, got %T", resp["bets"])
	}
	if len(betsResp) != 1 {
		t.Fatalf("expected 1 bet, got %d", len(betsResp))
	}
	bet, ok := betsResp[0].(map[string]interface{})
	if !ok {
		t.Fatalf("expected bet object, got %T", betsResp[0])
	}
	if bet["id"] != float64(1) || bet["side"] != "A" || bet["amount"] != float64(10) || bet["payout"] != float64(15) {
		t.Fatalf("unexpected bet response: %+v", bet)
	}
}
