// region SQLite 持久化
package storage

import (
	"context"
	"database/sql"
	"time"

	"xin.vanilla/shirashi/internal/model"

	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	db.SetConnMaxLifetime(time.Hour)
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) migrate() error {
	const ddl = `
PRAGMA foreign_keys = ON;
CREATE TABLE IF NOT EXISTS settings (
	k TEXT PRIMARY KEY,
	v TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS todos (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	title TEXT NOT NULL,
	detail TEXT NOT NULL DEFAULT '',
	priority INTEGER NOT NULL DEFAULT 0,
	done INTEGER NOT NULL DEFAULT 0,
	due_at TEXT,
	item_color TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_todos_done_priority ON todos(done, priority DESC, due_at);
`
	_, err := s.db.Exec(ddl)
	return err
}

func (s *Store) Settings(ctx context.Context) (model.Settings, error) {
	out := model.DefaultSettings()
	rows, err := s.db.QueryContext(ctx, `SELECT k, v FROM settings`)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return out, err
		}
		switch k {
		case "theme_primary_hex":
			out.ThemePrimaryHex = v
		case "window_mode":
			out.WindowMode = model.WindowMode(v)
		case "click_through":
			out.ClickThrough = v == "1" || v == "true"
		}
	}
	return out, rows.Err()
}

func (s *Store) SaveSettings(ctx context.Context, st model.Settings) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	upsert := func(k, v string) error {
		_, e := tx.ExecContext(ctx,
			`INSERT INTO settings(k,v) VALUES(?,?) ON CONFLICT(k) DO UPDATE SET v=excluded.v`,
			k, v,
		)
		return e
	}
	if err := upsert("theme_primary_hex", st.ThemePrimaryHex); err != nil {
		return err
	}
	if err := upsert("window_mode", string(st.WindowMode)); err != nil {
		return err
	}
	ct := "false"
	if st.ClickThrough {
		ct = "true"
	}
	if err := upsert("click_through", ct); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) ListTodos(ctx context.Context) ([]model.Todo, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, title, detail, priority, done, due_at, item_color, created_at, updated_at
		 FROM todos ORDER BY done ASC, priority DESC, 
		 CASE WHEN due_at IS NULL THEN 1 ELSE 0 END, due_at ASC, id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []model.Todo
	for rows.Next() {
		var t model.Todo
		var due sql.NullString
		if err := rows.Scan(&t.ID, &t.Title, &t.Detail, &t.Priority, &t.Done, &due, &t.ItemColor, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		if due.Valid && due.String != "" {
			parsed, err := time.Parse(time.RFC3339, due.String)
			if err == nil {
				t.DueAt = &parsed
			}
		}
		list = append(list, t)
	}
	return list, rows.Err()
}

func (s *Store) InsertTodo(ctx context.Context, t model.Todo) (int64, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	var due any
	if t.DueAt != nil {
		due = t.DueAt.UTC().Format(time.RFC3339)
	}
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO todos(title,detail,priority,done,due_at,item_color,created_at,updated_at)
		 VALUES(?,?,?,?,?,?,?,?)`,
		t.Title, t.Detail, t.Priority, t.Done, due, t.ItemColor, now, now,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) UpdateTodo(ctx context.Context, t model.Todo) error {
	now := time.Now().UTC().Format(time.RFC3339)
	var due any
	if t.DueAt != nil {
		due = t.DueAt.UTC().Format(time.RFC3339)
	}
	_, err := s.db.ExecContext(ctx,
		`UPDATE todos SET title=?, detail=?, priority=?, done=?, due_at=?, item_color=?, updated_at=?
		 WHERE id=?`,
		t.Title, t.Detail, t.Priority, t.Done, due, t.ItemColor, now, t.ID,
	)
	return err
}

func (s *Store) DeleteTodo(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM todos WHERE id=?`, id)
	return err
}

func (s *Store) GetTodo(ctx context.Context, id int64) (model.Todo, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, title, detail, priority, done, due_at, item_color, created_at, updated_at FROM todos WHERE id=?`, id)
	var t model.Todo
	var due sql.NullString
	if err := row.Scan(&t.ID, &t.Title, &t.Detail, &t.Priority, &t.Done, &due, &t.ItemColor, &t.CreatedAt, &t.UpdatedAt); err != nil {
		return t, err
	}
	if due.Valid && due.String != "" {
		parsed, err := time.Parse(time.RFC3339, due.String)
		if err == nil {
			t.DueAt = &parsed
		}
	}
	return t, nil
}

func (s *Store) DueNotDone(ctx context.Context, before time.Time) ([]model.Todo, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, title, detail, priority, done, due_at, item_color, created_at, updated_at
		 FROM todos WHERE done=0 AND due_at IS NOT NULL AND due_at <= ?`,
		before.UTC().Format(time.RFC3339),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []model.Todo
	for rows.Next() {
		var t model.Todo
		var due sql.NullString
		if err := rows.Scan(&t.ID, &t.Title, &t.Detail, &t.Priority, &t.Done, &due, &t.ItemColor, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		if due.Valid {
			parsed, err := time.Parse(time.RFC3339, due.String)
			if err == nil {
				t.DueAt = &parsed
			}
		}
		list = append(list, t)
	}
	return list, rows.Err()
}

// endregion SQLite 持久化
