package realtime_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	rt "github.com/AustinGallegos/Parimutuel/backend/realtime"
)

func TestHandleNotificationBroadcastsKeys(t *testing.T) {
	t.Parallel()

	n := rt.NewTestNotifier()
	defer closeNotifier(t, n)

	sportKey := rt.SportKey("Soccer")
	eventKey := rt.EventKey(10)
	userEventKey := rt.UserEventKey(5, 10)

	sportCh := make(chan struct{}, 1)
	eventCh := make(chan struct{}, 1)
	userEventCh := make(chan struct{}, 1)
	otherCh := make(chan struct{}, 1)

	n.Subs[sportKey] = map[chan struct{}]struct{}{sportCh: {}}
	n.Subs[eventKey] = map[chan struct{}]struct{}{eventCh: {}}
	n.Subs[userEventKey] = map[chan struct{}]struct{}{userEventCh: {}}
	n.Subs["ignored"] = map[chan struct{}]struct{}{otherCh: {}}

	payload := rt.NotificationPayload{
		Sport:   "Soccer",
		EventID: pointerTo(int32(10)),
		UserID:  pointerTo(int32(5)),
	}
	data, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("failed to marshal payload: %v", err)
	}

	n.HandleNotification(rt.EventsChannel, string(data))

	assertChanDrained(t, sportCh, "sport channel not notified")
	assertChanDrained(t, eventCh, "event channel not notified")
	assertChanDrained(t, userEventCh, "user event channel not notified")
	if len(otherCh) != 0 {
		t.Fatalf("unexpected notification on unrelated channel")
	}
}

func TestHandleNotificationUserOnly(t *testing.T) {
	t.Parallel()

	n := rt.NewTestNotifier()
	defer closeNotifier(t, n)
	userKey := rt.UserKey(3)
	ch := make(chan struct{}, 1)
	n.Subs[userKey] = map[chan struct{}]struct{}{ch: {}}

	payload := rt.NotificationPayload{
		Sport:   "",
		EventID: nil,
		UserID:  pointerTo(int32(3)),
	}
	data, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("failed to marshal payload: %v", err)
	}

	n.HandleNotification(rt.NotificationsChannel, string(data))

	assertChanDrained(t, ch, "user channel not notified")
}

func TestHandleNotificationIgnoresEmptyOrInvalidPayload(t *testing.T) {
	t.Parallel()

	n := rt.NewTestNotifier()
	defer closeNotifier(t, n)
	n.Subs["key"] = map[chan struct{}]struct{}{make(chan struct{}, 1): {}}

	n.HandleNotification(rt.EventsChannel, "")
	n.HandleNotification(rt.EventsChannel, "not json")
	for key, subs := range n.Subs {
		for ch := range subs {
			if len(ch) != 0 {
				t.Fatalf("expected no notifications for %s", key)
			}
		}
	}
}

func TestSubscribeLifecycle(t *testing.T) {
	t.Parallel()

	n := rt.NewTestNotifier()
	defer closeNotifier(t, n)
	ctx, cancel := context.WithCancel(context.Background())
	key := "watch"

	ch := n.Subscribe(ctx, key)
	if ch == nil {
		t.Fatalf("expected channel from Subscribe")
	}
	if subs := n.Subs[key]; len(subs) != 1 {
		t.Fatalf("expected subscription to be registered")
	}

	cancel()
	select {
	case _, ok := <-ch:
		if ok {
			t.Fatalf("expected closed channel after context cancellation")
		}
	case <-time.After(time.Second):
		t.Fatalf("timeout waiting for subscription cleanup")
	}
	if _, ok := n.Subs[key]; ok {
		t.Fatalf("expected subscription map to be cleaned up")
	}
}

func TestSubscribeWithCanceledContext(t *testing.T) {
	t.Parallel()

	n := rt.NewTestNotifier()
	defer closeNotifier(t, n)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	ch := n.Subscribe(ctx, "key")
	select {
	case _, ok := <-ch:
		if ok {
			t.Fatalf("expected closed channel")
		}
	case <-time.After(time.Second):
		t.Fatalf("timeout waiting for closed channel")
	}
	if len(n.Subs) != 0 {
		t.Fatalf("expected no subscriptions to be stored")
	}
}

func TestKeyHelpers(t *testing.T) {
	t.Parallel()

	if got := rt.SportKey("Soccer"); got != "sport:soccer" {
		t.Fatalf("unexpected sport key: %s", got)
	}
	if got := rt.EventKey(12); got != "event:12" {
		t.Fatalf("unexpected event key: %s", got)
	}
	if got := rt.UserKey(5); got != "user:5" {
		t.Fatalf("unexpected user key: %s", got)
	}
	if got := rt.UserEventKey(5, 12); got != "user:5:event:12" {
		t.Fatalf("unexpected user event key: %s", got)
	}
}

func pointerTo[T any](v T) *T {
	return &v
}

func assertChanDrained(t *testing.T, ch <-chan struct{}, msg string) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(time.Second):
		t.Fatalf("%s", msg)
	}
}

func closeNotifier(t *testing.T, n *rt.Notifier) {
	t.Helper()
	if err := n.Close(); err != nil {
		t.Fatalf("close notifier: %v", err)
	}
}
