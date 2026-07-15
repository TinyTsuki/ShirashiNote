package wailsapp

import "testing"

func TestStickyWindowNameIsStablePerTodo(t *testing.T) {
	if got, want := stickyWindowName(42), "sticky-42"; got != want {
		t.Fatalf("stickyWindowName(42) = %q, want %q", got, want)
	}
}
