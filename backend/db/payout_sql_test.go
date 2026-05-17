package db_test

import (
	"context"
	"database/sql"
	"errors"
	"github.com/AustinGallegos/Parimutuel/backend/internal/testdb"
	"testing"
	"time"

	dbpkg "github.com/AustinGallegos/Parimutuel/backend/db"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
)

func TestPayoutEvent(t *testing.T) {
	t.Parallel()

	db, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	store := dbpkg.NewStore(db)
	q := store.Queries

	w1, err := q.CreateUser(ctx, sqlc.CreateUserParams{Username: "w01", Email: "w1@example.com", Password: "pw", IsAdmin: false, IsVerified: true})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	w2, err := q.CreateUser(ctx, sqlc.CreateUserParams{Username: "w02", Email: "w2@example.com", Password: "pw", IsAdmin: false, IsVerified: true})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	l1, err := q.CreateUser(ctx, sqlc.CreateUserParams{Username: "l01", Email: "l1@example.com", Password: "pw", IsAdmin: false, IsVerified: true})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	event, err := q.CreateEvent(ctx, sqlc.CreateEventParams{
		Name:        "E",
		Description: sql.NullString{},
		StartTime:   time.Now().Add(-2 * time.Hour),
		EndTime:     time.Now().Add(-time.Hour),
		Sport:       "nfl",
		SideA:       "A",
		SideB:       "B",
	})
	if err != nil {
		t.Fatalf("create event: %v", err)
	}

	w1Bet, err := q.CreateBet(ctx, sqlc.CreateBetParams{UserID: w1.ID, EventID: event.ID, Side: "B", Amount: 30, OddsSnapshotID: sql.NullInt32{}})
	if err != nil {
		t.Fatalf("bet: %v", err)
	}
	if _, err := q.CreateActiveEventPool(ctx, sqlc.CreateActiveEventPoolParams{EventID: event.ID, Side: "B", Bucket: 0, Amount: 30}); err != nil {
		t.Fatalf("create pool: %v", err)
	}
	w2Bet, err := q.CreateBet(ctx, sqlc.CreateBetParams{UserID: w2.ID, EventID: event.ID, Side: "B", Amount: 20, OddsSnapshotID: sql.NullInt32{}})
	if err != nil {
		t.Fatalf("bet: %v", err)
	}
	if _, err := q.CreateActiveEventPool(ctx, sqlc.CreateActiveEventPoolParams{EventID: event.ID, Side: "B", Bucket: 1, Amount: 20}); err != nil {
		t.Fatalf("create pool: %v", err)
	}
	l1Bet, err := q.CreateBet(ctx, sqlc.CreateBetParams{UserID: l1.ID, EventID: event.ID, Side: "A", Amount: 10, OddsSnapshotID: sql.NullInt32{}})
	if err != nil {
		t.Fatalf("bet: %v", err)
	}
	if _, err := q.CreateActiveEventPool(ctx, sqlc.CreateActiveEventPoolParams{EventID: event.ID, Side: "A", Bucket: 0, Amount: 10}); err != nil {
		t.Fatalf("create pool: %v", err)
	}

	if err := store.PayoutEvent(ctx, event.ID, "B"); err != nil {
		t.Fatalf("payout: %v", err)
	}

	u1, _ := q.GetUser(ctx, w1.ID)
	u2, _ := q.GetUser(ctx, w2.ID)
	u3, _ := q.GetUser(ctx, l1.ID)

	totalPool := int64(60)
	winTotal := int64(50)
	exp1 := (30*totalPool + winTotal - 1) / winTotal
	exp2 := (20*totalPool + winTotal - 1) / winTotal

	if u1.Balance != exp1 {
		t.Fatalf("w1 balance expected %d got %d", exp1, u1.Balance)
	}
	if u2.Balance != exp2 {
		t.Fatalf("w2 balance expected %d got %d", exp2, u2.Balance)
	}
	if u3.Balance != 0 {
		t.Fatalf("loser balance expected 0 got %d", u3.Balance)
	}

	w1Notifs, err := q.ListUnreadNotificationsByUser(ctx, w1.ID)
	if err != nil {
		t.Fatalf("list notifications w1: %v", err)
	}
	if len(w1Notifs) != 1 {
		t.Fatalf("expected 1 notification for w1 got %d", len(w1Notifs))
	}
	if w1Notifs[0].BetID != w1Bet.ID {
		t.Fatalf("expected notification bet id %d got %d", w1Bet.ID, w1Notifs[0].BetID)
	}
	if w1Notifs[0].Result != "win" {
		t.Fatalf("expected win notification got %s", w1Notifs[0].Result)
	}
	if w1Notifs[0].NetAmount != exp1-w1Bet.Amount {
		t.Fatalf("expected w1 net %d got %d", exp1-w1Bet.Amount, w1Notifs[0].NetAmount)
	}

	w2Notifs, err := q.ListUnreadNotificationsByUser(ctx, w2.ID)
	if err != nil {
		t.Fatalf("list notifications w2: %v", err)
	}
	if len(w2Notifs) != 1 {
		t.Fatalf("expected 1 notification for w2 got %d", len(w2Notifs))
	}
	if w2Notifs[0].BetID != w2Bet.ID {
		t.Fatalf("expected notification bet id %d got %d", w2Bet.ID, w2Notifs[0].BetID)
	}
	if w2Notifs[0].Result != "win" {
		t.Fatalf("expected win notification got %s", w2Notifs[0].Result)
	}
	if w2Notifs[0].NetAmount != exp2-w2Bet.Amount {
		t.Fatalf("expected w2 net %d got %d", exp2-w2Bet.Amount, w2Notifs[0].NetAmount)
	}

	l1Notifs, err := q.ListUnreadNotificationsByUser(ctx, l1.ID)
	if err != nil {
		t.Fatalf("list notifications l1: %v", err)
	}
	if len(l1Notifs) != 1 {
		t.Fatalf("expected 1 notification for l1 got %d", len(l1Notifs))
	}
	if l1Notifs[0].BetID != l1Bet.ID {
		t.Fatalf("expected notification bet id %d got %d", l1Bet.ID, l1Notifs[0].BetID)
	}
	if l1Notifs[0].Result != "loss" {
		t.Fatalf("expected loss notification got %s", l1Notifs[0].Result)
	}
	if l1Notifs[0].NetAmount != -l1Bet.Amount {
		t.Fatalf("expected l1 net %d got %d", -l1Bet.Amount, l1Notifs[0].NetAmount)
	}

	w1Txs, err := q.ListTransactionsByUser(ctx, sqlc.ListTransactionsByUserParams{UserID: w1.ID, Offset: 0})
	if err != nil {
		t.Fatalf("list transactions w1: %v", err)
	}
	if len(w1Txs) != 1 {
		t.Fatalf("expected 1 transaction for w1 got %d", len(w1Txs))
	}
	if w1Txs[0].Amount != exp1 || w1Txs[0].Type != "Win" {
		t.Fatalf("unexpected w1 transaction %+v", w1Txs[0])
	}
	if w1Txs[0].BetID.Valid {
		t.Fatalf("expected aggregated w1 transaction to have null bet id got %+v", w1Txs[0].BetID)
	}

	w2Txs, err := q.ListTransactionsByUser(ctx, sqlc.ListTransactionsByUserParams{UserID: w2.ID, Offset: 0})
	if err != nil {
		t.Fatalf("list transactions w2: %v", err)
	}
	if len(w2Txs) != 1 {
		t.Fatalf("expected 1 transaction for w2 got %d", len(w2Txs))
	}
	if w2Txs[0].Amount != exp2 || w2Txs[0].Type != "Win" {
		t.Fatalf("unexpected w2 transaction %+v", w2Txs[0])
	}
	if w2Txs[0].BetID.Valid {
		t.Fatalf("expected aggregated w2 transaction to have null bet id got %+v", w2Txs[0].BetID)
	}
}

func TestPayoutEventNoBetsOnWinner(t *testing.T) {
	t.Parallel()

	db, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	store := dbpkg.NewStore(db)
	q := store.Queries

	loser, err := q.CreateUser(ctx, sqlc.CreateUserParams{Username: "loser", Email: "loser@example.com", Password: "pw", IsAdmin: false, IsVerified: true})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	event, err := q.CreateEvent(ctx, sqlc.CreateEventParams{
		Name:        "E",
		Description: sql.NullString{},
		StartTime:   time.Now().Add(-2 * time.Hour),
		EndTime:     time.Now().Add(-time.Hour),
		Sport:       "nfl",
		SideA:       "A",
		SideB:       "B",
	})
	if err != nil {
		t.Fatalf("create event: %v", err)
	}

	loserBet, err := q.CreateBet(ctx, sqlc.CreateBetParams{UserID: loser.ID, EventID: event.ID, Side: "A", Amount: 10, OddsSnapshotID: sql.NullInt32{}})
	if err != nil {
		t.Fatalf("bet: %v", err)
	}
	if _, err := q.CreateActiveEventPool(ctx, sqlc.CreateActiveEventPoolParams{EventID: event.ID, Side: "A", Bucket: 0, Amount: 10}); err != nil {
		t.Fatalf("create pool: %v", err)
	}
	if _, err := q.CreateActiveEventPool(ctx, sqlc.CreateActiveEventPoolParams{EventID: event.ID, Side: "B", Bucket: 0, Amount: 0}); err != nil {
		t.Fatalf("create pool: %v", err)
	}

	if err := store.PayoutEvent(ctx, event.ID, "B"); err != nil {
		t.Fatalf("payout: %v", err)
	}

	u, _ := q.GetUser(ctx, loser.ID)
	if u.Balance != 0 {
		t.Fatalf("loser balance expected 0 got %d", u.Balance)
	}

	loserNotifs, err := q.ListUnreadNotificationsByUser(ctx, loser.ID)
	if err != nil {
		t.Fatalf("list notifications: %v", err)
	}
	if len(loserNotifs) != 1 {
		t.Fatalf("expected 1 notification got %d", len(loserNotifs))
	}
	notif := loserNotifs[0]
	if notif.Result != "loss" {
		t.Fatalf("expected loss notification got %s", notif.Result)
	}
	if notif.NetAmount != -loserBet.Amount {
		t.Fatalf("expected net %d got %d", -loserBet.Amount, notif.NetAmount)
	}

	e, _ := q.GetEvent(ctx, event.ID)
	if !e.Winner.Valid || e.Winner.String != "B" {
		t.Fatalf("expected winner B got %v", e.Winner)
	}
}

func TestPayoutEventDrawRefundsBets(t *testing.T) {
	t.Parallel()

	db, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	store := dbpkg.NewStore(db)
	q := store.Queries

	bettorA, err := q.CreateUser(ctx, sqlc.CreateUserParams{Username: "bettorA", Email: "a@example.com", Password: "pw", IsAdmin: false, IsVerified: true})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	bettorB, err := q.CreateUser(ctx, sqlc.CreateUserParams{Username: "bettorB", Email: "b@example.com", Password: "pw", IsAdmin: false, IsVerified: true})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	event, err := q.CreateEvent(ctx, sqlc.CreateEventParams{
		Name:      "Draw Event",
		StartTime: time.Now().Add(-2 * time.Hour),
		EndTime:   time.Now().Add(-time.Hour),
		Sport:     "soccer",
		SideA:     "Team A",
		SideB:     "Team B",
	})
	if err != nil {
		t.Fatalf("create event: %v", err)
	}

	if _, err := q.CreateBet(ctx, sqlc.CreateBetParams{UserID: bettorA.ID, EventID: event.ID, Side: "Team A", Amount: 25, OddsSnapshotID: sql.NullInt32{}}); err != nil {
		t.Fatalf("bet: %v", err)
	}
	if _, err := q.CreateActiveEventPool(ctx, sqlc.CreateActiveEventPoolParams{EventID: event.ID, Side: "Team A", Bucket: 0, Amount: 25}); err != nil {
		t.Fatalf("create pool: %v", err)
	}
	if _, err := q.AddUserSportEarnings(ctx, sqlc.AddUserSportEarningsParams{UserID: bettorA.ID, Sport: event.Sport, Earnings: -25}); err != nil {
		t.Fatalf("seed bettorA sport earnings: %v", err)
	}
	if _, err := q.CreateBet(ctx, sqlc.CreateBetParams{UserID: bettorB.ID, EventID: event.ID, Side: "Team B", Amount: 40, OddsSnapshotID: sql.NullInt32{}}); err != nil {
		t.Fatalf("bet: %v", err)
	}
	if _, err := q.CreateActiveEventPool(ctx, sqlc.CreateActiveEventPoolParams{EventID: event.ID, Side: "Team B", Bucket: 0, Amount: 40}); err != nil {
		t.Fatalf("create pool: %v", err)
	}
	if _, err := q.AddUserSportEarnings(ctx, sqlc.AddUserSportEarningsParams{UserID: bettorB.ID, Sport: event.Sport, Earnings: -40}); err != nil {
		t.Fatalf("seed bettorB sport earnings: %v", err)
	}

	if err := store.PayoutEvent(ctx, event.ID, "Draw"); err != nil {
		t.Fatalf("payout: %v", err)
	}

	updatedA, _ := q.GetUser(ctx, bettorA.ID)
	updatedB, _ := q.GetUser(ctx, bettorB.ID)

	if updatedA.Balance != 25 {
		t.Fatalf("bettorA balance expected 25 got %d", updatedA.Balance)
	}
	if updatedB.Balance != 40 {
		t.Fatalf("bettorB balance expected 40 got %d", updatedB.Balance)
	}

	e, _ := q.GetEvent(ctx, event.ID)
	if !e.Winner.Valid || e.Winner.String != "Draw" {
		t.Fatalf("expected winner Draw got %v", e.Winner)
	}

	txsA, err := q.ListTransactionsByUser(ctx, sqlc.ListTransactionsByUserParams{UserID: bettorA.ID, Offset: 0})
	if err != nil {
		t.Fatalf("list transactions bettorA: %v", err)
	}
	if len(txsA) != 1 {
		t.Fatalf("bettorA expected 1 transaction got %d", len(txsA))
	}
	if txsA[0].Type != "Refund" {
		t.Fatalf("bettorA transaction expected type Refund got %s", txsA[0].Type)
	}
	if txsA[0].Amount != 25 {
		t.Fatalf("bettorA transaction expected amount 25 got %d", txsA[0].Amount)
	}

	txsB, err := q.ListTransactionsByUser(ctx, sqlc.ListTransactionsByUserParams{UserID: bettorB.ID, Offset: 0})
	if err != nil {
		t.Fatalf("list transactions bettorB: %v", err)
	}
	if len(txsB) != 1 {
		t.Fatalf("bettorB expected 1 transaction got %d", len(txsB))
	}
	if txsB[0].Type != "Refund" {
		t.Fatalf("bettorB transaction expected type Refund got %s", txsB[0].Type)
	}
	if txsB[0].Amount != 40 {
		t.Fatalf("bettorB transaction expected amount 40 got %d", txsB[0].Amount)
	}

	earningA, err := q.GetUserSportEarnings(ctx, sqlc.GetUserSportEarningsParams{UserID: bettorA.ID, Sport: event.Sport})
	if err != nil {
		t.Fatalf("get bettorA sport earnings: %v", err)
	}
	if earningA.Earnings != 0 {
		t.Fatalf("bettorA sport earnings expected 0 got %d", earningA.Earnings)
	}

	earningB, err := q.GetUserSportEarnings(ctx, sqlc.GetUserSportEarningsParams{UserID: bettorB.ID, Sport: event.Sport})
	if err != nil {
		t.Fatalf("get bettorB sport earnings: %v", err)
	}
	if earningB.Earnings != 0 {
		t.Fatalf("bettorB sport earnings expected 0 got %d", earningB.Earnings)
	}

	betorANotifs, err := q.ListUnreadNotificationsByUser(ctx, bettorA.ID)
	if err != nil {
		t.Fatalf("list notifications bettorA: %v", err)
	}
	if len(betorANotifs) != 1 {
		t.Fatalf("bettorA expected 1 notification got %d", len(betorANotifs))
	}
	if betorANotifs[0].Result != "refund" {
		t.Fatalf("bettorA expected refund notification got %s", betorANotifs[0].Result)
	}
	if betorANotifs[0].NetAmount != 0 {
		t.Fatalf("bettorA expected net 0 got %d", betorANotifs[0].NetAmount)
	}

	betorBNotifs, err := q.ListUnreadNotificationsByUser(ctx, bettorB.ID)
	if err != nil {
		t.Fatalf("list notifications bettorB: %v", err)
	}
	if len(betorBNotifs) != 1 {
		t.Fatalf("bettorB expected 1 notification got %d", len(betorBNotifs))
	}
	if betorBNotifs[0].Result != "refund" {
		t.Fatalf("bettorB expected refund notification got %s", betorBNotifs[0].Result)
	}
	if betorBNotifs[0].NetAmount != 0 {
		t.Fatalf("bettorB expected net 0 got %d", betorBNotifs[0].NetAmount)
	}
}

func TestPayoutEventNotOver(t *testing.T) {
	t.Parallel()

	db, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	store := dbpkg.NewStore(db)
	q := store.Queries

	u, err := q.CreateUser(ctx, sqlc.CreateUserParams{Username: "u01", Email: "u1@example.com", Password: "pw", IsAdmin: false, IsVerified: true})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	initBal := int64(50)
	if _, err := q.CreditUserBalance(ctx, sqlc.CreditUserBalanceParams{ID: u.ID, Balance: initBal}); err != nil {
		t.Fatalf("add balance: %v", err)
	}

	event, err := q.CreateEvent(ctx, sqlc.CreateEventParams{
		Name:        "E",
		Description: sql.NullString{},
		StartTime:   time.Now().Add(-time.Hour),
		EndTime:     time.Now().Add(time.Hour),
		Sport:       "nfl",
		SideA:       "A",
		SideB:       "B",
	})
	if err != nil {
		t.Fatalf("create event: %v", err)
	}

	err = store.PayoutEvent(ctx, event.ID, "A")
	if err == nil || err.Error() != "event is not over yet" {
		t.Fatalf("expected error %q got %v", "event is not over yet", err)
	}

	uAfter, _ := q.GetUser(ctx, u.ID)
	if uAfter.Balance != initBal {
		t.Fatalf("user balance expected %d got %d", initBal, uAfter.Balance)
	}
}

func TestPayoutEventInvalidEventID(t *testing.T) {
	t.Parallel()

	db, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	store := dbpkg.NewStore(db)

	err := store.PayoutEvent(ctx, 12345, "A")
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected sql.ErrNoRows got %v", err)
	}
	if !errors.Is(err, dbpkg.ErrDB) {
		t.Fatalf("expected ErrDB wrapper got %v", err)
	}
}

func TestPayoutEventInvalidSide(t *testing.T) {
	t.Parallel()

	db, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	store := dbpkg.NewStore(db)
	q := store.Queries

	event, err := q.CreateEvent(ctx, sqlc.CreateEventParams{
		Name:        "E",
		Description: sql.NullString{},
		StartTime:   time.Now().Add(-2 * time.Hour),
		EndTime:     time.Now().Add(-time.Hour),
		Sport:       "nfl",
		SideA:       "A",
		SideB:       "B",
	})
	if err != nil {
		t.Fatalf("create event: %v", err)
	}

	if _, err := q.CreateActiveEventPool(ctx, sqlc.CreateActiveEventPoolParams{EventID: event.ID, Side: "A", Bucket: 0, Amount: 0}); err != nil {
		t.Fatalf("create pool: %v", err)
	}
	if _, err := q.CreateActiveEventPool(ctx, sqlc.CreateActiveEventPoolParams{EventID: event.ID, Side: "B", Bucket: 0, Amount: 0}); err != nil {
		t.Fatalf("create pool: %v", err)
	}

	err = store.PayoutEvent(ctx, event.ID, "C")
	if err != dbpkg.ErrInvalidWinnerSide {
		t.Fatalf("expected ErrInvalidWinnerSide got %v", err)
	}
}

func TestPayoutEventAlreadyPaidOut(t *testing.T) {
	t.Parallel()

	db, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	store := dbpkg.NewStore(db)
	q := store.Queries

	event, err := q.CreateEvent(ctx, sqlc.CreateEventParams{
		Name:        "E",
		Description: sql.NullString{},
		StartTime:   time.Now().Add(-2 * time.Hour),
		EndTime:     time.Now().Add(-time.Hour),
		Winner:      sql.NullString{String: "A", Valid: true},
		Sport:       "nfl",
		SideA:       "A",
		SideB:       "B",
	})
	if err != nil {
		t.Fatalf("create event: %v", err)
	}

	if err := store.PayoutEvent(ctx, event.ID, "A"); err != dbpkg.ErrEventAlreadyPaidOut {
		t.Fatalf("expected ErrEventAlreadyPaidOut got %v", err)
	}
}
