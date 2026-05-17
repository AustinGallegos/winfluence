package sqlc_test

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/AustinGallegos/Parimutuel/backend/internal/testdb"
	"testing"
	"time"

	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
)

func TestCreateEvent(t *testing.T) {
	t.Parallel()

	db, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	q := sqlc.New(db)

	start := time.Now()
	end := start.Add(time.Hour)
	event, err := q.CreateEvent(ctx, sqlc.CreateEventParams{Name: "event", StartTime: start, EndTime: end, Sport: "nfl", SideA: "A", SideB: "B"})
	if err != nil {
		t.Fatalf("create event: %v", err)
	}
	if event.Name != "event" {
		t.Fatalf("expected name event got %s", event.Name)
	}
	if event.ID == 0 {
		t.Fatalf("expected non-zero id")
	}
}

func TestGetMostRecentEvent(t *testing.T) {
	t.Parallel()

	db, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	q := sqlc.New(db)

	_, err := q.CreateEvent(ctx, sqlc.CreateEventParams{Name: "past1", StartTime: time.Now().Add(-3 * time.Hour), EndTime: time.Now().Add(-2 * time.Hour), Sport: "nfl", SideA: "A", SideB: "B"})
	if err != nil {
		t.Fatalf("create past1: %v", err)
	}
	past2, err := q.CreateEvent(ctx, sqlc.CreateEventParams{Name: "past2", StartTime: time.Now().Add(-2 * time.Hour), EndTime: time.Now().Add(-time.Hour), Sport: "nfl", SideA: "A", SideB: "B"})
	if err != nil {
		t.Fatalf("create past2: %v", err)
	}
	if _, err := q.CreateEvent(ctx, sqlc.CreateEventParams{Name: "future", StartTime: time.Now().Add(time.Hour), EndTime: time.Now().Add(2 * time.Hour), Sport: "nfl", SideA: "A", SideB: "B"}); err != nil {
		t.Fatalf("create future: %v", err)
	}

	last, err := q.GetMostRecentEvent(ctx, "nfl")
	if err != nil {
		t.Fatalf("get most recent: %v", err)
	}
	if last.ID != past2.ID {
		t.Fatalf("expected past2 id %d got %d", past2.ID, last.ID)
	}
}

func TestGetEvent(t *testing.T) {
	t.Parallel()

	db, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	q := sqlc.New(db)

	created, err := q.CreateEvent(ctx, sqlc.CreateEventParams{Name: "match", StartTime: time.Now(), EndTime: time.Now().Add(time.Hour), Sport: "nfl", SideA: "A", SideB: "B"})
	if err != nil {
		t.Fatalf("create event: %v", err)
	}

	fetched, err := q.GetEvent(ctx, created.ID)
	if err != nil {
		t.Fatalf("get event: %v", err)
	}
	if fetched.ID != created.ID {
		t.Fatalf("expected id %d got %d", created.ID, fetched.ID)
	}

	if _, err := q.GetEvent(ctx, created.ID+999); err == nil {
		t.Fatalf("expected error for nonexistent event")
	} else if err != sql.ErrNoRows {
		t.Fatalf("expected sql.ErrNoRows got %v", err)
	}
}

func TestListUpcomingEvents(t *testing.T) {
	t.Parallel()

	db, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	q := sqlc.New(db)

	// past event should not be returned
	if _, err := q.CreateEvent(ctx, sqlc.CreateEventParams{Name: "past", StartTime: time.Now().Add(-2 * time.Hour), EndTime: time.Now().Add(-time.Hour), Sport: "nfl", SideA: "A", SideB: "B"}); err != nil {
		t.Fatalf("create past: %v", err)
	}

	for i := 1; i <= 6; i++ {
		start := time.Now().Add(time.Duration(i) * time.Hour)
		end := start.Add(time.Hour)
		if _, err := q.CreateEvent(ctx, sqlc.CreateEventParams{Name: fmt.Sprintf("future%d", i), StartTime: start, EndTime: end, Sport: "nfl", SideA: "A", SideB: "B"}); err != nil {
			t.Fatalf("create future%d: %v", i, err)
		}
	}

	events, err := q.ListUpcomingEvents(ctx, sqlc.ListUpcomingEventsParams{Sport: "nfl", Market: "", Limit: 10, Offset: 0})
	if err != nil {
		t.Fatalf("list upcoming: %v", err)
	}
	if len(events) != 6 {
		t.Fatalf("expected 6 events got %d", len(events))
	}
	for i, ev := range events {
		expected := fmt.Sprintf("future%d", i+1)
		if ev.Name != expected {
			t.Fatalf("expected %s got %s", expected, ev.Name)
		}
	}
}

func TestListPreviousEvents(t *testing.T) {
	t.Parallel()

	db, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	q := sqlc.New(db)

	// future event should not be returned
	if _, err := q.CreateEvent(ctx, sqlc.CreateEventParams{Name: "future", StartTime: time.Now().Add(time.Hour), EndTime: time.Now().Add(2 * time.Hour), Sport: "nfl", SideA: "A", SideB: "B"}); err != nil {
		t.Fatalf("create future: %v", err)
	}

	// active event should not be returned
	if _, err := q.CreateEvent(ctx, sqlc.CreateEventParams{Name: "active", StartTime: time.Now().Add(-time.Hour), EndTime: time.Now().Add(time.Hour), Sport: "nfl", SideA: "A", SideB: "B"}); err != nil {
		t.Fatalf("create active: %v", err)
	}

	past1, err := q.CreateEvent(ctx, sqlc.CreateEventParams{Name: "past1", StartTime: time.Now().Add(-3 * time.Hour), EndTime: time.Now().Add(-2 * time.Hour), Sport: "nfl", SideA: "A", SideB: "B"})
	if err != nil {
		t.Fatalf("create past1: %v", err)
	}
	past2, err := q.CreateEvent(ctx, sqlc.CreateEventParams{Name: "past2", StartTime: time.Now().Add(-2 * time.Hour), EndTime: time.Now().Add(-time.Hour), Sport: "nfl", SideA: "A", SideB: "B"})
	if err != nil {
		t.Fatalf("create past2: %v", err)
	}

	events, err := q.ListPreviousEvents(ctx, sqlc.ListPreviousEventsParams{Sport: "nfl", Market: "", Limit: 10, Offset: 0})
	if err != nil {
		t.Fatalf("list previous: %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("expected 2 events got %d", len(events))
	}
	if events[0].ID != past2.ID || events[1].ID != past1.ID {
		t.Fatalf("expected events in order past2, past1 got %d, %d", events[0].ID, events[1].ID)
	}
}

func TestSetEventWinner(t *testing.T) {
	t.Parallel()

	db, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	q := sqlc.New(db)

	event, err := q.CreateEvent(ctx, sqlc.CreateEventParams{Name: "match", StartTime: time.Now(), EndTime: time.Now().Add(time.Hour), Sport: "nfl", SideA: "A", SideB: "B"})
	if err != nil {
		t.Fatalf("create event: %v", err)
	}

	err = q.SetEventWinner(ctx, sqlc.SetEventWinnerParams{ID: event.ID, Winner: sql.NullString{String: "red", Valid: true}})
	if err != nil {
		t.Fatalf("set winner: %v", err)
	}

	updated, err := q.GetEvent(ctx, event.ID)
	if err != nil {
		t.Fatalf("get event: %v", err)
	}
	if !updated.Winner.Valid || updated.Winner.String != "red" {
		t.Fatalf("expected winner red got %v", updated.Winner)
	}
}
