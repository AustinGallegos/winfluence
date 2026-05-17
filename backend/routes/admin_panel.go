package routes

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	dbpkg "github.com/AustinGallegos/Parimutuel/backend/db"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"

	"github.com/gin-gonic/gin"
)

var hexColorPattern = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)

const initialPoolSeedAmount int64 = 1000

type validationError struct {
	msg string
}

func (e *validationError) Error() string {
	return e.msg
}

func newValidationError(msg string) error {
	return &validationError{msg: msg}
}

func normalizeHexColor(value, fallback string) (string, bool) {
	if value == "" {
		return fallback, true
	}
	if !hexColorPattern.MatchString(value) {
		return "", false
	}
	return strings.ToLower(value), true
}

func parseAmericanOdds(value string) (sql.NullInt32, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return sql.NullInt32{}, nil
	}
	trimmed = strings.TrimPrefix(trimmed, "+")
	odds, err := strconv.Atoi(trimmed)
	if err != nil {
		return sql.NullInt32{}, newValidationError("invalid odds format")
	}
	if odds == 0 {
		return sql.NullInt32{}, newValidationError("invalid odds value")
	}
	return sql.NullInt32{Int32: int32(odds), Valid: true}, nil
}

func AdminPanel(c *gin.Context) {
	c.Header("Content-Type", "text/html; charset=utf-8")
	c.String(http.StatusOK, `<!DOCTYPE html>
<html>
<head><title>Admin Panel</title></head>
<body>
<h1>Create Event</h1>
<form id="eventForm" method="POST" action="/admin/event">
  <label>Name:<input type="text" name="name"/></label><br/>
  <label>Description:<input type="text" name="description"/></label><br/>
  <label>Sport:<input type="text" name="sport"/></label><br/>
  <label>Start Time (RFC3339):<input type="text" name="start_time"/></label><br/>
  <label>End Time (RFC3339):<input type="text" name="end_time"/></label><br/>
  <label>Market:
    <select name="market">
      <option value="parimutuel" selected>parimutuel</option>
      <option value="fixed">fixed</option>
    </select>
  </label><br/>
  <label>Side A Odds (American, ex: +130):<input type="text" name="side_a_odds" placeholder="+130"/></label><br/>
  <label>Side B Odds (American, ex: -120):<input type="text" name="side_b_odds" placeholder="-120"/></label><br/>
  <label>Side A:<input type="text" name="sideA"/></label><br/>
  <label>Side A Color (hex):<input type="text" name="sideAColor" value="#ef4444" pattern="^#[0-9A-Fa-f]{6}$" placeholder="#RRGGBB"/></label><br/>
  <label>Side B:<input type="text" name="sideB"/></label><br/>
  <label>Side B Color (hex):<input type="text" name="sideBColor" value="#3b82f6" pattern="^#[0-9A-Fa-f]{6}$" placeholder="#RRGGBB"/></label><br/>
  <button type="submit">Create</button>
</form>

<h1>Update Fixed Odds</h1>
<form id="updateOddsForm" method="POST" action="/admin/event/odds">
  <label>Event ID:<input type="number" name="event_id"/></label><br/>
  <label>Side A Odds (American, ex: +130):<input type="text" name="side_a_odds" placeholder="+130"/></label><br/>
  <label>Side B Odds (American, ex: -120):<input type="text" name="side_b_odds" placeholder="-120"/></label><br/>
  <button type="submit">Update Odds</button>
</form>

<h1>Payout Event</h1>
<form id="payoutForm" method="POST" action="/admin/payout">
  <label>Event ID:<input type="number" name="event_id"/></label><br/>
  <label>Winning Side:<input type="text" name="winner"/></label><br/>
  <button type="submit">Payout</button>
</form>
<script>
function getCookie(name) {
  const value = document.cookie.split('; ').find(row => row.startsWith(name + '='));
  return value ? value.split('=')[1] : '';
}
function handleSubmit(id, url) {
  document.getElementById(id).addEventListener('submit', function(e) {
    e.preventDefault();
    const csrf = getCookie('csrf_token');
    const formData = new FormData(this);
    fetch(url, {
      method: 'POST',
      headers: {'X-CSRF-Token': csrf},
      body: formData,
      credentials: 'include'
    }).then(resp => {
      if (resp.redirected) {
        window.location = resp.url;
      } else {
        resp.json().then(data => alert(data.error || 'Request failed'));
      }
    });
  });
}
handleSubmit('eventForm', '/admin/event');
handleSubmit('updateOddsForm', '/admin/event/odds');
handleSubmit('payoutForm', '/admin/payout');
</script>
</body>
</html>`)
}

type adminCreateStore interface {
	BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error)
	CreateEventTx(ctx context.Context, tx *sql.Tx, arg sqlc.CreateEventParams) (sqlc.Event, error)
	CreateActiveEventPoolTx(ctx context.Context, tx *sql.Tx, arg sqlc.CreateActiveEventPoolParams) (sqlc.ActiveEventPool, error)
}

func AdminCreateEvent(c *gin.Context, store adminCreateStore) {
	event := Event{
		Name:        c.PostForm("name"),
		Description: c.PostForm("description"),
		Sport:       c.PostForm("sport"),
		StartTime:   c.PostForm("start_time"),
		EndTime:     c.PostForm("end_time"),
		Market:      c.PostForm("market"),
		SideAOdds:   c.PostForm("side_a_odds"),
		SideBOdds:   c.PostForm("side_b_odds"),
		SideA:       c.PostForm("sideA"),
		SideB:       c.PostForm("sideB"),
		SideAColor:  c.PostForm("sideAColor"),
		SideBColor:  c.PostForm("sideBColor"),
	}

	if event.Name == "" || event.Sport == "" ||
		event.StartTime == "" || event.EndTime == "" ||
		event.SideA == "" || event.SideB == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing required fields"})
		return
	}

	if err := createEventInternal(c.Request.Context(), store, event); err != nil {
		var vErr *validationError
		if errors.As(err, &vErr) {
			c.JSON(http.StatusBadRequest, gin.H{"error": vErr.Error()})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	c.Redirect(http.StatusSeeOther, "/admin")
}

func createEventInternal(
	ctx context.Context,
	store adminCreateStore,
	event Event,
) error {

	startTime, err := time.Parse(time.RFC3339, event.StartTime)
	if err != nil {
		return newValidationError("invalid start time")
	}

	endTime, err := time.Parse(time.RFC3339, event.EndTime)
	if err != nil {
		return newValidationError("invalid end time")
	}

	sideAColor, ok := normalizeHexColor(event.SideAColor, defaultSideAColor)
	if !ok {
		return newValidationError("invalid sideA color")
	}
	sideAColor = overrideTeamColor(event.Sport, event.SideA, sideAColor)

	sideBColor, ok := normalizeHexColor(event.SideBColor, defaultSideBColor)
	if !ok {
		return newValidationError("invalid sideB color")
	}
	sideBColor = overrideTeamColor(event.Sport, event.SideB, sideBColor)

	market := strings.ToLower(strings.TrimSpace(event.Market))
	if market == "" {
		market = "parimutuel"
	}
	if market != "parimutuel" && market != "fixed" {
		return newValidationError("invalid market")
	}

	sideAOdds, err := parseAmericanOdds(event.SideAOdds)
	if err != nil {
		return err
	}

	sideBOdds, err := parseAmericanOdds(event.SideBOdds)
	if err != nil {
		return err
	}

	if market == "fixed" && (!sideAOdds.Valid || !sideBOdds.Valid) {
		return newValidationError("fixed market requires side odds")
	}

	tx, err := store.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	dbEvent, err := store.CreateEventTx(ctx, tx, sqlc.CreateEventParams{
		Name:        event.Name,
		Description: sql.NullString{String: event.Description, Valid: event.Description != ""},
		StartTime:   startTime,
		EndTime:     endTime,
		Winner:      sql.NullString{},
		Sport:       event.Sport,
		SideA:       event.SideA,
		SideB:       event.SideB,
		SideAColor:  sideAColor,
		SideBColor:  sideBColor,
		Market:      market,
		SideAOdds:   sideAOdds,
		SideBOdds:   sideBOdds,
	})
	if err != nil {
		return err
	}

	if market == "parimutuel" {
		for i := 0; i < 100; i++ {
			amount := int64(0)
			if i == 0 {
				amount = initialPoolSeedAmount
			}
			if _, err := store.CreateActiveEventPoolTx(ctx, tx, sqlc.CreateActiveEventPoolParams{
				EventID: dbEvent.ID,
				Side:    event.SideA,
				Bucket:  int32(i),
				Amount:  amount,
			}); err != nil {
				return err
			}
		}

		for i := 0; i < 100; i++ {
			amount := int64(0)
			if i == 0 {
				amount = initialPoolSeedAmount
			}
			if _, err := store.CreateActiveEventPoolTx(ctx, tx, sqlc.CreateActiveEventPoolParams{
				EventID: dbEvent.ID,
				Side:    event.SideB,
				Bucket:  int32(i),
				Amount:  amount,
			}); err != nil {
				return err
			}
		}
	}

	return tx.Commit()
}

type adminPayoutStore interface {
	PayoutEvent(ctx context.Context, eventID int32, winner string) error
}

type adminUpdateOddsStore interface {
	BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error)
	CreateEventOddsSnapshotTx(ctx context.Context, tx *sql.Tx, arg sqlc.CreateEventOddsSnapshotParams) (sqlc.EventOddsSnapshot, error)
	GetEvent(ctx context.Context, id int32) (sqlc.Event, error)
	UpdateEventOddsTx(ctx context.Context, tx *sql.Tx, arg sqlc.UpdateEventOddsParams) (sqlc.Event, error)
}

func AdminPayoutEvent(c *gin.Context, store adminPayoutStore) {
	eventIDStr := c.PostForm("event_id")
	winner := c.PostForm("winner")

	if eventIDStr == "" || winner == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing required fields"})
		return
	}

	id64, err := strconv.ParseInt(eventIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid event id"})
		return
	}

	err = payoutEventInternal(
		c.Request.Context(),
		store,
		int32(id64),
		winner,
	)

	if err != nil {
		if errors.Is(err, dbpkg.ErrInvalidWinnerSide) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid winner side"})
		} else if errors.Is(err, dbpkg.ErrEventAlreadyPaidOut) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "event already paid out"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to payout event"})
		}
		return
	}

	c.Redirect(http.StatusSeeOther, "/admin")
}

func AdminUpdateOdds(c *gin.Context, store adminUpdateOddsStore) {
	eventIDStr := c.PostForm("event_id")
	if eventIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing required fields"})
		return
	}

	id64, err := strconv.ParseInt(eventIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid event id"})
		return
	}

	sideAOdds, err := parseAmericanOdds(c.PostForm("side_a_odds"))
	if err != nil {
		var vErr *validationError
		if errors.As(err, &vErr) {
			c.JSON(http.StatusBadRequest, gin.H{"error": vErr.Error()})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to parse side a odds"})
		}
		return
	}

	sideBOdds, err := parseAmericanOdds(c.PostForm("side_b_odds"))
	if err != nil {
		var vErr *validationError
		if errors.As(err, &vErr) {
			c.JSON(http.StatusBadRequest, gin.H{"error": vErr.Error()})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to parse side b odds"})
		}
		return
	}

	if !sideAOdds.Valid || !sideBOdds.Valid {
		c.JSON(http.StatusBadRequest, gin.H{"error": "fixed market requires side odds"})
		return
	}

	ctx := c.Request.Context()
	event, err := store.GetEvent(ctx, int32(id64))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "event not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch event"})
		}
		return
	}

	if event.Market != "fixed" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "event is not fixed market"})
		return
	}

	if event.Winner.Valid {
		c.JSON(http.StatusBadRequest, gin.H{"error": "event already paid out"})
		return
	}

	now := time.Now()
	if event.StartTime.After(now) || !event.EndTime.After(now) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "event is not active"})
		return
	}

	tx, err := store.BeginTx(ctx, nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to start transaction"})
		return
	}
	defer tx.Rollback()

	updated, err := store.UpdateEventOddsTx(ctx, tx, sqlc.UpdateEventOddsParams{
		ID:        event.ID,
		SideAOdds: sideAOdds,
		SideBOdds: sideBOdds,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update odds"})
		return
	}

	if _, err := store.CreateEventOddsSnapshotTx(ctx, tx, sqlc.CreateEventOddsSnapshotParams{
		EventID:   updated.ID,
		SideAOdds: updated.SideAOdds,
		SideBOdds: updated.SideBOdds,
	}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to record odds snapshot"})
		return
	}

	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to finalize update"})
		return
	}

	c.Redirect(http.StatusSeeOther, "/admin")
}

type adminQuerier interface {
	GetEventBySportAndEndTime(ctx context.Context, arg sqlc.GetEventBySportAndEndTimeParams) (sqlc.GetEventBySportAndEndTimeRow, error)
	GetPreviousAndActiveEvent(ctx context.Context, sport string) (sqlc.GetPreviousAndActiveEventRow, error)
	ListFinishedEventsNoWinner(ctx context.Context, arg sqlc.ListFinishedEventsNoWinnerParams) ([]sqlc.ListFinishedEventsNoWinnerRow, error)
}

type Game struct {
	VISITOR_TEAM_ID  json.Number `json:"VISITOR_TEAM_ID"`
	HOME_TEAM_ID     json.Number `json:"HOME_TEAM_ID"`
	GAME_STATUS_TEXT string      `json:"GAME_STATUS_TEXT"`
	GAMEDAY          string      `json:"GAMEDAY"`
}

type Result struct {
	WL                string `json:"WL"`
	MATCHUP           string `json:"MATCHUP"`
	TEAM_ABBREVIATION string `json:"TEAM_ABBREVIATION"`
}

type ScheduleRequest struct {
	Sport          string                       `json:"sport"`
	ScheduleData   []Game                       `json:"schedule_data"`
	OddsData       map[string]map[string]string `json:"odds_data"`
	WinnerData     []Result                     `json:"winner_data"`
	TeamAbbrToNick map[string]string            `json:"team_abbr_to_nick"`
	TeamIDToNick   map[string]string            `json:"team_id_to_nick"`
}

type Event struct {
	Name        string `json:"name"`
	StartTime   string `json:"start_time"`
	EndTime     string `json:"end_time"`
	SideA       string `json:"sideA"`
	SideB       string `json:"sideB"`
	Description string `json:"description"`
	Sport       string `json:"sport"`
	Market      string `json:"market"`
	SideAOdds   string `json:"sideAOdds"`
	SideBOdds   string `json:"sideBOdds"`
	SideAColor  string `json:"sideAColor"`
	SideBColor  string `json:"sideBColor"`
}

func AdminAutomatedEvent(c *gin.Context, queries adminQuerier, createStore adminCreateStore, payoutStore adminPayoutStore) {
	ctx := c.Request.Context()
	var req ScheduleRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to parse json"})
		return
	}

	teamAbbrToNick := req.TeamAbbrToNick
	teamIDToNick := req.TeamIDToNick
	sport := req.Sport
	games := req.ScheduleData
	odds := req.OddsData
	winners := req.WinnerData

	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get LA time"})
		return
	}

	now := time.Now().In(loc)
	currentTime := now.Format("3:04 PM")

	previousActiveEvent, err := queries.GetPreviousAndActiveEvent(ctx, sport)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get previous/active event"})
		return
	}

	games_created := []string{}
	paid := []string{}
	errs := []string{}

	hasPrevious := !previousActiveEvent.EndTime.IsZero()

	markets := [2]string{"parimutuel", "fixed"}
	for _, market := range markets {
		for _, game := range games {

			if string(game.VISITOR_TEAM_ID) == "" || string(game.HOME_TEAM_ID) == "" {
				continue
			}

			awayTeam, ok := teamIDToNick[string(game.VISITOR_TEAM_ID)]
			if !ok {
				errs = append(errs, fmt.Sprintf("missing away team: %s", game.VISITOR_TEAM_ID))
				continue
			}
			homeTeam, ok := teamIDToNick[string(game.HOME_TEAM_ID)]
			if !ok {
				errs = append(errs, fmt.Sprintf("missing home team: %s", game.HOME_TEAM_ID))
				continue
			}

			eventName := fmt.Sprintf("%s vs. %s", awayTeam, homeTeam)

			var endTimeStr string
			var t time.Time
			if game.GAMEDAY == "" {
				continue
			} else {
				t, _ = time.ParseInLocation("2006-01-02", game.GAMEDAY, loc)
				endTimeStr, err = toRFC3339(t, game.GAME_STATUS_TEXT)
			}
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to convert game time to rfc3339"})
				return
			}

			dayName := t.Weekday().String()

			parsedEndTime, err := time.Parse(time.RFC3339, endTimeStr)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "invalid computed end time"})
				return
			}

			endTimeKey := parsedEndTime.UTC().Format(time.RFC3339)

			args := sqlc.GetEventBySportAndEndTimeParams{
				Name:    eventName,
				EndTime: parsedEndTime,
				Sport:   sport,
				Market:  market,
			}
			_, err = queries.GetEventBySportAndEndTime(ctx, args)
			if err != nil && err != sql.ErrNoRows {
				c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("failed to try to find existing event: %v", err)})
				return
			} else if err == nil {
				errs = append(errs, fmt.Sprintf("%s already exists", eventName))
				continue
			}

			sideAOdds := ""
			sideBOdds := ""
			if market == "fixed" {
				eventOdds, ok := odds[eventName]
				if !ok {
					errs = append(errs, fmt.Sprintf(
						"missing odds for event %s",
						eventName,
					))
					continue
				}

				sideAOdds, ok = eventOdds["away_odds"]
				if !ok || sideAOdds == "" {
					errs = append(errs, fmt.Sprintf(
						"missing away odds for event %s",
						eventName,
					))
					continue
				}

				sideBOdds, ok = eventOdds["home_odds"]
				if !ok || sideBOdds == "" {
					errs = append(errs, fmt.Sprintf(
						"missing home odds for event %s",
						eventName,
					))
					continue
				}
			}

			event := Event{
				Name:        eventName,
				EndTime:     endTimeKey,
				SideA:       awayTeam,
				SideB:       homeTeam,
				SideAOdds:   sideAOdds,
				SideBOdds:   sideBOdds,
				Description: fmt.Sprintf("%s Matchup", dayName),
				Sport:       sport,
				Market:      market,
			}

			if hasPrevious {
				nyTime := previousActiveEvent.EndTime.In(loc)
				event.StartTime = nyTime.Format(time.RFC3339)
			} else {
				startTime, err := toRFC3339(now, currentTime)
				parsedStartTime, err := time.Parse(time.RFC3339, startTime)
				event.StartTime = parsedStartTime.UTC().Format(time.RFC3339)
				if err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to convert now time to rfc3339"})
					return
				}
			}

			if err := createEventInternal(ctx, createStore, event); err != nil {
				errs = append(errs, fmt.Sprintf("failed to create event: %s", err))
			} else {
				games_created = append(games_created, eventName)
			}

		}

		arg := sqlc.ListFinishedEventsNoWinnerParams{
			Sport:  sport,
			Market: market,
		}
		finishedEventsRows, err := queries.ListFinishedEventsNoWinner(ctx, arg)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get finished events with no winner"})
			return
		}
		finishedEvents := make(map[string]int32)
		for _, row := range finishedEventsRows {
			finishedEvents[row.Name] = row.ID
		}

		for _, row := range winners {
			if row.WL != "W" {
				continue
			}

			sides := strings.Fields(row.MATCHUP)
			if len(sides) < 3 {
				errs = append(errs, fmt.Sprintf("invalid matchup format: %s", row.MATCHUP))
				continue
			}

			var away, home string
			if sides[1] == "@" {
				away = teamAbbrToNick[sides[0]]
				home = teamAbbrToNick[sides[2]]
			} else {
				away = teamAbbrToNick[sides[2]]
				home = teamAbbrToNick[sides[0]]
			}

			if away == "" || home == "" {
				errs = append(errs, fmt.Sprintf("missing team nick for matchup: %s", row.MATCHUP))
				continue
			}

			matchup := fmt.Sprintf("%s vs. %s", away, home)

			eventID, ok := finishedEvents[matchup]
			if !ok {
				continue
			}

			winner, ok := teamAbbrToNick[row.TEAM_ABBREVIATION]
			if !ok {
				errs = append(errs, fmt.Sprintf("missing winner team abbr: %s", row.TEAM_ABBREVIATION))
				continue
			}

			if err := payoutEventInternal(
				ctx,
				payoutStore,
				eventID,
				winner,
			); err != nil {
				errs = append(errs, fmt.Sprintf(
					"payout failed for %s: %v",
					matchup,
					err,
				))
				continue
			}

			paid = append(paid, matchup)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"status":        "ok",
		"games_created": games_created,
		"games_paid":    paid,
		"errors":        errs,
	})
}

func toRFC3339(date time.Time, timeStr string) (string, error) {
	et, _ := time.LoadLocation("America/New_York")
	pt, _ := time.LoadLocation("America/Los_Angeles")

	timeStr = strings.TrimSpace(timeStr)
	timeStr = strings.Replace(timeStr, " ET", "", 1)
	timeStr = strings.ToUpper(timeStr)

	dateStr := date.In(et).Format("2006-01-02")

	dtET, err := time.ParseInLocation(
		"2006-01-02 3:04 PM",
		dateStr+" "+timeStr,
		et,
	)
	if err != nil {
		return "", err
	}
	dtPT := dtET.In(pt)

	return dtPT.Format(time.RFC3339), nil
}

func payoutEventInternal(
	ctx context.Context,
	store adminPayoutStore,
	eventID int32,
	winner string,
) error {

	if winner == "" {
		return errors.New("missing winner")
	}

	if err := store.PayoutEvent(ctx, eventID, winner); err != nil {
		return err
	}

	return nil
}
