package sqlc_test

import (
	"context"
	"database/sql"
	"errors"
	"github.com/AustinGallegos/Parimutuel/backend/internal/testdb"
	"testing"

	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"

	"github.com/lib/pq"
)

func TestCreateUser(t *testing.T) {
	t.Parallel()

	db, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	q := sqlc.New(db)

	user, err := q.CreateUser(ctx, sqlc.CreateUserParams{Username: "alice", Email: "alice@example.com", Password: "pw", IsAdmin: false, IsVerified: true})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	if user.Username != "alice" {
		t.Fatalf("expected username alice got %s", user.Username)
	}
	if user.IsAdmin {
		t.Fatalf("expected is_admin false got %v", user.IsAdmin)
	}
	if user.Balance != 0 {
		t.Fatalf("expected balance 0 got %d", user.Balance)
	}

	t.Run("duplicate username", func(t *testing.T) {
		_, err := q.CreateUser(ctx, sqlc.CreateUserParams{Username: "alice", Email: "alice@example.com", Password: "pw", IsAdmin: false, IsVerified: true})
		if err == nil {
			t.Fatalf("expected error for duplicate username")
		}
		var pqErr *pq.Error
		if !errors.As(err, &pqErr) {
			t.Fatalf("expected pq.Error got %T", err)
		}
		if pqErr.Code.Name() != "unique_violation" {
			t.Fatalf("expected unique_violation got %s", pqErr.Code.Name())
		}
	})
}

func TestGetUser(t *testing.T) {
	t.Parallel()

	db, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	q := sqlc.New(db)

	created, err := q.CreateUser(ctx, sqlc.CreateUserParams{Username: "alice", Email: "alice@example.com", Password: "pw", IsAdmin: false, IsVerified: true})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	user, err := q.GetUser(ctx, created.ID)
	if err != nil {
		t.Fatalf("get user: %v", err)
	}
	if user.ID != created.ID {
		t.Fatalf("expected id %d got %d", created.ID, user.ID)
	}
	if user.Username != created.Username {
		t.Fatalf("expected username %s got %s", created.Username, user.Username)
	}
	if user.Balance != 0 {
		t.Fatalf("expected balance 0 got %d", user.Balance)
	}
}

func TestGetUser_NotFound(t *testing.T) {
	t.Parallel()

	db, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	q := sqlc.New(db)

	_, err := q.GetUser(ctx, 123)
	if err == nil {
		t.Fatalf("expected error for missing user")
	}
	if err != sql.ErrNoRows {
		t.Fatalf("expected ErrNoRows got %v", err)
	}
}

func TestGetUserByUsername(t *testing.T) {
	t.Parallel()

	db, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	q := sqlc.New(db)

	created, err := q.CreateUser(ctx, sqlc.CreateUserParams{Username: "alice", Email: "alice@example.com", Password: "pw", IsAdmin: false, IsVerified: true})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	user, err := q.GetUserByUsername(ctx, created.Username)
	if err != nil {
		t.Fatalf("get by username: %v", err)
	}
	if user.ID != created.ID {
		t.Fatalf("expected id %d got %d", created.ID, user.ID)
	}
	if user.Username != created.Username {
		t.Fatalf("expected username %s got %s", created.Username, user.Username)
	}
	if user.Balance != 0 {
		t.Fatalf("expected balance 0 got %d", user.Balance)
	}

	_, err = q.GetUserByUsername(ctx, "bob")
	if err == nil {
		t.Fatalf("expected error for missing user")
	}
	if err != sql.ErrNoRows {
		t.Fatalf("expected ErrNoRows got %v", err)
	}
}

func TestCreditUserBalance(t *testing.T) {
	t.Parallel()

	db, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	q := sqlc.New(db)

	user, err := q.CreateUser(ctx, sqlc.CreateUserParams{Username: "alice", Email: "alice@example.com", Password: "pw", IsAdmin: false, IsVerified: true})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	updated, err := q.CreditUserBalance(ctx, sqlc.CreditUserBalanceParams{ID: user.ID, Balance: 50})
	if err != nil {
		t.Fatalf("credit balance: %v", err)
	}
	expected := int64(50)
	if updated.Balance != expected {
		t.Fatalf("expected balance %d got %d", expected, updated.Balance)
	}
}

func TestDebitUserBalanceIfSufficient(t *testing.T) {
	t.Parallel()

	db, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	q := sqlc.New(db)

	user, err := q.CreateUser(ctx, sqlc.CreateUserParams{Username: "alice", Email: "alice@example.com", Password: "pw", IsAdmin: false, IsVerified: true})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	user, err = q.CreditUserBalance(ctx, sqlc.CreditUserBalanceParams{ID: user.ID, Balance: 50})
	if err != nil {
		t.Fatalf("credit balance: %v", err)
	}

	t.Run("success", func(t *testing.T) {
		updated, err := q.DebitUserBalanceIfSufficient(ctx, sqlc.DebitUserBalanceIfSufficientParams{ID: user.ID, Balance: 20})
		if err != nil {
			t.Fatalf("debit balance: %v", err)
		}
		expected := int64(30)
		if updated.Balance != expected {
			t.Fatalf("expected balance %d got %d", expected, updated.Balance)
		}
	})

	t.Run("insufficient funds", func(t *testing.T) {
		_, err := q.DebitUserBalanceIfSufficient(ctx, sqlc.DebitUserBalanceIfSufficientParams{ID: user.ID, Balance: 40})
		if err != sql.ErrNoRows {
			t.Fatalf("expected ErrNoRows got %v", err)
		}

		updated, err := q.GetUser(ctx, user.ID)
		if err != nil {
			t.Fatalf("get user: %v", err)
		}
		expected := int64(30)
		if updated.Balance != expected {
			t.Fatalf("expected balance %d got %d", expected, updated.Balance)
		}
	})
}

func TestUserBalanceNonnegativeConstraint(t *testing.T) {
	t.Parallel()

	db, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	q := sqlc.New(db)

	user, err := q.CreateUser(ctx, sqlc.CreateUserParams{Username: "alice", Email: "alice@example.com", Password: "pw", IsAdmin: false, IsVerified: true})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	_, err = db.ExecContext(ctx, `UPDATE users SET balance = -1 WHERE id = $1`, user.ID)
	if err == nil {
		t.Fatalf("expected constraint violation")
	}

	var pqErr *pq.Error
	if !errors.As(err, &pqErr) {
		t.Fatalf("expected pq.Error got %T", err)
	}
	if pqErr.Code != "23514" {
		t.Fatalf("expected check constraint violation got %v", err)
	}
}
func TestUpdateUsername(t *testing.T) {
	t.Parallel()

	db, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	q := sqlc.New(db)

	user, err := q.CreateUser(ctx, sqlc.CreateUserParams{Username: "alice", Email: "alice@example.com", Password: "pw", IsAdmin: false, IsVerified: true})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	if err := q.UpdateUsername(ctx, sqlc.UpdateUsernameParams{ID: user.ID, Username: "bob"}); err != nil {
		t.Fatalf("update username: %v", err)
	}

	updated, err := q.GetUser(ctx, user.ID)
	if err != nil {
		t.Fatalf("get user: %v", err)
	}
	if updated.Username != "bob" {
		t.Fatalf("expected username bob got %s", updated.Username)
	}

	t.Run("duplicate username", func(t *testing.T) {
		other, err := q.CreateUser(ctx, sqlc.CreateUserParams{Username: "charlie", Email: "charlie@example.com", Password: "pw", IsAdmin: false, IsVerified: true})
		if err != nil {
			t.Fatalf("create second user: %v", err)
		}
		err = q.UpdateUsername(ctx, sqlc.UpdateUsernameParams{ID: other.ID, Username: "bob"})
		if err == nil {
			t.Fatalf("expected error for duplicate username")
		}
		var pqErr *pq.Error
		if !errors.As(err, &pqErr) {
			t.Fatalf("expected pq.Error got %T", err)
		}
		if pqErr.Code.Name() != "unique_violation" {
			t.Fatalf("expected unique_violation got %s", pqErr.Code.Name())
		}
	})
}
