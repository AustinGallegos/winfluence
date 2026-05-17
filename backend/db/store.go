package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
)

const (
	notificationResultWin    = "win"
	notificationResultLoss   = "loss"
	notificationResultRefund = "refund"
)

type Store struct {
	*sqlc.Queries
	db *sql.DB
}

var (
	ErrInvalidWinnerSide   = errors.New("invalid winner side")
	ErrEventAlreadyPaidOut = errors.New("event already paid out")
	ErrInsufficientBalance = errors.New("insufficient balance")
	ErrDB                  = errors.New("db error")
)

type DBError struct {
	Op  string
	Err error
}

func (e *DBError) Error() string        { return fmt.Sprintf("%s: %v", e.Op, e.Err) }
func (e *DBError) Unwrap() error        { return e.Err }
func (e *DBError) Is(target error) bool { return target == ErrDB }

func wrapDBError(op string, err error) error {
	if err == nil {
		return nil
	}
	return &DBError{Op: op, Err: err}
}

func NewStore(db *sql.DB) *Store {
	return &Store{
		Queries: sqlc.New(db),
		db:      db,
	}
}

func (s *Store) BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error) {
	tx, err := s.db.BeginTx(ctx, opts)
	if err != nil {
		return nil, wrapDBError("begin transaction", err)
	}
	return tx, nil
}

func (s *Store) CreateBetTx(ctx context.Context, tx *sql.Tx, arg sqlc.CreateBetParams) (sqlc.Bet, error) {
	bet, err := s.Queries.WithTx(tx).CreateBet(ctx, arg)
	if err != nil {
		return sqlc.Bet{}, wrapDBError("create bet", err)
	}
	return bet, nil
}

func (s *Store) CreateEventOddsSnapshotTx(ctx context.Context, tx *sql.Tx, arg sqlc.CreateEventOddsSnapshotParams) (sqlc.EventOddsSnapshot, error) {
	snapshot, err := s.Queries.WithTx(tx).CreateEventOddsSnapshot(ctx, arg)
	if err != nil {
		return sqlc.EventOddsSnapshot{}, wrapDBError("create event odds snapshot", err)
	}
	return snapshot, nil
}

func (s *Store) CreateEventTx(ctx context.Context, tx *sql.Tx, arg sqlc.CreateEventParams) (sqlc.Event, error) {
	event, err := s.Queries.WithTx(tx).CreateEvent(ctx, arg)
	if err != nil {
		return sqlc.Event{}, wrapDBError("create event", err)
	}
	return event, nil
}

func (s *Store) UpdateEventOddsTx(ctx context.Context, tx *sql.Tx, arg sqlc.UpdateEventOddsParams) (sqlc.Event, error) {
	event, err := s.Queries.WithTx(tx).UpdateEventOdds(ctx, arg)
	if err != nil {
		return sqlc.Event{}, wrapDBError("update event odds", err)
	}
	return event, nil
}

func (s *Store) GetLatestEventOddsSnapshotTx(ctx context.Context, tx *sql.Tx, eventID int32) (sqlc.EventOddsSnapshot, error) {
	snapshot, err := s.Queries.WithTx(tx).GetLatestEventOddsSnapshot(ctx, eventID)
	if err != nil {
		return sqlc.EventOddsSnapshot{}, wrapDBError("get latest event odds snapshot", err)
	}
	return snapshot, nil
}

func (s *Store) GetEventOddsSnapshotTx(ctx context.Context, tx *sql.Tx, snapshotID int32) (sqlc.EventOddsSnapshot, error) {
	snapshot, err := s.Queries.WithTx(tx).GetEventOddsSnapshot(ctx, snapshotID)
	if err != nil {
		return sqlc.EventOddsSnapshot{}, wrapDBError("get event odds snapshot", err)
	}
	return snapshot, nil
}

func (s *Store) AddActiveEventPoolTx(ctx context.Context, tx *sql.Tx, arg sqlc.AddActiveEventPoolParams) (sqlc.ActiveEventPool, error) {
	pool, err := s.Queries.WithTx(tx).AddActiveEventPool(ctx, arg)
	if err != nil {
		return sqlc.ActiveEventPool{}, wrapDBError("add active event pool", err)
	}
	return pool, nil
}

func (s *Store) CreateActiveEventPoolTx(ctx context.Context, tx *sql.Tx, arg sqlc.CreateActiveEventPoolParams) (sqlc.ActiveEventPool, error) {
	pool, err := s.Queries.WithTx(tx).CreateActiveEventPool(ctx, arg)
	if err != nil {
		return sqlc.ActiveEventPool{}, wrapDBError("create active event pool", err)
	}
	return pool, nil
}

func (s *Store) CreditUserBalanceTx(ctx context.Context, tx *sql.Tx, arg sqlc.CreditUserBalanceParams) (sqlc.User, error) {
	user, err := s.Queries.WithTx(tx).CreditUserBalance(ctx, arg)
	if err != nil {
		return sqlc.User{}, wrapDBError("credit user balance", err)
	}
	return user, nil
}

func (s *Store) DebitUserBalanceIfSufficientTx(ctx context.Context, tx *sql.Tx, arg sqlc.DebitUserBalanceIfSufficientParams) (sqlc.User, error) {
	user, err := s.Queries.WithTx(tx).DebitUserBalanceIfSufficient(ctx, arg)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return sqlc.User{}, ErrInsufficientBalance
		}
		return sqlc.User{}, wrapDBError("debit user balance if sufficient", err)
	}
	return user, nil
}

func (s *Store) AddUserSportEarningsTx(ctx context.Context, tx *sql.Tx, arg sqlc.AddUserSportEarningsParams) (sqlc.UserSportEarning, error) {
	earning, err := s.Queries.WithTx(tx).AddUserSportEarnings(ctx, arg)
	if err != nil {
		return sqlc.UserSportEarning{}, wrapDBError("add user sport earnings", err)
	}
	return earning, nil
}

func (s *Store) CreateTransactionTx(ctx context.Context, tx *sql.Tx, arg sqlc.CreateTransactionParams) (sqlc.Transaction, error) {
	txn, err := s.Queries.WithTx(tx).CreateTransaction(ctx, arg)
	if err != nil {
		return sqlc.Transaction{}, wrapDBError("create transaction", err)
	}
	return txn, nil
}

func (s *Store) FinalizeEventPools(ctx context.Context, eventID int32) error {
	tx, err := s.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin finalize event pools tx: %w", err)
	}
	defer tx.Rollback()

	totals, err := s.Queries.WithTx(tx).ListActiveEventPoolTotals(ctx, eventID)
	if err != nil {
		return wrapDBError("list active event pool totals", err)
	}

	for _, t := range totals {
		if _, err := s.Queries.WithTx(tx).AddEventPoolTotal(ctx, sqlc.AddEventPoolTotalParams{
			EventID: eventID,
			Side:    t.Side,
			Amount:  t.Amount,
		}); err != nil {
			return wrapDBError("add event pool total", err)
		}
	}

	if err := s.Queries.WithTx(tx).DeleteActiveEventPools(ctx, eventID); err != nil {
		return wrapDBError("delete active event pools", err)
	}

	if err := tx.Commit(); err != nil {
		return wrapDBError("commit finalize event pools tx", err)
	}
	return nil
}

func (s *Store) PayoutEvent(ctx context.Context, eventID int32, winner string) error {
	event, err := s.Queries.GetEvent(ctx, eventID)
	if err != nil {
		return wrapDBError("get event", err)
	}
	if event.Winner.Valid {
		return ErrEventAlreadyPaidOut
	}
	if event.EndTime.After(time.Now()) {
		return fmt.Errorf("event is not over yet")
	}

	if err := s.FinalizeEventPools(ctx, eventID); err != nil {
		return fmt.Errorf("finalize event pools: %w", err)
	}

	if winner == "Draw" {
		tx, err := s.BeginTx(ctx, nil)
		if err != nil {
			return fmt.Errorf("begin draw payout tx: %w", err)
		}
		defer tx.Rollback()

		qtx := s.Queries.WithTx(tx)

		bets, err := qtx.ListBetsByEvent(ctx, eventID)
		if err != nil {
			return wrapDBError("list bets by event", err)
		}

		notifications := make([]sqlc.CreateNotificationParams, 0, len(bets))

		for _, b := range bets {
			if _, err := qtx.CreditUserBalance(ctx, sqlc.CreditUserBalanceParams{ID: b.UserID, Balance: b.Amount}); err != nil {
				return wrapDBError("credit user balance", err)
			}
			if _, err := qtx.AddUserSportEarnings(ctx, sqlc.AddUserSportEarningsParams{UserID: b.UserID, Sport: event.Sport, Earnings: b.Amount}); err != nil {
				return wrapDBError("add user sport earnings", err)
			}
			if _, err := qtx.CreateTransaction(ctx, sqlc.CreateTransactionParams{
				UserID:  b.UserID,
				Amount:  b.Amount,
				Type:    "Refund",
				EventID: sql.NullInt32{Int32: eventID, Valid: true},
				BetID:   sql.NullInt32{Int32: b.ID, Valid: true},
			}); err != nil {
				return wrapDBError("create transaction", err)
			}

			notifications = append(notifications, sqlc.CreateNotificationParams{
				UserID:    b.UserID,
				EventID:   b.EventID,
				BetID:     b.ID,
				Result:    notificationResultRefund,
				NetAmount: 0,
			})
		}

		for _, n := range notifications {
			if err := qtx.CreateNotification(ctx, n); err != nil {
				return wrapDBError("create notification", err)
			}
		}

		if err := qtx.SetEventWinner(ctx, sqlc.SetEventWinnerParams{ID: eventID, Winner: sql.NullString{String: winner, Valid: true}}); err != nil {
			return wrapDBError("set event winner", err)
		}
		if err := tx.Commit(); err != nil {
			return wrapDBError("commit payout tx", err)
		}
		return nil
	}

	if event.Market == "fixed" {
		return s.payoutFixedEvent(ctx, event, winner)
	}

	totals, err := s.Queries.ListEventPoolTotals(ctx, eventID)
	if err != nil {
		return wrapDBError("list event pool totals", err)
	}
	var winTotal int64
	var totalPool int64
	found := false
	for _, t := range totals {
		totalPool += t.Amount
		if t.Side == winner {
			winTotal = t.Amount
			found = true
		}
	}
	if !found {
		return ErrInvalidWinnerSide
	}
	tx, err := s.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin payout tx: %w", err)
	}
	defer tx.Rollback()

	qtx := s.Queries.WithTx(tx)

	winnerBets, err := qtx.ListBetsByEventSide(ctx, sqlc.ListBetsByEventSideParams{EventID: eventID, Side: winner})
	if err != nil {
		return wrapDBError("list bets by event side", err)
	}

	var notifications []sqlc.CreateNotificationParams
	userPayouts := make(map[int32]int64)

	if winTotal > 0 {
		for _, b := range winnerBets {
			payout := (totalPool*b.Amount + winTotal - 1) / winTotal
			if _, err := qtx.CreditUserBalance(ctx, sqlc.CreditUserBalanceParams{ID: b.UserID, Balance: payout}); err != nil {
				return wrapDBError("credit user balance", err)
			}
			if _, err := qtx.AddUserSportEarnings(ctx, sqlc.AddUserSportEarningsParams{UserID: b.UserID, Sport: event.Sport, Earnings: payout}); err != nil {
				return wrapDBError("add user sport earnings", err)
			}
			userPayouts[b.UserID] += payout
			notifications = append(notifications, sqlc.CreateNotificationParams{
				UserID:    b.UserID,
				EventID:   b.EventID,
				BetID:     b.ID,
				Result:    notificationResultWin,
				NetAmount: payout - b.Amount,
			})
		}
	}

	for userID, payout := range userPayouts {
		if _, err := qtx.CreateTransaction(ctx, sqlc.CreateTransactionParams{
			UserID:  userID,
			Amount:  payout,
			Type:    "Win",
			EventID: sql.NullInt32{Int32: eventID, Valid: true},
			BetID:   sql.NullInt32{Valid: false},
		}); err != nil {
			return wrapDBError("create transaction", err)
		}
	}

	for _, total := range totals {
		if total.Side == winner {
			continue
		}
		losingBets, err := qtx.ListBetsByEventSide(ctx, sqlc.ListBetsByEventSideParams{EventID: eventID, Side: total.Side})
		if err != nil {
			return wrapDBError("list bets by event side", err)
		}
		for _, b := range losingBets {
			notifications = append(notifications, sqlc.CreateNotificationParams{
				UserID:    b.UserID,
				EventID:   b.EventID,
				BetID:     b.ID,
				Result:    notificationResultLoss,
				NetAmount: -b.Amount,
			})
		}
	}

	for _, n := range notifications {
		if err := qtx.CreateNotification(ctx, n); err != nil {
			return wrapDBError("create notification", err)
		}
	}

	if err := qtx.SetEventWinner(ctx, sqlc.SetEventWinnerParams{ID: eventID, Winner: sql.NullString{String: winner, Valid: true}}); err != nil {
		return wrapDBError("set event winner", err)
	}
	if err := tx.Commit(); err != nil {
		return wrapDBError("commit payout tx", err)
	}
	return nil
}

func (s *Store) payoutFixedEvent(ctx context.Context, event sqlc.Event, winner string) error {
	if winner != event.SideA && winner != event.SideB {
		return ErrInvalidWinnerSide
	}

	loser := event.SideA
	if winner == event.SideA {
		loser = event.SideB
	}

	tx, err := s.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin fixed payout tx: %w", err)
	}
	defer tx.Rollback()

	qtx := s.Queries.WithTx(tx)

	winnerBets, err := qtx.ListBetsByEventSide(ctx, sqlc.ListBetsByEventSideParams{EventID: event.ID, Side: winner})
	if err != nil {
		return wrapDBError("list bets by event side", err)
	}

	var notifications []sqlc.CreateNotificationParams
	userPayouts := make(map[int32]int64)

	for _, b := range winnerBets {
		if !b.OddsSnapshotID.Valid {
			return fmt.Errorf("bet %d missing odds snapshot", b.ID)
		}

		snapshot, err := qtx.GetEventOddsSnapshot(ctx, b.OddsSnapshotID.Int32)
		if err != nil {
			return wrapDBError("get event odds snapshot", err)
		}

		odds, err := oddsForWinner(snapshot, event, winner)
		if err != nil {
			return err
		}

		payout, err := calculateFixedPayout(b.Amount, odds)
		if err != nil {
			return err
		}

		if _, err := qtx.CreditUserBalance(ctx, sqlc.CreditUserBalanceParams{ID: b.UserID, Balance: payout}); err != nil {
			return wrapDBError("credit user balance", err)
		}
		if _, err := qtx.AddUserSportEarnings(ctx, sqlc.AddUserSportEarningsParams{UserID: b.UserID, Sport: event.Sport, Earnings: payout}); err != nil {
			return wrapDBError("add user sport earnings", err)
		}
		userPayouts[b.UserID] += payout
		notifications = append(notifications, sqlc.CreateNotificationParams{
			UserID:    b.UserID,
			EventID:   b.EventID,
			BetID:     b.ID,
			Result:    notificationResultWin,
			NetAmount: payout - b.Amount,
		})
	}

	for userID, payout := range userPayouts {
		if _, err := qtx.CreateTransaction(ctx, sqlc.CreateTransactionParams{
			UserID:  userID,
			Amount:  payout,
			Type:    "Win",
			EventID: sql.NullInt32{Int32: event.ID, Valid: true},
			BetID:   sql.NullInt32{Valid: false},
		}); err != nil {
			return wrapDBError("create transaction", err)
		}
	}

	loserBets, err := qtx.ListBetsByEventSide(ctx, sqlc.ListBetsByEventSideParams{EventID: event.ID, Side: loser})
	if err != nil {
		return wrapDBError("list bets by event side", err)
	}
	for _, b := range loserBets {
		notifications = append(notifications, sqlc.CreateNotificationParams{
			UserID:    b.UserID,
			EventID:   b.EventID,
			BetID:     b.ID,
			Result:    notificationResultLoss,
			NetAmount: -b.Amount,
		})
	}

	for _, n := range notifications {
		if err := qtx.CreateNotification(ctx, n); err != nil {
			return wrapDBError("create notification", err)
		}
	}

	if err := qtx.SetEventWinner(ctx, sqlc.SetEventWinnerParams{ID: event.ID, Winner: sql.NullString{String: winner, Valid: true}}); err != nil {
		return wrapDBError("set event winner", err)
	}
	if err := tx.Commit(); err != nil {
		return wrapDBError("commit payout tx", err)
	}
	return nil
}

func oddsForWinner(snapshot sqlc.EventOddsSnapshot, event sqlc.Event, winner string) (int32, error) {
	switch winner {
	case event.SideA:
		if !snapshot.SideAOdds.Valid {
			return 0, fmt.Errorf("missing odds for winning side")
		}
		return snapshot.SideAOdds.Int32, nil
	case event.SideB:
		if !snapshot.SideBOdds.Valid {
			return 0, fmt.Errorf("missing odds for winning side")
		}
		return snapshot.SideBOdds.Int32, nil
	default:
		return 0, ErrInvalidWinnerSide
	}
}

func calculateFixedPayout(amount int64, odds int32) (int64, error) {
	if odds == 0 {
		return 0, fmt.Errorf("invalid odds value")
	}
	if odds > 0 {
		profit := ceilDiv(amount*int64(odds), 100)
		return amount + profit, nil
	}
	profit := ceilDiv(amount*100, int64(-odds))
	return amount + profit, nil
}

func ceilDiv(numerator, denominator int64) int64 {
	if denominator == 0 {
		return 0
	}
	return (numerator + denominator - 1) / denominator
}
