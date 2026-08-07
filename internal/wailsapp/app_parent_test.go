package wailsapp

import (
	"context"
	"path/filepath"
	"testing"

	"vanilla.xin/shirashi/internal/model"
	"vanilla.xin/shirashi/internal/storage"
)

func TestSetTodoParentNestsAndRejectsParentsWithChildren(t *testing.T) {
	ctx := context.Background()
	store, err := storage.Open(filepath.Join(t.TempDir(), "parent.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	rootA, err := store.InsertTodo(ctx, model.Todo{Title: "A"})
	if err != nil {
		t.Fatal(err)
	}
	rootB, err := store.InsertTodo(ctx, model.Todo{Title: "B"})
	if err != nil {
		t.Fatal(err)
	}
	rootC, err := store.InsertTodo(ctx, model.Todo{Title: "C"})
	if err != nil {
		t.Fatal(err)
	}
	childOfA, err := store.InsertTodo(ctx, model.Todo{Title: "A1", ParentID: rootA})
	if err != nil {
		t.Fatal(err)
	}

	app := &App{store: store}

	moved, err := app.SetTodoParent(childOfA, rootB)
	if err != nil {
		t.Fatalf("reparent A1 under B: %v", err)
	}
	if moved.ParentID != rootB {
		t.Fatalf("reparent ParentID = %d, want %d", moved.ParentID, rootB)
	}

	got, err := app.SetTodoParent(rootC, rootA)
	if err != nil {
		t.Fatalf("nest C under A: %v", err)
	}
	if got.ParentID != rootA {
		t.Fatalf("ParentID = %d, want %d", got.ParentID, rootA)
	}

	if _, err := app.SetTodoParent(rootB, rootA); err == nil {
		t.Fatal("expected error nesting a todo that already has children")
	}

	top, err := app.SetTodoParent(childOfA, 0)
	if err != nil {
		t.Fatalf("detach A1: %v", err)
	}
	if top.ParentID != 0 {
		t.Fatalf("detach ParentID = %d, want 0", top.ParentID)
	}
}
