package routes

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
	"github.com/AustinGallegos/Parimutuel/backend/realtime"

	"github.com/gin-gonic/gin"
)

type poolQuerier interface {
	GetEvent(ctx context.Context, id int32) (sqlc.Event, error)
	ListActiveEventPoolTotals(ctx context.Context, eventID int32) ([]sqlc.ListActiveEventPoolTotalsRow, error)
	ListEventPoolTotals(ctx context.Context, eventID int32) ([]sqlc.ListEventPoolTotalsRow, error)
}

type poolStatusResp struct {
	SideA      string  `json:"sideA"`
	SideB      string  `json:"sideB"`
	SideAColor string  `json:"sideAColor"`
	SideBColor string  `json:"sideBColor"`
	TotalA     int64   `json:"totalA"`
	TotalB     int64   `json:"totalB"`
	TotalPool  int64   `json:"totalPool"`
	PayoutA    float64 `json:"payoutA"`
	PayoutB    float64 `json:"payoutB"`
}

var errNoActiveEvent = errors.New("no active event")
var errMissingEventID = errors.New("Missing eventID")

func getEvent(c *gin.Context, queries poolQuerier) (sqlc.Event, int, error) {
	ctx := c.Request.Context()

	idStr := c.Query("eventID")
	if idStr == "" {
		return sqlc.Event{}, http.StatusBadRequest, errMissingEventID
	}

	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		return sqlc.Event{}, http.StatusBadRequest, err
	}
	ev, err := queries.GetEvent(ctx, int32(id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return sqlc.Event{}, http.StatusNotFound, err
		}
		return sqlc.Event{}, http.StatusInternalServerError, err
	}
	return ev, 0, nil
}

func buildPoolStatus(ctx context.Context, queries poolQuerier, event sqlc.Event) poolStatusResp {
	if event.Market == "fixed" {
		return poolStatusResp{
			SideA:      event.SideA,
			SideB:      event.SideB,
			SideAColor: fallbackColor(event.SideAColor, defaultSideAColor),
			SideBColor: fallbackColor(event.SideBColor, defaultSideBColor),
		}
	}

	activeTotals, err := queries.ListActiveEventPoolTotals(ctx, event.ID)
	type total struct {
		Side   string
		Amount int64
	}
	var totals []total
	if err == nil {
		totals = make([]total, 0, len(activeTotals))
		for _, t := range activeTotals {
			totals = append(totals, total{Side: t.Side, Amount: t.Amount})
		}
	}
	if err != nil || len(totals) < 2 {
		settledTotals, err2 := queries.ListEventPoolTotals(ctx, event.ID)
		if err2 != nil || len(settledTotals) < 2 {
			return poolStatusResp{
				SideA: event.SideA,
				SideB: event.SideB,
			}
		}
		totals = totals[:0]
		for _, t := range settledTotals {
			totals = append(totals, total{Side: t.Side, Amount: t.Amount})
		}
	}
	amounts := make(map[string]int64, len(totals))
	for _, t := range totals {
		amounts[t.Side] = t.Amount
	}
	sideAName := event.SideA
	sideBName := event.SideB
	if sideAName == "" && len(totals) > 0 {
		sideAName = totals[0].Side
	}
	if sideBName == "" && len(totals) > 1 {
		sideBName = totals[1].Side
	}
	totalA := amounts[sideAName]
	totalB := amounts[sideBName]

	totalPool := totalA + totalB

	var payoutA, payoutB float64
	if totalA > 0 {
		payoutA = float64(totalPool) / float64(totalA)
	}
	if totalB > 0 {
		payoutB = float64(totalPool) / float64(totalB)
	}
	payoutA = math.Round(payoutA*100) / 100
	payoutB = math.Round(payoutB*100) / 100

	return poolStatusResp{
		SideA:      sideAName,
		SideB:      sideBName,
		SideAColor: fallbackColor(event.SideAColor, defaultSideAColor),
		SideBColor: fallbackColor(event.SideBColor, defaultSideBColor),
		TotalA:     totalA,
		TotalB:     totalB,
		TotalPool:  totalPool,
		PayoutA:    payoutA,
		PayoutB:    payoutB,
	}
}

func PoolStream(c *gin.Context, queries poolQuerier, notifier realtime.Subscriber) {
	ctx := c.Request.Context()
	event, code, err := getEvent(c, queries)
	noEvent := errors.Is(err, errNoActiveEvent)
	if err != nil && !noEvent {
		if code == 0 {
			code = http.StatusInternalServerError
		}
		message := err.Error()
		switch code {
		case http.StatusBadRequest:
			message = "Invalid event ID"
		case http.StatusNotFound:
			message = "Event not found"
		case http.StatusInternalServerError:
			message = "Failed to retrieve event"
		}
		c.JSON(code, gin.H{"error": message})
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

	send := func(data poolStatusResp) bool {
		b, err := json.Marshal(data)
		if err != nil {
			log.Printf("failed to marshal pool status response: %v", err)
			c.Status(http.StatusInternalServerError)
			return false
		}

		msg := make([]byte, 0, len(b)+6)
		msg = append(msg, []byte("data: ")...)
		msg = append(msg, b...)
		msg = append(msg, '\n', '\n')

		if n, err := c.Writer.Write(msg); err != nil {
			log.Printf("failed to write pool status response: %v", err)
			c.Status(http.StatusInternalServerError)
			return false
		} else if n != len(msg) {
			log.Printf("failed to write complete pool status response: wrote %d of %d bytes", n, len(msg))
			c.Status(http.StatusInternalServerError)
			return false
		}

		flusher.Flush()
		return true
	}

	if noEvent {
		fallback := poolStatusResp{
			PayoutA: 1,
			PayoutB: 1,
		}
		if !send(fallback) {
			return
		}
		return
	}

	ended := time.Now().After(event.EndTime) || event.Winner.Valid

	computeStatus := func() poolStatusResp {
		status := buildPoolStatus(ctx, queries, event)
		if status.SideA == "" && status.SideB == "" {
			return poolStatusResp{}
		}
		return status
	}

	if ended {
		if !send(computeStatus()) {
			return
		}
		return
	}

	status := computeStatus()
	if !send(status) {
		return
	}

	if notifier == nil {
		<-ctx.Done()
		return
	}

	updates := notifier.Subscribe(ctx, realtime.EventKey(event.ID))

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

	lastSent := status
	for {
		select {
		case <-ctx.Done():
			return
		case <-deadline:
			return
		case _, ok := <-updates:
			if !ok {
				return
			}
		}

		if updated, err := queries.GetEvent(ctx, event.ID); err == nil {
			event = updated
			updateTimer(event)
		}

		next := computeStatus()
		if next != lastSent {
			if !send(next) {
				return
			}
			lastSent = next
		}

		if time.Now().After(event.EndTime) || event.Winner.Valid {
			return
		}
	}
}
