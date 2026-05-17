package sqlc_test

import (
	"context"
	"database/sql"
	"errors"
	"github.com/AustinGallegos/Parimutuel/backend/internal/testdb"
	"testing"
	"time"

	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"

	"github.com/lib/pq"
)

func TestCreateBet(t *testing.T) {
	t.Parallel()

	db, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	queries := sqlc.New(db)

	user, err := queries.CreateUser(ctx, sqlc.CreateUserParams{Username: "alice", Email: "alice@example.com", Password: "pw", IsAdmin: false, IsVerified: true})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	event, err := queries.CreateEvent(ctx, sqlc.CreateEventParams{Name: "match", StartTime: time.Now(), EndTime: time.Now().Add(time.Hour), Sport: "nfl", SideA: "red", SideB: "blue"})
	if err != nil {
		t.Fatalf("create event: %v", err)
	}

	t.Run("valid", func(t *testing.T) {
		bet, err := queries.CreateBet(ctx, sqlc.CreateBetParams{
			UserID: user.ID, EventID: event.ID, Side: "red", Amount: 10, OddsSnapshotID: sql.NullInt32{},
		})
		if err != nil {
			t.Fatalf("create bet: %v", err)
		}
		if bet.UserID != user.ID {
			t.Errorf("expected user %d got %d", user.ID, bet.UserID)
		}
	})

	t.Run("negative amount", func(t *testing.T) {
		_, err := queries.CreateBet(ctx, sqlc.CreateBetParams{
			UserID: user.ID, EventID: event.ID, Side: "red", Amount: -1, OddsSnapshotID: sql.NullInt32{},
		})
		if err == nil {
			t.Fatalf("expected error for negative amount")
		}
		var pqErr *pq.Error
		if !errors.As(err, &pqErr) || pqErr.Code != "23514" {
			t.Fatalf("expected check constraint violation got %v", err)
		}
	})

	t.Run("nonexistent user", func(t *testing.T) {
		_, err := queries.CreateBet(ctx, sqlc.CreateBetParams{
			UserID: user.ID + 9999, EventID: event.ID, Side: "red", Amount: 10, OddsSnapshotID: sql.NullInt32{},
		})
		if err == nil {
			t.Fatalf("expected foreign key violation for user")
		}
		var pqErr *pq.Error
		if !errors.As(err, &pqErr) || pqErr.Code != "23503" {
			t.Fatalf("expected foreign key violation got %v", err)
		}
	})

	t.Run("nonexistent event", func(t *testing.T) {
		_, err := queries.CreateBet(ctx, sqlc.CreateBetParams{
			UserID: user.ID, EventID: event.ID + 9999, Side: "red", Amount: 10, OddsSnapshotID: sql.NullInt32{},
		})
		if err == nil {
			t.Fatalf("expected foreign key violation for event")
		}
		var pqErr *pq.Error
		if !errors.As(err, &pqErr) || pqErr.Code != "23503" {
			t.Fatalf("expected foreign key violation got %v", err)
		}
	})
}

func TestGetBetsByUserEvent(t *testing.T) {
	t.Parallel()

	db, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	q := sqlc.New(db)

	user, err := q.CreateUser(ctx, sqlc.CreateUserParams{Username: "alice", Email: "alice@example.com", Password: "pw", IsAdmin: false, IsVerified: true})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	event, err := q.CreateEvent(ctx, sqlc.CreateEventParams{Name: "match", StartTime: time.Now(), EndTime: time.Now().Add(time.Hour), Sport: "nfl", SideA: "red", SideB: "blue"})
	if err != nil {
		t.Fatalf("create event: %v", err)
	}
	_, err = q.CreateBet(ctx, sqlc.CreateBetParams{UserID: user.ID, EventID: event.ID, Side: "red", Amount: 10, OddsSnapshotID: sql.NullInt32{}})
	if err != nil {
		t.Fatalf("create bet: %v", err)
	}

	bets, err := q.GetBetsByUserEvent(ctx, sqlc.GetBetsByUserEventParams{UserID: user.ID, EventID: event.ID})
	if err != nil {
		t.Fatalf("get bets: %v", err)
	}
	if len(bets) != 1 {
		t.Fatalf("expected 1 bet got %d", len(bets))
	}

	other, err := q.CreateUser(ctx, sqlc.CreateUserParams{Username: "bob", Email: "bob@example.com", Password: "pw", IsAdmin: false, IsVerified: true})
	if err != nil {
		t.Fatalf("create other user: %v", err)
	}
	none, err := q.GetBetsByUserEvent(ctx, sqlc.GetBetsByUserEventParams{UserID: other.ID, EventID: event.ID})
	if err != nil {
		t.Fatalf("get bets other: %v", err)
	}
	if len(none) != 0 {
		t.Fatalf("expected 0 bets got %d", len(none))
	}
}

func TestListBetsByEventSide(t *testing.T) {
	t.Parallel()

	db, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	q := sqlc.New(db)

	user1, err := q.CreateUser(ctx, sqlc.CreateUserParams{Username: "alice", Email: "alice@example.com", Password: "pw", IsAdmin: false, IsVerified: true})
	if err != nil {
		t.Fatalf("create user1: %v", err)
	}
	user2, err := q.CreateUser(ctx, sqlc.CreateUserParams{Username: "bob", Email: "bob@example.com", Password: "pw", IsAdmin: false, IsVerified: true})
	if err != nil {
		t.Fatalf("create user2: %v", err)
	}
	event, err := q.CreateEvent(ctx, sqlc.CreateEventParams{Name: "match", StartTime: time.Now(), EndTime: time.Now().Add(time.Hour), Sport: "nfl", SideA: "red", SideB: "blue"})
	if err != nil {
		t.Fatalf("create event: %v", err)
	}

	if _, err := q.CreateBet(ctx, sqlc.CreateBetParams{UserID: user1.ID, EventID: event.ID, Side: "red", Amount: 10, OddsSnapshotID: sql.NullInt32{}}); err != nil {
		t.Fatalf("create red bet1: %v", err)
	}
	if _, err := q.CreateBet(ctx, sqlc.CreateBetParams{UserID: user2.ID, EventID: event.ID, Side: "red", Amount: 5, OddsSnapshotID: sql.NullInt32{}}); err != nil {
		t.Fatalf("create red bet2: %v", err)
	}
	if _, err := q.CreateBet(ctx, sqlc.CreateBetParams{UserID: user1.ID, EventID: event.ID, Side: "blue", Amount: 7, OddsSnapshotID: sql.NullInt32{}}); err != nil {
		t.Fatalf("create blue bet: %v", err)
	}

	reds, err := q.ListBetsByEventSide(ctx, sqlc.ListBetsByEventSideParams{EventID: event.ID, Side: "red"})
	if err != nil {
		t.Fatalf("list red bets: %v", err)
	}
	if len(reds) != 2 {
		t.Fatalf("expected 2 red bets got %d", len(reds))
	}
	for _, b := range reds {
		if b.Side != "red" {
			t.Fatalf("expected side red got %s", b.Side)
		}
	}

	blues, err := q.ListBetsByEventSide(ctx, sqlc.ListBetsByEventSideParams{EventID: event.ID, Side: "blue"})
	if err != nil {
		t.Fatalf("list blue bets: %v", err)
	}
	if len(blues) != 1 {
		t.Fatalf("expected 1 blue bet got %d", len(blues))
	}
	if blues[0].Side != "blue" {
		t.Fatalf("expected side blue got %s", blues[0].Side)
	}
}
