package realtime

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/lib/pq"
)

type Subscriber interface {
	Subscribe(ctx context.Context, key string) <-chan struct{}
}

type Notifier struct {
	listener *pq.Listener

	mu      sync.RWMutex
	Subs    map[string]map[chan struct{}]struct{}
	queue   []string
	pending map[string]struct{}
	closed  bool

	stop chan struct{}
	wake chan struct{}
	wg   sync.WaitGroup
}

type NotificationPayload struct {
	EventID *int32 `json:"event_id"`
	Sport   string `json:"sport"`
	UserID  *int32 `json:"user_id"`
}

const (
	EventsChannel           = "events_updates"
	activeEventPoolsChannel = "active_event_pools_updates"
	betsChannel             = "bets_updates"
	NotificationsChannel    = "notifications_updates"
)

func NewNotifier(connStr string) (*Notifier, error) {
	report := func(ev pq.ListenerEventType, err error) {
		if err != nil {
			log.Printf("pq listener event %v: %v", ev, err)
		}
	}
	listener := pq.NewListener(connStr, 5*time.Second, time.Minute, report)
	channels := []string{EventsChannel, activeEventPoolsChannel, betsChannel, NotificationsChannel}
	for _, ch := range channels {
		if err := listener.Listen(ch); err != nil {
			_ = listener.Close()
			return nil, fmt.Errorf("listen on %s: %w", ch, err)
		}
	}

	n := &Notifier{
		listener: listener,
		Subs:     make(map[string]map[chan struct{}]struct{}),
		pending:  make(map[string]struct{}),
		wake:     make(chan struct{}, 1),
		stop:     make(chan struct{}),
	}
	n.wg.Add(2)
	go n.run()
	go n.dispatch()
	return n, nil
}

// exists so tests can exercise the same dispatch lifecycle as production
func NewTestNotifier() *Notifier {
	n := &Notifier{
		Subs:    make(map[string]map[chan struct{}]struct{}),
		pending: make(map[string]struct{}),
		wake:    make(chan struct{}, 1),
		stop:    make(chan struct{}),
	}
	n.wg.Add(1)
	go n.dispatch()
	return n
}

func (n *Notifier) run() {
	defer n.wg.Done()
	for {
		select {
		case <-n.stop:
			return
		case notification := <-n.listener.Notify:
			if notification == nil {
				continue
			}
			n.HandleNotification(notification.Channel, notification.Extra)
		}
	}
}

func (n *Notifier) dispatch() {
	defer n.wg.Done()
	for {
		select {
		case <-n.stop:
			return
		case <-n.wake:
		}

		for {
			key, ok := n.dequeue()
			if !ok {
				break
			}
			n.broadcast(key)
		}
	}
}

func (n *Notifier) HandleNotification(channel, extra string) {
	if extra == "" {
		return
	}

	var payload NotificationPayload
	if err := json.Unmarshal([]byte(extra), &payload); err != nil {
		log.Printf("failed to decode notification payload for %s: %v", channel, err)
		return
	}

	var keys []string
	if payload.Sport != "" {
		keys = append(keys, SportKey(payload.Sport))
	}
	if payload.EventID != nil {
		keys = append(keys, EventKey(*payload.EventID))
		if payload.UserID != nil {
			keys = append(keys, UserEventKey(*payload.UserID, *payload.EventID))
		}
	} else if payload.UserID != nil {
		keys = append(keys, UserKey(*payload.UserID))
	}
	n.enqueue(keys...)
}

func (n *Notifier) broadcast(keys ...string) {
	n.mu.RLock()
	defer n.mu.RUnlock()

	for _, key := range keys {
		if key == "" {
			continue
		}
		subs := n.Subs[key]
		for ch := range subs {
			select {
			case ch <- struct{}{}:
			default:
			}
		}
	}
}

func (n *Notifier) enqueue(keys ...string) {
	n.mu.Lock()
	if n.pending == nil {
		n.pending = make(map[string]struct{})
	}

	queued := false
	for _, key := range keys {
		if key == "" {
			continue
		}
		if _, ok := n.pending[key]; ok {
			continue
		}
		n.pending[key] = struct{}{}
		n.queue = append(n.queue, key)
		queued = true
	}
	n.mu.Unlock()

	if queued && n.wake != nil {
		select {
		case n.wake <- struct{}{}:
		default:
		}
	}
}

func (n *Notifier) dequeue() (string, bool) {
	n.mu.Lock()
	defer n.mu.Unlock()

	if len(n.queue) == 0 {
		return "", false
	}

	key := n.queue[0]
	n.queue = n.queue[1:]
	delete(n.pending, key)
	return key, true
}

func (n *Notifier) Subscribe(ctx context.Context, key string) <-chan struct{} {
	ch := make(chan struct{}, 1)

	if ctx.Err() != nil {
		close(ch)
		return ch
	}

	n.mu.Lock()
	if n.closed {
		n.mu.Unlock()
		close(ch)
		return ch
	}
	if n.Subs == nil {
		n.Subs = make(map[string]map[chan struct{}]struct{})
	}
	if _, ok := n.Subs[key]; !ok {
		n.Subs[key] = make(map[chan struct{}]struct{})
	}
	n.Subs[key][ch] = struct{}{}
	n.mu.Unlock()

	go func() {
		<-ctx.Done()
		n.mu.Lock()
		if subs, ok := n.Subs[key]; ok {
			delete(subs, ch)
			if len(subs) == 0 {
				delete(n.Subs, key)
			}
		}
		n.mu.Unlock()
		close(ch)
	}()

	return ch
}

func (n *Notifier) Close() error {
	n.mu.Lock()
	if n.closed {
		n.mu.Unlock()
		return nil
	}
	n.closed = true
	n.mu.Unlock()

	close(n.stop)
	n.wg.Wait()
	if n.listener == nil {
		return nil
	}
	return n.listener.Close()
}

func SportKey(sport string) string {
	return "sport:" + strings.ToLower(sport)
}

func EventKey(eventID int32) string {
	return fmt.Sprintf("event:%d", eventID)
}

func UserKey(userID int32) string {
	return fmt.Sprintf("user:%d", userID)
}

func UserEventKey(userID, eventID int32) string {
	return fmt.Sprintf("user:%d:event:%d", userID, eventID)
}
