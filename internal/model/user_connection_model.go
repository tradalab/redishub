// Code scaffolded by scorix. Safe to edit.

package model

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	scorixsqlx "github.com/tradalab/scorix/module/sqlx"
)

var _ UserConnectionModel = (*customUserConnectionModel)(nil)

const (
	userConnectionForUserSQL = "SELECT `id`,`user_id`,`connection_id`,`pinned`,`last_opened`,`created_at`,`updated_at`,`deleted_at` FROM `user_connection` WHERE `user_id` = ? AND `deleted_at` IS NULL"
	userConnectionPinSQL     = "INSERT INTO `user_connection` (`id`,`user_id`,`connection_id`,`pinned`,`created_at`,`updated_at`) VALUES (?,?,?,?,?,?) " +
		"ON CONFLICT (`user_id`,`connection_id`) DO UPDATE SET `pinned` = excluded.`pinned`, `updated_at` = excluded.`updated_at`, `deleted_at` = NULL"
	userConnectionOpenedSQL = "INSERT INTO `user_connection` (`id`,`user_id`,`connection_id`,`last_opened`,`created_at`,`updated_at`) VALUES (?,?,?,?,?,?) " +
		"ON CONFLICT (`user_id`,`connection_id`) DO UPDATE SET `last_opened` = excluded.`last_opened`, `updated_at` = excluded.`updated_at`, `deleted_at` = NULL"
	userConnectionDeleteConnectionSQL = "DELETE FROM `user_connection` WHERE `connection_id` = ?"
	userConnectionDeleteUserSQL       = "DELETE FROM `user_connection` WHERE `user_id` = ?"
)

type (
	UserConnectionModel interface {
		userConnectionModel
		ForUser(ctx context.Context, userID string) ([]*UserConnection, error)
		Pin(ctx context.Context, userID, connectionID string, pinned bool) error
		Opened(ctx context.Context, userID, connectionID string, at time.Time) error
		DeleteConnection(ctx context.Context, connectionID string) error
		DeleteUser(ctx context.Context, userID string) error
	}

	customUserConnectionModel struct {
		*defaultUserConnectionModel
	}
)

func NewUserConnectionModel(conn func() scorixsqlx.Conn) UserConnectionModel {
	return &customUserConnectionModel{
		defaultUserConnectionModel: newDefaultUserConnectionModel(conn),
	}
}

func (m *customUserConnectionModel) ForUser(ctx context.Context, userID string) ([]*UserConnection, error) {
	conn := scorixsqlx.From(ctx, m.conn)
	var rs []*UserConnection
	err := sqlx.SelectContext(ctx, conn, &rs, conn.Rebind(userConnectionForUserSQL), userID)
	return rs, err
}

func (m *customUserConnectionModel) Pin(ctx context.Context, userID, connectionID string, pinned bool) error {
	conn := scorixsqlx.From(ctx, m.conn)
	now := time.Now().UTC()
	flag := int64(0)
	if pinned {
		flag = 1
	}
	_, err := conn.ExecContext(ctx, conn.Rebind(userConnectionPinSQL), uuid.NewString(), userID, connectionID, flag, now, now)
	return err
}

func (m *customUserConnectionModel) Opened(ctx context.Context, userID, connectionID string, at time.Time) error {
	conn := scorixsqlx.From(ctx, m.conn)
	now := time.Now().UTC()
	_, err := conn.ExecContext(ctx, conn.Rebind(userConnectionOpenedSQL), uuid.NewString(), userID, connectionID, at.UTC(), now, now)
	return err
}

func (m *customUserConnectionModel) DeleteConnection(ctx context.Context, connectionID string) error {
	conn := scorixsqlx.From(ctx, m.conn)
	_, err := conn.ExecContext(ctx, conn.Rebind(userConnectionDeleteConnectionSQL), connectionID)
	return err
}

func (m *customUserConnectionModel) DeleteUser(ctx context.Context, userID string) error {
	conn := scorixsqlx.From(ctx, m.conn)
	_, err := conn.ExecContext(ctx, conn.Rebind(userConnectionDeleteUserSQL), userID)
	return err
}
