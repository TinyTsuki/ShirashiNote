package wailsapp

import "testing"

func makeConfirmSlot(id int64, title string) *confirmSlot {
	return &confirmSlot{
		id:      id,
		payload: ConfirmParams{Title: title},
		ch:      make(chan bool, 1),
	}
}

func TestConfirmWindowsResolveIndependently(t *testing.T) {
	app := &App{}
	first := makeConfirmSlot(1, "first")
	second := makeConfirmSlot(2, "second")
	third := makeConfirmSlot(3, "third")

	app.registerConfirm(first)
	app.registerConfirm(second)
	app.registerConfirm(third)

	payload, err := app.GetConfirmPayload(second.id)
	if err != nil || payload.Title != "second" {
		t.Fatalf("second payload = %#v, err=%v", payload, err)
	}

	resolved, err := app.resolveConfirm(second.id, true)
	if err != nil || resolved != second {
		t.Fatalf("resolve second: slot=%v err=%v", resolved, err)
	}
	if ok := <-second.ch; !ok {
		t.Fatal("second result should be true")
	}
	if _, err := app.GetConfirmPayload(first.id); err != nil {
		t.Fatalf("first confirm should remain active: %v", err)
	}
	if _, err := app.GetConfirmPayload(third.id); err != nil {
		t.Fatalf("third confirm should remain active: %v", err)
	}
}

func TestConfirmWindowTimeoutOnlyExpiresMatchingRequest(t *testing.T) {
	app := &App{}
	first := makeConfirmSlot(1, "first")
	second := makeConfirmSlot(2, "second")
	app.registerConfirm(first)
	app.registerConfirm(second)

	if !app.expireConfirm(first.id) {
		t.Fatal("first confirm should expire")
	}
	if app.expireConfirm(first.id) {
		t.Fatal("stale confirm id must not expire twice")
	}
	if _, err := app.GetConfirmPayload(second.id); err != nil {
		t.Fatalf("second confirm should remain active: %v", err)
	}
}

func TestConfirmWindowsUseDistinctCascadeSlots(t *testing.T) {
	app := &App{}
	seen := make(map[int]bool)
	for id := int64(1); id <= confirmCascadeCount; id++ {
		slot := makeConfirmSlot(id, "confirm")
		app.registerConfirm(slot)
		if seen[slot.cascade] {
			t.Fatalf("cascade slot %d was reused while still active", slot.cascade)
		}
		seen[slot.cascade] = true
	}
}
