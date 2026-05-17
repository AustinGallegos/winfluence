package db_test

import (
	"context"
	"github.com/AustinGallegos/Parimutuel/backend/internal/testdb"
	"testing"
	"time"

	dbpkg "github.com/AustinGallegos/Parimutuel/backend/db"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
)

func TestFinalizeEventPools(t *testing.T) {
	t.Parallel()

	db, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	store := dbpkg.NewStore(db)
	q := store.Queries

	event, err := q.CreateEvent(ctx, sqlc.CreateEventParams{Name: "final", StartTime: time.Now(), EndTime: time.Now(), Sport: "nfl", SideA: "A", SideB: "B"})
	if err != nil {
		t.Fatalf("create event: %v", err)
	}

	if _, err := q.CreateActiveEventPool(ctx, sqlc.CreateActiveEventPoolParams{EventID: event.ID, Side: "A", Bucket: 0, Amount: 10}); err != nil {
		t.Fatalf("create pool: %v", err)
	}
	if _, err := q.CreateActiveEventPool(ctx, sqlc.CreateActiveEventPoolParams{EventID: event.ID, Side: "A", Bucket: 1, Amount: 15}); err != nil {
		t.Fatalf("create pool: %v", err)
	}
	if _, err := q.CreateActiveEventPool(ctx, sqlc.CreateActiveEventPoolParams{EventID: event.ID, Side: "B", Bucket: 0, Amount: 20}); err != nil {
		t.Fatalf("create pool: %v", err)
	}

	if err := store.FinalizeEventPools(ctx, event.ID); err != nil {
		t.Fatalf("finalize: %v", err)
	}

	totals, err := q.ListEventPoolTotals(ctx, event.ID)
	if err != nil {
		t.Fatalf("list totals: %v", err)
	}
	if len(totals) != 2 {
		t.Fatalf("expected 2 totals got %d", len(totals))
	}
	for _, row := range totals {
		switch row.Side {
		case "A":
			if row.Amount != 25 {
				t.Fatalf("side A expected 25 got %d", row.Amount)
			}
		case "B":
			if row.Amount != 20 {
				t.Fatalf("side B expected 20 got %d", row.Amount)
			}
		}
	}

	active, err := q.ListActiveEventPoolTotals(ctx, event.ID)
	if err != nil {
		t.Fatalf("list active: %v", err)
	}
	if len(active) != 0 {
		t.Fatalf("expected no active pools got %d", len(active))
	}
}
