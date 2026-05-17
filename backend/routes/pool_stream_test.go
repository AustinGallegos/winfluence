package routes_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
	"github.com/AustinGallegos/Parimutuel/backend/realtime"
	"github.com/AustinGallegos/Parimutuel/backend/routes"

	"github.com/gin-gonic/gin"
)

type poolFakeQueries struct {
	event            sqlc.Event
	eventErr         error
	activeTotals     []sqlc.ListActiveEventPoolTotalsRow
	activeTotalsErr  error
	settledTotals    []sqlc.ListEventPoolTotalsRow
	getEventFn       func(ctx context.Context, id int32) (sqlc.Event, error)
	getActiveEventFn func(ctx context.Context, sport string) (sqlc.Event, error)
}

func (f *poolFakeQueries) GetActiveEvent(ctx context.Context, sport string) (sqlc.Event, error) {
	if f.getActiveEventFn != nil {
		return f.getActiveEventFn(ctx, sport)
	}
	return f.event, f.eventErr
}
func (f *poolFakeQueries) GetEvent(ctx context.Context, id int32) (sqlc.Event, error) {
	if f.getEventFn != nil {
		return f.getEventFn(ctx, id)
	}
	return f.event, f.eventErr
}
func (f *poolFakeQueries) ListActiveEventPoolTotals(ctx context.Context, eventID int32) ([]sqlc.ListActiveEventPoolTotalsRow, error) {
	return f.activeTotals, f.activeTotalsErr
}
func (f *poolFakeQueries) ListEventPoolTotals(ctx context.Context, eventID int32) ([]sqlc.ListEventPoolTotalsRow, error) {
	return f.settledTotals, nil
}

type signalRecorder struct {
	*httptest.ResponseRecorder
	wrote chan struct{}
	once  sync.Once
}

func newSignalRecorder() *signalRecorder {
	return &signalRecorder{
		ResponseRecorder: httptest.NewRecorder(),
		wrote:            make(chan struct{}),
	}
}

func (s *signalRecorder) Write(b []byte) (int, error) {
	s.once.Do(func() { close(s.wrote) })
	return s.ResponseRecorder.Write(b)
}

func (s *signalRecorder) Flush() {}

func makeStreamRequest(path string) (*gin.Context, *signalRecorder, context.CancelFunc) {
	gin.SetMode(gin.TestMode)
	w := newSignalRecorder()
	c, _ := gin.CreateTestContext(w)
	req, _ := http.NewRequest(http.MethodGet, path, nil)
	ctx, cancel := context.WithCancel(req.Context())
	req = req.WithContext(ctx)
	c.Request = req
	return c, w, cancel
}

func parseSSE(t *testing.T, body string) map[string]interface{} {
	t.Helper()
	lines := strings.Split(body, "\n")
	if len(lines) == 0 || !strings.HasPrefix(lines[0], "data: ") {
		t.Fatalf("missing data line: %q", body)
	}
	var resp map[string]interface{}
	if err := json.Unmarshal([]byte(strings.TrimPrefix(lines[0], "data: ")), &resp); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}
	return resp
}

func TestPoolStream_NoActiveEvent(t *testing.T) {
	t.Parallel()
	queries := &poolFakeQueries{eventErr: sql.ErrNoRows}

	notifier := newStubNotifier()

	c, w, cancel := makeStreamRequest("/pool?eventID=1")

	done := make(chan struct{})
	go func() {
		routes.PoolStream(c, queries, notifier)
		close(done)
	}()

	<-done
	cancel()

	var resp map[string]string
	parseResponse(t, w.ResponseRecorder, &resp)
	if resp["error"] != "Event not found" {
		t.Fatalf("unexpected error message: %v", resp["error"])
	}
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, w.Code)
	}
}

func TestPoolStream_Success(t *testing.T) {
	t.Parallel()
	queries := &poolFakeQueries{
		event: sqlc.Event{ID: 1, StartTime: time.Now(), EndTime: time.Now().Add(time.Hour), Winner: sql.NullString{}},
		activeTotals: []sqlc.ListActiveEventPoolTotalsRow{
			{Side: "A", Amount: 100},
			{Side: "B", Amount: 300},
		},
	}

	notifier := newStubNotifier()

	c, w, cancel := makeStreamRequest("/pool?eventID=1")

	done := make(chan struct{})
	go func() {
		routes.PoolStream(c, queries, notifier)
		close(done)
	}()

	<-w.wrote
	cancel()
	<-done

	resp := parseSSE(t, w.Body.String())
	if resp["sideA"] != "A" || resp["sideB"] != "B" {
		t.Fatalf("unexpected sides: %v, %v", resp["sideA"], resp["sideB"])
	}
	if resp["totalA"] != float64(100) || resp["totalB"] != float64(300) {
		t.Fatalf("unexpected totals: %v, %v", resp["totalA"], resp["totalB"])
	}
	if resp["payoutA"] != 4.0 || resp["payoutB"] != 1.33 {
		t.Fatalf("unexpected payouts: %v, %v", resp["payoutA"], resp["payoutB"])
	}
	if resp["totalPool"] != float64(400) {
		t.Fatalf("unexpected total pool: %v", resp["totalPool"])
	}
}

func TestPoolStream_FallbackTotals(t *testing.T) {
	t.Parallel()
	queries := &poolFakeQueries{
		event:           sqlc.Event{ID: 1, StartTime: time.Now(), EndTime: time.Now().Add(time.Hour)},
		activeTotalsErr: errors.New("db error"),
		settledTotals: []sqlc.ListEventPoolTotalsRow{
			{Side: "X", Amount: 100},
			{Side: "Y", Amount: 200},
		},
	}

	notifier := newStubNotifier()

	c, w, cancel := makeStreamRequest("/pool?eventID=1")

	done := make(chan struct{})
	go func() {
		routes.PoolStream(c, queries, notifier)
		close(done)
	}()

	<-w.wrote
	cancel()
	<-done

	resp := parseSSE(t, w.Body.String())
	if resp["sideA"] != "X" || resp["sideB"] != "Y" {
		t.Fatalf("unexpected sides: %v, %v", resp["sideA"], resp["sideB"])
	}
	if resp["totalA"] != float64(100) || resp["totalB"] != float64(200) {
		t.Fatalf("unexpected totals: %v, %v", resp["totalA"], resp["totalB"])
	}
}

func TestPoolStream_UsesEventSideNamesWhenTotalsMissing(t *testing.T) {
	t.Parallel()
	queries := &poolFakeQueries{
		event: sqlc.Event{
			ID:        1,
			StartTime: time.Now(),
			EndTime:   time.Now().Add(time.Hour),
			SideA:     "Alpha",
			SideB:     "Beta",
		},
	}

	notifier := newStubNotifier()

	c, w, cancel := makeStreamRequest("/pool?eventID=1")

	done := make(chan struct{})
	go func() {
		routes.PoolStream(c, queries, notifier)
		close(done)
	}()

	<-w.wrote
	cancel()
	<-done

	resp := parseSSE(t, w.Body.String())
	if resp["sideA"] != "Alpha" || resp["sideB"] != "Beta" {
		t.Fatalf("expected event side names, got %v and %v", resp["sideA"], resp["sideB"])
	}
	if resp["totalPool"] != float64(0) {
		t.Fatalf("expected zero pool for missing totals, got %v", resp["totalPool"])
	}
}

func TestPoolStream_CompletedEventSendsSSE(t *testing.T) {
	t.Parallel()
	now := time.Now()
	queries := &poolFakeQueries{
		event: sqlc.Event{
			ID:        1,
			StartTime: now.Add(-2 * time.Hour),
			EndTime:   now.Add(-time.Hour),
			SideA:     "Team A",
			SideB:     "Team B",
			Winner:    sql.NullString{String: "Team A", Valid: true},
		},
		settledTotals: []sqlc.ListEventPoolTotalsRow{
			{Side: "Team A", Amount: 150},
			{Side: "Team B", Amount: 50},
		},
	}

	notifier := newStubNotifier()

	c, w, cancel := makeStreamRequest("/pool?eventID=1")

	done := make(chan struct{})
	go func() {
		routes.PoolStream(c, queries, notifier)
		close(done)
	}()

	<-w.wrote
	<-done
	cancel()

	if w.Header().Get("Content-Type") != "text/event-stream" {
		t.Fatalf("expected SSE response, got %q", w.Header().Get("Content-Type"))
	}

	resp := parseSSE(t, w.Body.String())
	if resp["sideA"] != "Team A" || resp["sideB"] != "Team B" {
		t.Fatalf("unexpected sides: %v, %v", resp["sideA"], resp["sideB"])
	}
	if resp["totalPool"] != float64(200) {
		t.Fatalf("unexpected total pool: %v", resp["totalPool"])
	}
}

func TestPoolStream_RechecksCompletionDuringStream(t *testing.T) {
	t.Parallel()

	initial := sqlc.Event{
		ID:        1,
		StartTime: time.Now(),
		EndTime:   time.Now().Add(time.Hour),
		SideA:     "Team A",
		SideB:     "Team B",
	}

	var calls int32
	queries := &poolFakeQueries{
		event: initial,
		activeTotals: []sqlc.ListActiveEventPoolTotalsRow{
			{Side: "Team A", Amount: 150},
			{Side: "Team B", Amount: 50},
		},
		getEventFn: func(ctx context.Context, id int32) (sqlc.Event, error) {
			count := atomic.AddInt32(&calls, 1)
			if count > 1 {
				ev := initial
				ev.Winner = sql.NullString{String: "Team A", Valid: true}
				return ev, nil
			}
			return initial, nil
		},
	}

	notifier := newStubNotifier()

	c, w, cancel := makeStreamRequest("/pool?eventID=1")

	done := make(chan struct{})
	go func() {
		routes.PoolStream(c, queries, notifier)
		close(done)
	}()

	select {
	case <-w.wrote:
	case <-time.After(time.Second):
		t.Fatal("stream did not emit initial update")
	}

	notifier.Notify(realtime.EventKey(1))

	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("stream did not close after event completion")
	}

	cancel()

	if got := atomic.LoadInt32(&calls); got < 2 {
		t.Fatalf("expected GetEvent to be called at least twice, got %d", got)
	}

	resp := parseSSE(t, w.Body.String())
	if resp["sideA"] != "Team A" || resp["sideB"] != "Team B" {
		t.Fatalf("unexpected sides: %v, %v", resp["sideA"], resp["sideB"])
	}
	if resp["totalPool"] != float64(200) {
		t.Fatalf("unexpected total pool: %v", resp["totalPool"])
	}
}

func TestPoolStream_InvalidEventID(t *testing.T) {
	t.Parallel()
	queries := &poolFakeQueries{}
	notifier := newStubNotifier()
	c, w, _ := makeStreamRequest("/pool?eventID=bad")
	routes.PoolStream(c, queries, notifier)

	var resp map[string]string
	parseResponse(t, w.ResponseRecorder, &resp)
	if resp["error"] != "Invalid event ID" {
		t.Fatalf("expected error 'Invalid event ID', got %v", resp["error"])
	}
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}
