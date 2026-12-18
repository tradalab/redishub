package migration

import (
	"context"
	"database/sql"

	"github.com/pressly/goose/v3"
	scorixsqlx "github.com/tradalab/scorix/module/sqlx"
)

func init() {
	goose.AddNamedMigrationContext("00008_per_user.go", upPerUser, downPerUser)
}

const createUserConnection = `CREATE TABLE IF NOT EXISTS user_connection (
    id            TEXT PRIMARY KEY,
    user_id       TEXT NOT NULL DEFAULT '',
    connection_id TEXT NOT NULL DEFAULT '',
    pinned        INTEGER NOT NULL DEFAULT 0,
    last_opened   DATETIME,
    created_at    DATETIME,
    updated_at    DATETIME,
    deleted_at    DATETIME,
    UNIQUE (user_id, connection_id)
)`

const createUserSetting = `CREATE TABLE IF NOT EXISTS user_setting (
    id          TEXT PRIMARY KEY,
    user_id     TEXT NOT NULL DEFAULT '',
    name        TEXT NOT NULL DEFAULT '',
    value       TEXT NOT NULL DEFAULT '',
    created_at  DATETIME,
    updated_at  DATETIME,
    deleted_at  DATETIME,
    UNIQUE (user_id, name)
)`

func upPerUser(ctx context.Context, tx *sql.Tx) error {
	if err := scorixsqlx.AddColumn(ctx, tx, "search_preset", "user_id", "TEXT NOT NULL DEFAULT ''"); err != nil {
		return err
	}
	for _, stmt := range []string{createUserConnection, createUserSetting} {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}

func downPerUser(context.Context, *sql.Tx) error { return nil }
