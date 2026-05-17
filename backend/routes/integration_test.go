package routes_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	dbpkg "github.com/AustinGallegos/Parimutuel/backend/db"
	"github.com/AustinGallegos/Parimutuel/backend/routes"

	"github.com/gin-gonic/gin"
)

type fakeDriver struct{}

func (d *fakeDriver) Open(name string) (driver.Conn, error) {
	return &fakeConn{}, nil
}

type fakeConn struct{}

func (c *fakeConn) Prepare(query string) (driver.Stmt, error) {
	return nil, errors.New("not implemented")
}
func (c *fakeConn) Close() error              { return nil }
func (c *fakeConn) Begin() (driver.Tx, error) { return nil, errors.New("not implemented") }

func (c *fakeConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	switch {
	case strings.Contains(query, "FROM events"):
		start := time.Now().Add(-time.Hour)
		end := time.Now().Add(time.Hour)
		row := []driver.Value{
			int64(1),
			"match",
			"Exciting matchup",
			start,
			end,
			nil,
			"nfl",
			"Team A",
			"Team B",
			"#ef4444",
			"#3b82f6",
			"parimutuel",
			nil,
			nil,
		}
		return &simpleRows{cols: []string{"id", "name", "description", "start_time", "end_time", "winner", "sport", "side_a", "side_b", "side_a_color", "side_b_color", "market", "side_a_odds", "side_b_odds"}, data: [][]driver.Value{row}}, nil
	case strings.Contains(query, "FROM active_event_pools"):
		rows := [][]driver.Value{{"A", "10"}, {"B", "20"}}
		return &simpleRows{cols: []string{"side", "amount"}, data: rows}, nil
	case strings.Contains(query, "FROM users") && strings.Contains(query, "SELECT"):
		return &simpleRows{cols: []string{"id", "username", "email", "password", "is_admin", "is_verified", "balance"}, data: [][]driver.Value{}}, nil
	case strings.Contains(query, "INSERT INTO users"):
		row := []driver.Value{int64(1), "newuser", "a@b.com", "hash", false, false, "0"}
		return &simpleRows{cols: []string{"id", "username", "email", "password", "is_admin", "is_verified", "balance"}, data: [][]driver.Value{row}}, nil
	case strings.Contains(query, "UPDATE users") && strings.Contains(query, "balance"):
		row := []driver.Value{int64(1), "newuser", "a@b.com", "hash", false, false, "1000"}
		return &simpleRows{cols: []string{"id", "username", "email", "password", "is_admin", "is_verified", "balance"}, data: [][]driver.Value{row}}, nil
	case strings.Contains(query, "INSERT INTO transactions"):
		now := time.Now()
		row := []driver.Value{int64(1), int64(1), int64(1000), routes.TransactionTypeSignupBonus, nil, nil, now}
		return &simpleRows{cols: []string{"id", "user_id", "amount", "type", "event_id", "bet_id", "created_at"}, data: [][]driver.Value{row}}, nil
	default:
		return nil, fmt.Errorf("unexpected query: %s", query)
	}
}

func (c *fakeConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	if strings.Contains(query, "verification_tokens") {
		return driver.RowsAffected(1), nil
	}
	return nil, errors.New("not implemented")
}

type simpleRows struct {
	cols []string
	data [][]driver.Value
}

func (r *simpleRows) Columns() []string { return r.cols }
func (r *simpleRows) Close() error      { return nil }
func (r *simpleRows) Next(dest []driver.Value) error {
	if len(r.data) == 0 {
		return io.EOF
	}
	row := r.data[0]
	r.data = r.data[1:]
	copy(dest, row)
	return nil
}

type nopSender struct{}

func (n *nopSender) Send(to, subject, body string) error { return nil }

func TestSetupRoutesIntegration(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	sql.Register("fakedb", &fakeDriver{})
	dbh, err := sql.Open("fakedb", "")
	if err != nil {
		t.Fatalf("failed to open fake db: %v", err)
	}
	defer dbh.Close()

	store := dbpkg.NewStore(dbh)
	notifier := newStubNotifier()

	r := gin.Default()
	allowedOrigins := []string{"http://example.com"}
	r.Use(func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		for _, o := range allowedOrigins {
			if o == origin {
				c.Writer.Header().Set("Access-Control-Allow-Origin", o)
				c.Writer.Header().Set("Vary", "Origin")
				break
			}
		}
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-CSRF-Token")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	routes.SetupRoutes(r, store, &nopSender{}, allowedOrigins[0], "http://localhost:8080", "https://example.com/logo.png", notifier, routes.CookieConfig{})

	streamW := &flusherRecorder{httptest.NewRecorder()}
	req, _ := http.NewRequest("GET", "/pool?eventID=1", nil)
	req.Header.Set("Origin", "http://example.com")
	ctx, cancel := context.WithCancel(req.Context())
	req = req.WithContext(ctx)
	done := make(chan struct{})
	go func() {
		r.ServeHTTP(streamW, req)
		close(done)
	}()
	time.Sleep(10 * time.Millisecond)
	cancel()
	<-done
	if streamW.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, streamW.Code)
	}
	if streamW.Header().Get("Access-Control-Allow-Origin") != "http://example.com" {
		t.Fatalf("missing CORS header on pool route")
	}

	body := `{"username":"newuser","email":"a@b.com","password":"Password1"}`
	w := httptest.NewRecorder()
	req, _ = http.NewRequest("POST", "/signup", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://example.com")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, w.Code)
	}
	if w.Header().Get("Access-Control-Allow-Origin") != "http://example.com" {
		t.Fatalf("missing CORS header on signup route")
	}

	t.Run("login invalid credentials", func(t *testing.T) {
		body := `{"identifier":"nouser","password":"Password1"}`
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/login", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", "http://example.com")
		r.ServeHTTP(w, req)
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, w.Code)
		}
		if w.Header().Get("Access-Control-Allow-Origin") != "http://example.com" {
			t.Fatalf("missing CORS header on login route")
		}
		var resp map[string]string
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
			t.Fatalf("failed to unmarshal response: %v", err)
		}
		if resp["error"] != "Invalid credentials" {
			t.Fatalf("unexpected error message: %v", resp["error"])
		}
	})

	t.Run("logout no session", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/logout", nil)
		req.Header.Set("Origin", "http://example.com")
		r.ServeHTTP(w, req)
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, w.Code)
		}
		if w.Header().Get("Access-Control-Allow-Origin") != "http://example.com" {
			t.Fatalf("missing CORS header on logout route")
		}
		var resp map[string]string
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
			t.Fatalf("failed to unmarshal response: %v", err)
		}
		if resp["error"] != "Invalid session" {
			t.Fatalf("unexpected error message: %v", resp["error"])
		}
	})
}
