package realtime

import (
	"encoding/json"
	"testing"
)

func TestNotifierCoalescesQueuedKeys(t *testing.T) {
	t.Parallel()

	n := newQueuedTestNotifier()

	payload := NotificationPayload{
		EventID: int32Ptr(10),
	}
	data, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("failed to marshal payload: %v", err)
	}

	n.HandleNotification(EventsChannel, string(data))
	n.HandleNotification(EventsChannel, string(data))
	n.HandleNotification(EventsChannel, string(data))

	if got := len(n.queue); got != 1 {
		t.Fatalf("expected one queued key, got %d", got)
	}
	if got := len(n.pending); got != 1 {
		t.Fatalf("expected one pending key, got %d", got)
	}
	if got := len(n.wake); got != 1 {
		t.Fatalf("expected one wake token, got %d", got)
	}

	key, ok := n.dequeue()
	if !ok {
		t.Fatalf("expected queued key")
	}
	if want := EventKey(10); key != want {
		t.Fatalf("unexpected dequeued key: got %q want %q", key, want)
	}
	if _, ok := n.pending[key]; ok {
		t.Fatalf("expected pending key to clear after dequeue")
	}

	n.HandleNotification(EventsChannel, string(data))
	if got := len(n.queue); got != 1 {
		t.Fatalf("expected key to be queueable again after dequeue, got %d entries", got)
	}
}

func TestNotifierQueuesDistinctKeysIndependently(t *testing.T) {
	t.Parallel()

	n := newQueuedTestNotifier()

	firstPayload := NotificationPayload{
		EventID: int32Ptr(10),
	}
	firstData, err := json.Marshal(firstPayload)
	if err != nil {
		t.Fatalf("failed to marshal first payload: %v", err)
	}
	secondPayload := NotificationPayload{
		EventID: int32Ptr(10),
		UserID:  int32Ptr(5),
	}
	secondData, err := json.Marshal(secondPayload)
	if err != nil {
		t.Fatalf("failed to marshal second payload: %v", err)
	}

	n.HandleNotification(EventsChannel, string(firstData))
	n.HandleNotification(betsChannel, string(secondData))

	if got := len(n.queue); got != 2 {
		t.Fatalf("expected event and user-event keys queued, got %d entries", got)
	}
	if got := len(n.pending); got != 2 {
		t.Fatalf("expected two pending keys, got %d", got)
	}
	if got := len(n.wake); got != 1 {
		t.Fatalf("expected one wake token for non-empty queue, got %d", got)
	}

	key, ok := n.dequeue()
	if !ok || key != EventKey(10) {
		t.Fatalf("expected first dequeued key %q, got %q ok=%v", EventKey(10), key, ok)
	}
	key, ok = n.dequeue()
	if !ok || key != UserEventKey(5, 10) {
		t.Fatalf("expected second dequeued key %q, got %q ok=%v", UserEventKey(5, 10), key, ok)
	}
}

func TestNewTestNotifierClose(t *testing.T) {
	t.Parallel()

	n := NewTestNotifier()
	if err := n.Close(); err != nil {
		t.Fatalf("close notifier: %v", err)
	}
}

func newQueuedTestNotifier() *Notifier {
	return &Notifier{
		Subs:    make(map[string]map[chan struct{}]struct{}),
		pending: make(map[string]struct{}),
		wake:    make(chan struct{}, 1),
		stop:    make(chan struct{}),
	}
}

func int32Ptr(v int32) *int32 {
	return &v
}
