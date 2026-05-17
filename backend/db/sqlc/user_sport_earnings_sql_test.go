package sqlc_test

import (
	"context"
	"github.com/AustinGallegos/Parimutuel/backend/internal/testdb"
	"testing"

	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
)

func TestAddUserSportEarnings(t *testing.T) {
	t.Parallel()

	db, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	q := sqlc.New(db)

	user, err := q.CreateUser(ctx, sqlc.CreateUserParams{Username: "alice", Email: "alice@example.com", Password: "pw", IsAdmin: false, IsVerified: true})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	earning, err := q.AddUserSportEarnings(ctx, sqlc.AddUserSportEarningsParams{UserID: user.ID, Sport: "soccer", Earnings: 100})
	if err != nil {
		t.Fatalf("add earnings: %v", err)
	}
	if earning.Earnings != 100 {
		t.Fatalf("expected earnings 100 got %d", earning.Earnings)
	}

	earning, err = q.AddUserSportEarnings(ctx, sqlc.AddUserSportEarningsParams{UserID: user.ID, Sport: "soccer", Earnings: 50})
	if err != nil {
		t.Fatalf("add earnings again: %v", err)
	}
	if earning.Earnings != 150 {
		t.Fatalf("expected accumulated earnings 150 got %d", earning.Earnings)
	}

	earning, err = q.AddUserSportEarnings(ctx, sqlc.AddUserSportEarningsParams{UserID: user.ID, Sport: "basketball", Earnings: 200})
	if err != nil {
		t.Fatalf("add earnings new sport: %v", err)
	}
	if earning.Earnings != 200 {
		t.Fatalf("expected basketball earnings 200 got %d", earning.Earnings)
	}
}

func TestGetUserSportEarningsRank(t *testing.T) {
	t.Parallel()

	db, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	q := sqlc.New(db)

	alice, err := q.CreateUser(ctx, sqlc.CreateUserParams{Username: "alice", Email: "alice@example.com", Password: "pw", IsAdmin: false, IsVerified: true})
	if err != nil {
		t.Fatalf("create alice: %v", err)
	}
	bob, err := q.CreateUser(ctx, sqlc.CreateUserParams{Username: "bob", Email: "bob@example.com", Password: "pw", IsAdmin: false, IsVerified: true})
	if err != nil {
		t.Fatalf("create bob: %v", err)
	}
	carol, err := q.CreateUser(ctx, sqlc.CreateUserParams{Username: "carol", Email: "carol@example.com", Password: "pw", IsAdmin: false, IsVerified: true})
	if err != nil {
		t.Fatalf("create carol: %v", err)
	}

	if _, err := q.AddUserSportEarnings(ctx, sqlc.AddUserSportEarningsParams{UserID: bob.ID, Sport: "soccer", Earnings: 300}); err != nil {
		t.Fatalf("bob soccer earnings: %v", err)
	}
	if _, err := q.AddUserSportEarnings(ctx, sqlc.AddUserSportEarningsParams{UserID: alice.ID, Sport: "soccer", Earnings: 150}); err != nil {
		t.Fatalf("alice soccer earnings: %v", err)
	}
	if _, err := q.AddUserSportEarnings(ctx, sqlc.AddUserSportEarningsParams{UserID: carol.ID, Sport: "soccer", Earnings: 50}); err != nil {
		t.Fatalf("carol soccer earnings: %v", err)
	}

	if _, err := q.AddUserSportEarnings(ctx, sqlc.AddUserSportEarningsParams{UserID: alice.ID, Sport: "basketball", Earnings: 400}); err != nil {
		t.Fatalf("alice basketball earnings: %v", err)
	}
	if _, err := q.AddUserSportEarnings(ctx, sqlc.AddUserSportEarningsParams{UserID: bob.ID, Sport: "basketball", Earnings: 100}); err != nil {
		t.Fatalf("bob basketball earnings: %v", err)
	}

	rank, err := q.GetUserSportEarningsRank(ctx, sqlc.GetUserSportEarningsRankParams{UserID: bob.ID, Sport: "soccer"})
	if err != nil {
		t.Fatalf("get bob soccer rank: %v", err)
	}
	if rank != 1 {
		t.Fatalf("expected bob soccer rank 1 got %d", rank)
	}

	rank, err = q.GetUserSportEarningsRank(ctx, sqlc.GetUserSportEarningsRankParams{UserID: alice.ID, Sport: "soccer"})
	if err != nil {
		t.Fatalf("get alice soccer rank: %v", err)
	}
	if rank != 2 {
		t.Fatalf("expected alice soccer rank 2 got %d", rank)
	}

	rank, err = q.GetUserSportEarningsRank(ctx, sqlc.GetUserSportEarningsRankParams{UserID: carol.ID, Sport: "soccer"})
	if err != nil {
		t.Fatalf("get carol soccer rank: %v", err)
	}
	if rank != 3 {
		t.Fatalf("expected carol soccer rank 3 got %d", rank)
	}

	rank, err = q.GetUserSportEarningsRank(ctx, sqlc.GetUserSportEarningsRankParams{UserID: alice.ID, Sport: "basketball"})
	if err != nil {
		t.Fatalf("get alice basketball rank: %v", err)
	}
	if rank != 1 {
		t.Fatalf("expected alice basketball rank 1 got %d", rank)
	}

	rank, err = q.GetUserSportEarningsRank(ctx, sqlc.GetUserSportEarningsRankParams{UserID: bob.ID, Sport: "basketball"})
	if err != nil {
		t.Fatalf("get bob basketball rank: %v", err)
	}
	if rank != 2 {
		t.Fatalf("expected bob basketball rank 2 got %d", rank)
	}
}
