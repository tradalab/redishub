package migration

import (
	"context"
	"database/sql"

	"github.com/pressly/goose/v3"
	scorixsqlx "github.com/tradalab/scorix/module/sqlx"
)

func init() {
	goose.AddNamedMigrationContext("00007_per_user_credentials.go", upPerUserCredentials, downPerUserCredentials)
}

const createConnectionCredential = `CREATE TABLE IF NOT EXISTS connection_credential (
    id            TEXT PRIMARY KEY,
    connection_id TEXT NOT NULL DEFAULT '',
    user_id       TEXT NOT NULL DEFAULT '',
    username      TEXT NOT NULL DEFAULT '',
    password      TEXT NOT NULL DEFAULT '',
    created_at    DATETIME,
    updated_at    DATETIME,
    deleted_at    DATETIME,
    UNIQUE (connection_id, user_id)
)`

func upPerUserCredentials(ctx context.Context, tx *sql.Tx) error {
	if err := scorixsqlx.AddColumn(ctx, tx, "connection", "credential_mode", "TEXT NOT NULL DEFAULT 'shared'"); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, createConnectionCredential)
	return err
}

func downPerUserCredentials(context.Context, *sql.Tx) error { return nil }
