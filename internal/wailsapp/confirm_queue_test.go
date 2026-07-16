package wailsapp

import "testing"

func makeConfirmSlot(id int64, title string) *confirmSlot {
	return &confirmSlot{
		id:      id,
		payload: ConfirmParams{Title: title},
		active:  make(chan struct{}),
		ch:      make(chan bool, 1),
	}
}

func assertConfirmActive(t *testing.T, slot *confirmSlot) {
	t.Helper()
	select {
	case <-slot.active:
	default:
		t.Fatalf("confirm %d was not activated", slot.id)
	}
}

func TestConfirmQueuePromotesRequestsInFIFOOrder(t *testing.T) {
	app := &App{}
	first := makeConfirmSlot(1, "first")
	second := makeConfirmSlot(2, "second")
	third := makeConfirmSlot(3, "third")

	if !app.enqueueConfirm(first) {
		t.Fatal("first confirm should activate immediately")
	}
	if app.enqueueConfirm(second) || app.enqueueConfirm(third) {
		t.Fatal("later confirms should wait in the queue")
	}
	assertConfirmActive(t, first)

	next, err := app.resolveActiveConfirm(first.id, true)
	if err != nil || next != second {
		t.Fatalf("resolve first: next=%v err=%v", next, err)
	}
	if ok := <-first.ch; !ok {
		t.Fatal("first result should be true")
	}
	assertConfirmActive(t, second)
	payload, err := app.GetConfirmPayload(second.id)
	if err != nil || payload.Title != "second" {
		t.Fatalf("active payload = %#v, err=%v", payload, err)
	}

	next, err = app.resolveActiveConfirm(second.id, false)
	if err != nil || next != third {
		t.Fatalf("resolve second: next=%v err=%v", next, err)
	}
	if ok := <-second.ch; ok {
		t.Fatal("second result should be false")
	}
	assertConfirmActive(t, third)
}

func TestConfirmQueueTimeoutPromotesNextRequest(t *testing.T) {
	app := &App{}
	first := makeConfirmSlot(1, "first")
	second := makeConfirmSlot(2, "second")
	app.enqueueConfirm(first)
	app.enqueueConfirm(second)

	next, expired := app.expireActiveConfirm(first.id)
	if !expired || next != second {
		t.Fatalf("expire first: expired=%v next=%v", expired, next)
	}
	assertConfirmActive(t, second)
	if _, expired = app.expireActiveConfirm(first.id); expired {
		t.Fatal("stale confirm id must not expire the active request")
	}
}
