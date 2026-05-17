package sqlc_test

import (
	"context"
	"database/sql"
	"github.com/AustinGallegos/Parimutuel/backend/internal/testdb"
	"testing"
	"time"

	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
)

func TestCreateSession(t *testing.T) {
	t.Parallel()

	db, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	q := sqlc.New(db)

	user, err := q.CreateUser(ctx, sqlc.CreateUserParams{Username: "alice", Email: "alice@example.com", Password: "pw", IsAdmin: false, IsVerified: true})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	token := "tok"
	session, err := q.CreateSession(ctx, sqlc.CreateSessionParams{UserID: user.ID, Token: token, CsrfToken: "csrf"})
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	if session.Token != token {
		t.Fatalf("expected token %s got %s", token, session.Token)
	}
	if session.UserID != user.ID {
		t.Fatalf("expected user %d got %d", user.ID, session.UserID)
	}
	if time.Until(session.ExpiresAt) <= 0 {
		t.Fatalf("expected expiration in future, got %s", session.ExpiresAt)
	}
}

func TestGetSession(t *testing.T) {
	t.Parallel()

	db, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	q := sqlc.New(db)

	user, err := q.CreateUser(ctx, sqlc.CreateUserParams{Username: "alice", Email: "alice@example.com", Password: "pw", IsAdmin: false, IsVerified: true})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	session, err := q.CreateSession(ctx, sqlc.CreateSessionParams{UserID: user.ID, Token: "tok", CsrfToken: "csrf"})
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	got, err := q.GetSession(ctx, session.Token)
	if err != nil {
		t.Fatalf("get session: %v", err)
	}
	if got.ID != session.ID {
		t.Fatalf("expected id %d got %d", session.ID, got.ID)
	}
}

func TestGetExpiredSession(t *testing.T) {
	t.Parallel()

	db, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	q := sqlc.New(db)

	user, err := q.CreateUser(ctx, sqlc.CreateUserParams{Username: "alice", Email: "alice@example.com", Password: "pw", IsAdmin: false, IsVerified: true})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	session, err := q.CreateSession(ctx, sqlc.CreateSessionParams{UserID: user.ID, Token: "tok", CsrfToken: "csrf"})
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	if _, err := db.ExecContext(ctx, "UPDATE sessions SET expires_at = now() - interval '1 hour' WHERE id = $1", session.ID); err != nil {
		t.Fatalf("expire session: %v", err)
	}

	if _, err := q.GetSession(ctx, session.Token); err == nil {
		t.Fatalf("expected error retrieving expired session")
	} else if err != sql.ErrNoRows {
		t.Fatalf("expected sql.ErrNoRows, got %v", err)
	}
}

func TestDeleteSession(t *testing.T) {
	t.Parallel()

	db, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	q := sqlc.New(db)

	user, err := q.CreateUser(ctx, sqlc.CreateUserParams{Username: "alice", Email: "alice@example.com", Password: "pw", IsAdmin: false, IsVerified: true})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	session, err := q.CreateSession(ctx, sqlc.CreateSessionParams{UserID: user.ID, Token: "tok", CsrfToken: "csrf"})
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	if err := q.DeleteSession(ctx, session.Token); err != nil {
		t.Fatalf("delete session: %v", err)
	}

	if _, err := q.GetSession(ctx, session.Token); err == nil {
		t.Fatalf("expected error getting deleted session")
	} else if err != sql.ErrNoRows {
		t.Fatalf("expected sql.ErrNoRows, got %v", err)
	}
}

func TestDeleteExpiredSessions(t *testing.T) {
	t.Parallel()

	db, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	q := sqlc.New(db)

	user, err := q.CreateUser(ctx, sqlc.CreateUserParams{Username: "alice", Email: "alice@example.com", Password: "pw", IsAdmin: false, IsVerified: true})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	active, err := q.CreateSession(ctx, sqlc.CreateSessionParams{UserID: user.ID, Token: "active", CsrfToken: "csrf"})
	if err != nil {
		t.Fatalf("create active session: %v", err)
	}

	expired, err := q.CreateSession(ctx, sqlc.CreateSessionParams{UserID: user.ID, Token: "expired", CsrfToken: "csrf"})
	if err != nil {
		t.Fatalf("create expired session: %v", err)
	}

	if _, err := db.ExecContext(ctx, "UPDATE sessions SET expires_at = now() - interval '1 hour' WHERE id = $1", expired.ID); err != nil {
		t.Fatalf("expire session: %v", err)
	}

	if err := q.DeleteExpiredSessions(ctx); err != nil {
		t.Fatalf("delete expired sessions: %v", err)
	}

	if _, err := q.GetSession(ctx, "expired"); err == nil {
		t.Fatalf("expected error retrieving expired session")
	} else if err != sql.ErrNoRows {
		t.Fatalf("expected sql.ErrNoRows, got %v", err)
	}

	if _, err := q.GetSession(ctx, active.Token); err != nil {
		t.Fatalf("get active session: %v", err)
	}
}
