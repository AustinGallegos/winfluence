package routes

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"reflect"
	"strconv"
	"time"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
	"github.com/AustinGallegos/Parimutuel/backend/realtime"

	"github.com/gin-gonic/gin"
)

var (
	errFetchBets   = errors.New("failed to fetch bets")
	errFetchTotals = errors.New("failed to fetch totals")
	errFetchOdds   = errors.New("failed to fetch odds snapshot")
)

type myBetsQuerier interface {
	GetSession(ctx context.Context, token string) (sqlc.Session, error)
	GetEvent(ctx context.Context, id int32) (sqlc.Event, error)
	GetBetsByUserEvent(ctx context.Context, arg sqlc.GetBetsByUserEventParams) ([]sqlc.Bet, error)
	GetEventOddsSnapshot(ctx context.Context, id int32) (sqlc.EventOddsSnapshot, error)
	ListActiveEventPoolTotals(ctx context.Context, eventID int32) ([]sqlc.ListActiveEventPoolTotalsRow, error)
	ListEventPoolTotals(ctx context.Context, eventID int32) ([]sqlc.ListEventPoolTotalsRow, error)
}

func MyBets(c *gin.Context, queries myBetsQuerier, notifier realtime.Subscriber) {
	token, err := c.Cookie("session_token")
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid session"})
		return
	}

	ctx := c.Request.Context()

	session, err := queries.GetSession(ctx, auth.HashToken(token))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid session"})
		return
	}

	var event sqlc.Event

	idStr := c.Query("eventID")
	if idStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Mising eventID"})
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
		return
	}

	event, err = queries.GetEvent(ctx, int32(id))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Event not found"})
		return
	}

	type BetWithPayout struct {
		ID     int32  `json:"id"`
		Side   string `json:"side"`
		Amount int64  `json:"amount"`
		Payout int64  `json:"payout"`
		Odds   *int32 `json:"odds,omitempty"`
	}

	type myBetsResponse struct {
		Bets []BetWithPayout `json:"bets"`
	}

	buildResponse := func(ev sqlc.Event) (myBetsResponse, error) {
		bets, err := queries.GetBetsByUserEvent(ctx, sqlc.GetBetsByUserEventParams{
			UserID:  session.UserID,
			EventID: ev.ID,
		})
		if err != nil {
			return myBetsResponse{}, errFetchBets
		}

		if ev.Market == "fixed" {
			resp := make([]BetWithPayout, 0, len(bets))
			for _, b := range bets {
				payout := int64(0)
				var oddsValue *int32
				if b.OddsSnapshotID.Valid {
					snapshot, err := queries.GetEventOddsSnapshot(ctx, b.OddsSnapshotID.Int32)
					if err != nil {
						return myBetsResponse{}, errFetchOdds
					}
					odds, err := oddsForSide(snapshot, ev, b.Side)
					if err == nil {
						oddsValue = &odds
						if fixedPayout, err := calculateFixedPayout(b.Amount, odds); err == nil {
							payout = fixedPayout
						}
					}
				}
				resp = append(resp, BetWithPayout{
					ID:     b.ID,
					Side:   b.Side,
					Amount: b.Amount,
					Payout: payout,
					Odds:   oddsValue,
				})
			}
			return myBetsResponse{Bets: resp}, nil
		}

		var totals []sqlc.ListEventPoolTotalsRow
		if ev.EndTime.After(time.Now()) {
			atotals, err := queries.ListActiveEventPoolTotals(ctx, ev.ID)
			if err != nil {
				return myBetsResponse{}, errFetchTotals
			}
			totals = make([]sqlc.ListEventPoolTotalsRow, 0, len(atotals))
			for _, t := range atotals {
				totals = append(totals, sqlc.ListEventPoolTotalsRow(t))
			}
		} else {
			var err error
			totals, err = queries.ListEventPoolTotals(ctx, ev.ID)
			if err != nil {
				return myBetsResponse{}, errFetchTotals
			}
			if len(totals) == 0 {
				atotals, err := queries.ListActiveEventPoolTotals(ctx, ev.ID)
				if err != nil {
					return myBetsResponse{}, errFetchTotals
				}
				totals = make([]sqlc.ListEventPoolTotalsRow, 0, len(atotals))
				for _, t := range atotals {
					totals = append(totals, sqlc.ListEventPoolTotalsRow(t))
				}
			}
		}

		sideTotals := make(map[string]int64, len(totals))
		var totalPool int64
		for _, t := range totals {
			sideTotals[t.Side] = t.Amount
			totalPool += t.Amount
		}

		resp := make([]BetWithPayout, 0, len(bets))
		for _, b := range bets {
			payout := int64(0)
			if sideTotal, ok := sideTotals[b.Side]; ok && sideTotal > 0 {
				payout = (totalPool*b.Amount + sideTotal - 1) / sideTotal
			}
			resp = append(resp, BetWithPayout{
				ID:     b.ID,
				Side:   b.Side,
				Amount: b.Amount,
				Payout: payout,
			})
		}

		return myBetsResponse{Bets: resp}, nil
	}

	resp, err := buildResponse(event)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, errFetchOdds) {
			c.JSON(status, gin.H{"error": errFetchOdds.Error()})
		} else if errors.Is(err, errFetchTotals) {
			c.JSON(status, gin.H{"error": errFetchTotals.Error()})
		} else {
			c.JSON(status, gin.H{"error": errFetchBets.Error()})
		}
		return
	}

	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")

	flusher, ok := c.Writer.(http.Flusher)
	if !ok {
		c.Status(http.StatusInternalServerError)
		return
	}

	send := func(data myBetsResponse) bool {
		b, err := json.Marshal(data)
		if err != nil {
			log.Printf("failed to marshal my bets response: %v", err)
			c.Status(http.StatusInternalServerError)
			return false
		}

		msg := make([]byte, 0, len(b)+6)
		msg = append(msg, []byte("data: ")...)
		msg = append(msg, b...)
		msg = append(msg, '\n', '\n')

		if n, err := c.Writer.Write(msg); err != nil {
			log.Printf("failed to write my bets response: %v", err)
			c.Status(http.StatusInternalServerError)
			return false
		} else if n != len(msg) {
			log.Printf("failed to write complete my bets response: wrote %d of %d bytes", n, len(msg))
			c.Status(http.StatusInternalServerError)
			return false
		}

		flusher.Flush()
		return true
	}

	if !send(resp) {
		return
	}

	eventEnded := func(ev sqlc.Event) bool {
		return time.Now().After(ev.EndTime) || ev.Winner.Valid
	}

	if eventEnded(event) {
		return
	}

	if notifier == nil {
		<-ctx.Done()
		return
	}

	eventUpdates := notifier.Subscribe(ctx, realtime.EventKey(event.ID))
	userEventUpdates := notifier.Subscribe(ctx, realtime.UserEventKey(session.UserID, event.ID))

	stopTimer := func(t *time.Timer) {
		if t == nil {
			return
		}
		if !t.Stop() {
			select {
			case <-t.C:
			default:
			}
		}
	}

	var (
		timer    *time.Timer
		deadline <-chan time.Time
	)

	updateTimer := func(ev sqlc.Event) {
		if ev.Winner.Valid {
			stopTimer(timer)
			timer = nil
			deadline = nil
			return
		}
		remain := time.Until(ev.EndTime)
		if remain <= 0 {
			stopTimer(timer)
			timer = nil
			deadline = nil
			return
		}
		if timer == nil {
			timer = time.NewTimer(remain)
		} else {
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			timer.Reset(remain)
		}
		deadline = timer.C
	}

	updateTimer(event)
	defer stopTimer(timer)

	lastSent := resp
	for {
		select {
		case <-ctx.Done():
			return
		case <-deadline:
			return
		case _, ok := <-eventUpdates:
			if !ok {
				return
			}
		case _, ok := <-userEventUpdates:
			if !ok {
				return
			}
		}

		if updated, err := queries.GetEvent(ctx, event.ID); err == nil {
			event = updated
			updateTimer(event)
		}

		next, err := buildResponse(event)
		if err != nil {
			log.Printf("failed to build my bets response: %v", err)
			c.Status(http.StatusInternalServerError)
			return
		}

		if !reflect.DeepEqual(next, lastSent) {
			if !send(next) {
				return
			}
			lastSent = next
		}

		if eventEnded(event) {
			return
		}
	}
}

func oddsForSide(snapshot sqlc.EventOddsSnapshot, event sqlc.Event, side string) (int32, error) {
	switch side {
	case event.SideA:
		if !snapshot.SideAOdds.Valid {
			return 0, errors.New("missing odds for side")
		}
		return snapshot.SideAOdds.Int32, nil
	case event.SideB:
		if !snapshot.SideBOdds.Valid {
			return 0, errors.New("missing odds for side")
		}
		return snapshot.SideBOdds.Int32, nil
	default:
		return 0, errors.New("invalid bet side")
	}
}

func calculateFixedPayout(amount int64, odds int32) (int64, error) {
	if odds == 0 {
		return 0, errors.New("invalid odds value")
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
