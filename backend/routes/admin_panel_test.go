package routes_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	dbpkg "github.com/AustinGallegos/Parimutuel/backend/db"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
	"github.com/AustinGallegos/Parimutuel/backend/routes"

	"github.com/gin-gonic/gin"
)

type adminFakeStore struct {
	event          sqlc.Event
	eventErr       error
	poolErr        error
	eventCalled    bool
	poolCallCount  int
	poolCalls      []sqlc.CreateActiveEventPoolParams
	createEventArg sqlc.CreateEventParams
}

var registerOnce sync.Once

func (f *adminFakeStore) BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error) {
	registerOnce.Do(func() { sql.Register("admintest", adminDummyDriver{}) })
	db, _ := sql.Open("admintest", "")
	tx, _ := db.Begin()
	return tx, nil
}

func (f *adminFakeStore) CreateEventTx(ctx context.Context, tx *sql.Tx, arg sqlc.CreateEventParams) (sqlc.Event, error) {
	f.eventCalled = true
	f.createEventArg = arg
	if f.eventErr != nil {
		return sqlc.Event{}, f.eventErr
	}
	return f.event, nil
}

func (f *adminFakeStore) CreateActiveEventPoolTx(ctx context.Context, tx *sql.Tx, arg sqlc.CreateActiveEventPoolParams) (sqlc.ActiveEventPool, error) {
	f.poolCallCount++
	f.poolCalls = append(f.poolCalls, arg)
	if f.poolErr != nil {
		return sqlc.ActiveEventPool{}, f.poolErr
	}
	return sqlc.ActiveEventPool{}, nil
}

type adminDummyDriver struct{}

func (adminDummyDriver) Open(name string) (driver.Conn, error) { return adminDummyConn{}, nil }

type adminDummyConn struct{}

func (adminDummyConn) Prepare(query string) (driver.Stmt, error) { return nil, nil }
func (adminDummyConn) Close() error                              { return nil }
func (adminDummyConn) Begin() (driver.Tx, error)                 { return adminDummyTx{}, nil }

type adminDummyTx struct{}

func (adminDummyTx) Commit() error   { return nil }
func (adminDummyTx) Rollback() error { return nil }

type payoutFakeStore struct {
	eventID int32
	winner  string
	err     error
	called  bool
}

func (p *payoutFakeStore) PayoutEvent(ctx context.Context, eventID int32, winner string) error {
	p.called = true
	p.eventID = eventID
	p.winner = winner
	return p.err
}

func TestAdminPanel(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodGet, "/admin", nil)

	routes.AdminPanel(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "<h1>Create Event</h1>") {
		t.Fatalf("expected HTML form in response")
	}
}

func TestAdminCreateEventSuccess(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &adminFakeStore{event: sqlc.Event{ID: 1}}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	form := url.Values{}
	form.Set("name", "Test Event")
	form.Set("description", "Desc")
	form.Set("sport", "nfl")
	form.Set("start_time", time.Now().Format(time.RFC3339))
	form.Set("end_time", time.Now().Add(time.Hour).Format(time.RFC3339))
	form.Set("sideA", "A")
	form.Set("sideB", "B")

	c.Request, _ = http.NewRequest(http.MethodPost, "/admin/event", strings.NewReader(form.Encode()))
	c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	routes.AdminCreateEvent(c, store)
	res := w.Result()

	if loc := res.Header.Get("Location"); loc != "/admin" {
		t.Fatalf("expected redirect to /admin, got %s", loc)
	}
	if !store.eventCalled {
		t.Fatalf("expected CreateEventTx to be called")
	}
	if store.poolCallCount != 200 {
		t.Fatalf("expected 200 CreateActiveEventPoolTx calls, got %d", store.poolCallCount)
	}

	const expectedSeedAmount int64 = 1000
	seedCounts := map[string]int{}
	for _, call := range store.poolCalls {
		if call.Amount == expectedSeedAmount {
			seedCounts[call.Side]++
			if call.Bucket != 0 {
				t.Fatalf("expected seeded bucket 0, got %d", call.Bucket)
			}
		} else if call.Amount != 0 {
			t.Fatalf("expected non-seed buckets to be zero, got %d", call.Amount)
		}
	}
	if len(seedCounts) != 2 || seedCounts["A"] != 1 || seedCounts["B"] != 1 {
		t.Fatalf("expected exactly one seeded bucket per side, got %#v", seedCounts)
	}

	if store.createEventArg.SideAColor != "#ef4444" {
		t.Fatalf("expected default Side A color, got %s", store.createEventArg.SideAColor)
	}
	if store.createEventArg.SideBColor != "#3b82f6" {
		t.Fatalf("expected default Side B color, got %s", store.createEventArg.SideBColor)
	}
}

func TestAdminCreateEventAppliesTeamColorOverrides(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &adminFakeStore{event: sqlc.Event{ID: 1}}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	form := url.Values{}
	form.Set("name", "Color Override Event")
	form.Set("sport", "nfl")
	form.Set("start_time", time.Now().Format(time.RFC3339))
	form.Set("end_time", time.Now().Add(time.Hour).Format(time.RFC3339))
	form.Set("sideA", "New England Patriots")
	form.Set("sideB", "Miami Dolphins")
	form.Set("sideAColor", "#ffffff")
	form.Set("sideBColor", "#000000")

	c.Request, _ = http.NewRequest(http.MethodPost, "/admin/event", strings.NewReader(form.Encode()))
	c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	routes.AdminCreateEvent(c, store)

	if store.createEventArg.SideAColor != "#002244" {
		t.Fatalf("expected Patriots color override, got %s", store.createEventArg.SideAColor)
	}
	if store.createEventArg.SideBColor != "#008e97" {
		t.Fatalf("expected Dolphins color override, got %s", store.createEventArg.SideBColor)
	}
}

func TestAdminCreateEventMissingFields(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &adminFakeStore{}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	c.Request, _ = http.NewRequest(http.MethodPost, "/admin/event", nil)
	c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	routes.AdminCreateEvent(c, store)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp["error"] != "missing required fields" {
		t.Fatalf("unexpected error message: %v", resp["error"])
	}
}

func TestAdminCreateEventInvalidEndTime(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &adminFakeStore{}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	form := url.Values{}
	form.Set("name", "Test Event")
	form.Set("sport", "nfl")
	form.Set("start_time", time.Now().Format(time.RFC3339))
	form.Set("end_time", "bad-time")
	form.Set("sideA", "A")
	form.Set("sideB", "B")

	c.Request, _ = http.NewRequest(http.MethodPost, "/admin/event", strings.NewReader(form.Encode()))
	c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	routes.AdminCreateEvent(c, store)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp["error"] != "invalid end time" {
		t.Fatalf("unexpected error message: %v", resp["error"])
	}
}

func TestAdminCreateEventPoolError(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &adminFakeStore{event: sqlc.Event{ID: 1}, poolErr: errors.New("failed to create side totals")}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	form := url.Values{}
	form.Set("name", "Test Event")
	form.Set("sport", "nfl")
	form.Set("start_time", time.Now().Format(time.RFC3339))
	form.Set("end_time", time.Now().Add(time.Hour).Format(time.RFC3339))
	form.Set("sideA", "A")
	form.Set("sideB", "B")

	c.Request, _ = http.NewRequest(http.MethodPost, "/admin/event", strings.NewReader(form.Encode()))
	c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	routes.AdminCreateEvent(c, store)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", w.Code)
	}
	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp["error"] != "failed to create side totals" {
		t.Fatalf("unexpected error message: %v", resp["error"])
	}
	if store.poolCallCount != 1 {
		t.Fatalf("expected first pool creation to fail")
	}
}

func TestAdminPayoutEventSuccess(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &payoutFakeStore{}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	form := url.Values{}
	form.Set("event_id", "1")
	form.Set("winner", "A")

	c.Request, _ = http.NewRequest(http.MethodPost, "/admin/payout", strings.NewReader(form.Encode()))
	c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	routes.AdminPayoutEvent(c, store)
	res := w.Result()

	if loc := res.Header.Get("Location"); loc != "/admin" {
		t.Fatalf("expected redirect to /admin, got %s", loc)
	}
	if !store.called {
		t.Fatalf("expected PayoutEvent to be called")
	}
	if store.eventID != 1 || store.winner != "A" {
		t.Fatalf("unexpected arguments: id=%d winner=%s", store.eventID, store.winner)
	}
}

func TestAdminPayoutEventMissingFields(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &payoutFakeStore{}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	c.Request, _ = http.NewRequest(http.MethodPost, "/admin/payout", nil)
	c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	routes.AdminPayoutEvent(c, store)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp["error"] != "missing required fields" {
		t.Fatalf("unexpected error message: %v", resp["error"])
	}
	if store.called {
		t.Fatalf("PayoutEvent should not be called on missing fields")
	}
}

func TestAdminPayoutEventInvalidEventID(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &payoutFakeStore{}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	form := url.Values{}
	form.Set("event_id", "abc")
	form.Set("winner", "A")

	c.Request, _ = http.NewRequest(http.MethodPost, "/admin/payout", strings.NewReader(form.Encode()))
	c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	routes.AdminPayoutEvent(c, store)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp["error"] != "invalid event id" {
		t.Fatalf("unexpected error message: %v", resp["error"])
	}
	if store.called {
		t.Fatalf("PayoutEvent should not be called on invalid event id")
	}
}

func TestAdminPayoutEventStoreError(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &payoutFakeStore{err: errors.New("boom")}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	form := url.Values{}
	form.Set("event_id", "1")
	form.Set("winner", "A")

	c.Request, _ = http.NewRequest(http.MethodPost, "/admin/payout", strings.NewReader(form.Encode()))
	c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	routes.AdminPayoutEvent(c, store)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", w.Code)
	}
	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp["error"] != "failed to payout event" {
		t.Fatalf("unexpected error message: %v", resp["error"])
	}
	if !store.called {
		t.Fatalf("expected PayoutEvent to be called")
	}
}

func TestAdminPayoutEventInvalidSide(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &payoutFakeStore{err: dbpkg.ErrInvalidWinnerSide}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	form := url.Values{}
	form.Set("event_id", "1")
	form.Set("winner", "C")

	c.Request, _ = http.NewRequest(http.MethodPost, "/admin/payout", strings.NewReader(form.Encode()))
	c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	routes.AdminPayoutEvent(c, store)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp["error"] != "invalid winner side" {
		t.Fatalf("unexpected error message: %v", resp["error"])
	}
	if !store.called {
		t.Fatalf("expected PayoutEvent to be called")
	}
}

func TestAdminPayoutEventAlreadyPaid(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &payoutFakeStore{err: dbpkg.ErrEventAlreadyPaidOut}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	form := url.Values{}
	form.Set("event_id", "1")
	form.Set("winner", "A")

	c.Request, _ = http.NewRequest(http.MethodPost, "/admin/payout", strings.NewReader(form.Encode()))
	c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	routes.AdminPayoutEvent(c, store)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp["error"] != "event already paid out" {
		t.Fatalf("unexpected error message: %v", resp["error"])
	}
	if !store.called {
		t.Fatalf("expected PayoutEvent to be called")
	}
}
