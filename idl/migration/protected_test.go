package migration

import (
	"context"
	"testing"

	"github.com/pressly/goose/v3"
)

func TestConnectionsFromBeforeProtectedStayProtectedAndNewOnesStartOff(t *testing.T) {
	db := openDB(t)
	if err := goose.SetDialect("sqlite3"); err != nil {
		t.Fatal(err)
	}
	goose.SetBaseFS(FS)
	goose.SetLogger(goose.NopLogger())
	defer goose.SetBaseFS(nil)

	if err := goose.UpToContext(context.Background(), db, Dir, 8); err != nil {
		t.Fatalf("migrate to version 8: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO connection (id, name) VALUES ('old', 'old')`); err != nil {
		t.Fatal(err)
	}
	if err := runMigrations(t, db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO connection (id, name) VALUES ('new', 'new')`); err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]int{"old": 1, "new": 0} {
		var got int
		if err := db.QueryRow(`SELECT protected FROM connection WHERE id = ?`, id).Scan(&got); err != nil {
			t.Fatalf("read protected of %s: %v", id, err)
		}
		if got != want {
			t.Errorf("connection %s has protected %d, want %d", id, got, want)
		}
	}
}

func TestProtectedRollsBackAndForward(t *testing.T) {
	db := openDB(t)
	if err := runMigrations(t, db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	goose.SetBaseFS(FS)
	defer goose.SetBaseFS(nil)
	if err := goose.DownToContext(context.Background(), db, Dir, 8); err != nil {
		t.Fatalf("roll back protected: %v", err)
	}
	if columnsOf(t, db, "connection")["protected"] {
		t.Fatal("protected survived its Down")
	}
	if err := runMigrations(t, db); err != nil {
		t.Fatalf("migrate again: %v", err)
	}
	if !columnsOf(t, db, "connection")["protected"] {
		t.Fatal("protected missing after Up again")
	}
}
