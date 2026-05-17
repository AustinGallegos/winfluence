package sqlc_test

import (
	"context"
	"database/sql"
	"github.com/AustinGallegos/Parimutuel/backend/internal/testdb"
	"testing"
	"time"

	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
)

func TestCreateVerificationToken(t *testing.T) {
	t.Parallel()

	db, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	q := sqlc.New(db)

	user, err := q.CreateUser(ctx, sqlc.CreateUserParams{Username: "alice", Email: "alice@example.com", Password: "pw", IsAdmin: false, IsVerified: false})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	token := "tok"
	if err := q.CreateVerificationToken(ctx, sqlc.CreateVerificationTokenParams{Token: token, UserID: user.ID}); err != nil {
		t.Fatalf("create token: %v", err)
	}

	vt, err := q.GetVerificationToken(ctx, token)
	if err != nil {
		t.Fatalf("get token: %v", err)
	}
	if vt.Token != token {
		t.Fatalf("expected token %s got %s", token, vt.Token)
	}
	if vt.UserID != user.ID {
		t.Fatalf("expected user %d got %d", user.ID, vt.UserID)
	}
	if d := time.Until(vt.ExpiresAt); d < 14*time.Minute || d > 16*time.Minute {
		t.Fatalf("expected expiration about 15 minutes, got %v", d)
	}
}

func TestGetVerificationToken_Expired(t *testing.T) {
	t.Parallel()

	db, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	q := sqlc.New(db)

	user, err := q.CreateUser(ctx, sqlc.CreateUserParams{Username: "alice", Email: "alice@example.com", Password: "pw", IsAdmin: false, IsVerified: false})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	token := "tok"
	if err := q.CreateVerificationToken(ctx, sqlc.CreateVerificationTokenParams{Token: token, UserID: user.ID}); err != nil {
		t.Fatalf("create token: %v", err)
	}

	if _, err := db.ExecContext(ctx, "UPDATE verification_tokens SET expires_at = now() - interval '1 hour' WHERE token = $1", token); err != nil {
		t.Fatalf("expire token: %v", err)
	}

	if _, err := q.GetVerificationToken(ctx, token); err == nil {
		t.Fatalf("expected error retrieving expired token")
	} else if err != sql.ErrNoRows {
		t.Fatalf("expected sql.ErrNoRows, got %v", err)
	}
}

func TestDeleteVerificationToken(t *testing.T) {
	t.Parallel()

	db, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	q := sqlc.New(db)

	user, err := q.CreateUser(ctx, sqlc.CreateUserParams{Username: "alice", Email: "alice@example.com", Password: "pw", IsAdmin: false, IsVerified: false})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	token := "tok"
	if err := q.CreateVerificationToken(ctx, sqlc.CreateVerificationTokenParams{Token: token, UserID: user.ID}); err != nil {
		t.Fatalf("create token: %v", err)
	}

	if err := q.DeleteVerificationToken(ctx, token); err != nil {
		t.Fatalf("delete token: %v", err)
	}

	if _, err := q.GetVerificationToken(ctx, token); err == nil {
		t.Fatalf("expected error getting deleted token")
	} else if err != sql.ErrNoRows {
		t.Fatalf("expected sql.ErrNoRows, got %v", err)
	}
}

func TestGetVerificationToken_NotFound(t *testing.T) {
	t.Parallel()

	db, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	q := sqlc.New(db)

	if _, err := q.GetVerificationToken(ctx, "missing"); err == nil {
		t.Fatalf("expected error for missing token")
	} else if err != sql.ErrNoRows {
		t.Fatalf("expected sql.ErrNoRows, got %v", err)
	}
}
