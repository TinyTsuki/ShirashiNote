package storage

import (
	"context"
	"path/filepath"
	"testing"

	"vanilla.xin/shirashi/internal/model"
)

func TestTodoStickyStateUpsertListAndCascade(t *testing.T) {
	ctx := context.Background()
	store, err := Open(filepath.Join(t.TempDir(), "sticky.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	id, err := store.InsertTodo(ctx, model.Todo{Title: "sticky task"})
	if err != nil {
		t.Fatal(err)
	}
	want := model.TodoSticky{TodoID: id, Open: true, X: -720, Y: 80, Width: 320, Height: 260}
	if err := store.SaveTodoSticky(ctx, want); err != nil {
		t.Fatal(err)
	}
	got, ok, err := store.TodoSticky(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if !ok || got != want {
		t.Fatalf("TodoSticky() = (%+v, %v), want (%+v, true)", got, ok, want)
	}
	open, err := store.OpenTodoStickies(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(open) != 1 || open[0] != want {
		t.Fatalf("OpenTodoStickies() = %+v", open)
	}

	want.Open = false
	want.X = -640
	if err := store.SaveTodoSticky(ctx, want); err != nil {
		t.Fatal(err)
	}
	open, err = store.OpenTodoStickies(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(open) != 0 {
		t.Fatalf("closed sticky returned as open: %+v", open)
	}
	var count int
	if err := store.db.QueryRow(`SELECT COUNT(*) FROM todo_stickies WHERE todo_id=?`, id).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("sticky row count = %d, want 1", count)
	}

	if err := store.DeleteTodo(ctx, id); err != nil {
		t.Fatal(err)
	}
	if err := store.db.QueryRow(`SELECT COUNT(*) FROM todo_stickies WHERE todo_id=?`, id).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("sticky row survived todo deletion: count=%d", count)
	}
}

func TestStickySchemaVersion(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "sticky.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	var version string
	if err := store.db.QueryRow(`SELECT v FROM settings WHERE k='schema_version'`).Scan(&version); err != nil {
		t.Fatal(err)
	}
	if version != "13" {
		t.Fatalf("schema_version = %q, want 13", version)
	}
}
