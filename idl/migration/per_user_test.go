package migration

import (
	"context"
	"testing"

	"github.com/pressly/goose/v3"
)

func TestPresetsFromBeforeOwnersBecomeShared(t *testing.T) {
	db := openDB(t)
	if err := goose.SetDialect("sqlite3"); err != nil {
		t.Fatal(err)
	}
	goose.SetBaseFS(FS)
	goose.SetLogger(goose.NopLogger())
	defer goose.SetBaseFS(nil)

	if err := goose.UpToContext(context.Background(), db, Dir, 7); err != nil {
		t.Fatalf("migrate to version 7: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO search_preset (id, name) VALUES ('p1', 'old')`); err != nil {
		t.Fatal(err)
	}

	if err := runMigrations(t, db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	var owner string
	if err := db.QueryRow(`SELECT user_id FROM search_preset WHERE id = 'p1'`).Scan(&owner); err != nil {
		t.Fatalf("read the owner of a preset that predates the column: %v", err)
	}
	if owner != "" {
		t.Fatalf("an old preset got owner %q, want none (shared)", owner)
	}
	for _, table := range []string{"user_connection", "user_setting"} {
		have := columnsOf(t, db, table)
		for _, want := range schemaColumns(t, table) {
			if !have[want] {
				t.Errorf("%s.%s missing after migrating", table, want)
			}
		}
	}
}
