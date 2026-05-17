package sqlc_test

import (
	"context"
	"database/sql"
	"github.com/AustinGallegos/Parimutuel/backend/internal/testdb"
	"testing"
	"time"

	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
)

func TestListActiveEventPoolTotals(t *testing.T) {
	t.Parallel()

	db, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	q := sqlc.New(db)

	event, err := q.CreateEvent(ctx, sqlc.CreateEventParams{Name: "pool", StartTime: time.Now(), EndTime: time.Now().Add(time.Hour), Sport: "nfl", SideA: "red", SideB: "blue"})
	if err != nil {
		t.Fatalf("create event: %v", err)
	}
	totals, err := q.ListActiveEventPoolTotals(ctx, event.ID)
	if err != nil {
		t.Fatalf("list empty: %v", err)
	}
	if len(totals) != 0 {
		t.Fatalf("expected 0 totals got %d", len(totals))
	}
	_, err = q.CreateActiveEventPool(ctx, sqlc.CreateActiveEventPoolParams{EventID: event.ID, Side: "red", Bucket: 0, Amount: 5})
	if err != nil {
		t.Fatalf("create total red: %v", err)
	}
	_, err = q.CreateActiveEventPool(ctx, sqlc.CreateActiveEventPoolParams{EventID: event.ID, Side: "blue", Bucket: 0, Amount: 7})
	if err != nil {
		t.Fatalf("create total blue: %v", err)
	}
	totals, err = q.ListActiveEventPoolTotals(ctx, event.ID)
	if err != nil {
		t.Fatalf("list totals: %v", err)
	}
	if len(totals) != 2 {
		t.Fatalf("expected 2 totals got %d", len(totals))
	}
}

func TestCreateActiveEventPool(t *testing.T) {
	t.Parallel()

	db, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	q := sqlc.New(db)

	event, err := q.CreateEvent(ctx, sqlc.CreateEventParams{Name: "pool", StartTime: time.Now(), EndTime: time.Now().Add(time.Hour), Sport: "nfl", SideA: "red", SideB: "blue"})
	if err != nil {
		t.Fatalf("create event: %v", err)
	}
	total, err := q.CreateActiveEventPool(ctx, sqlc.CreateActiveEventPoolParams{
		EventID: event.ID,
		Side:    "red",
		Bucket:  0,
		Amount:  5,
	})
	if err != nil {
		t.Fatalf("create total: %v", err)
	}
	if total.EventID != event.ID {
		t.Fatalf("expected event id %d got %d", event.ID, total.EventID)
	}
	if total.Side != "red" {
		t.Fatalf("expected side red got %s", total.Side)
	}
	if total.Amount != 5 {
		t.Fatalf("expected amount 5 got %d", total.Amount)
	}
}

func TestAddActiveEventPool(t *testing.T) {
	t.Parallel()

	t.Run("no existing total", func(t *testing.T) {
		t.Parallel()

		db, cleanup := testdb.SetupTestDB(t)
		defer cleanup()

		ctx := context.Background()
		q := sqlc.New(db)

		event, err := q.CreateEvent(ctx, sqlc.CreateEventParams{Name: "pool", StartTime: time.Now(), EndTime: time.Now().Add(time.Hour), Sport: "nfl", SideA: "red", SideB: "blue"})
		if err != nil {
			t.Fatalf("create event: %v", err)
		}

		_, err = q.AddActiveEventPool(ctx, sqlc.AddActiveEventPoolParams{
			EventID: event.ID,
			Side:    "red",
			Bucket:  0,
			Amount:  3,
		})
		if err != sql.ErrNoRows {
			t.Fatalf("expected sql.ErrNoRows got %v", err)
		}
	})

	t.Run("increments existing total", func(t *testing.T) {
		t.Parallel()

		db, cleanup := testdb.SetupTestDB(t)
		defer cleanup()

		ctx := context.Background()
		q := sqlc.New(db)

		event, err := q.CreateEvent(ctx, sqlc.CreateEventParams{Name: "pool", StartTime: time.Now(), EndTime: time.Now().Add(time.Hour), Sport: "nfl", SideA: "red", SideB: "blue"})
		if err != nil {
			t.Fatalf("create event: %v", err)
		}
		_, err = q.CreateActiveEventPool(ctx, sqlc.CreateActiveEventPoolParams{
			EventID: event.ID,
			Side:    "red",
			Bucket:  0,
			Amount:  5,
		})
		if err != nil {
			t.Fatalf("create initial total: %v", err)
		}

		total, err := q.AddActiveEventPool(ctx, sqlc.AddActiveEventPoolParams{
			EventID: event.ID,
			Side:    "red",
			Bucket:  0,
			Amount:  3,
		})
		if err != nil {
			t.Fatalf("add amount: %v", err)
		}
		expected := int64(8)
		if total.Amount != expected {
			t.Fatalf("expected amount %d got %d", expected, total.Amount)
		}
		if total.EventID != event.ID {
			t.Fatalf("expected event id %d got %d", event.ID, total.EventID)
		}
		if total.Side != "red" {
			t.Fatalf("expected side red got %s", total.Side)
		}
	})
}
