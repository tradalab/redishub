// Code scaffolded by scorix. Safe to edit.

package model

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	scorixsqlx "github.com/tradalab/scorix/module/sqlx"
)

var _ UserSettingModel = (*customUserSettingModel)(nil)

const (
	userSettingForUserSQL = "SELECT `id`,`user_id`,`name`,`value`,`created_at`,`updated_at`,`deleted_at` FROM `user_setting` WHERE `user_id` = ? AND `deleted_at` IS NULL"
	userSettingPutSQL     = "INSERT INTO `user_setting` (`id`,`user_id`,`name`,`value`,`created_at`,`updated_at`) VALUES (?,?,?,?,?,?) " +
		"ON CONFLICT (`user_id`,`name`) DO UPDATE SET `value` = excluded.`value`, `updated_at` = excluded.`updated_at`, `deleted_at` = NULL"
	userSettingClearSQL      = "DELETE FROM `user_setting` WHERE `user_id` = ? AND `name` = ?"
	userSettingDeleteUserSQL = "DELETE FROM `user_setting` WHERE `user_id` = ?"
)

type (
	UserSettingModel interface {
		userSettingModel
		ForUser(ctx context.Context, userID string) ([]*UserSetting, error)
		Put(ctx context.Context, userID, name, value string) error
		DeleteUser(ctx context.Context, userID string) error
	}

	customUserSettingModel struct {
		*defaultUserSettingModel
	}
)

func NewUserSettingModel(conn func() scorixsqlx.Conn) UserSettingModel {
	return &customUserSettingModel{
		defaultUserSettingModel: newDefaultUserSettingModel(conn),
	}
}

func (m *customUserSettingModel) ForUser(ctx context.Context, userID string) ([]*UserSetting, error) {
	conn := scorixsqlx.From(ctx, m.conn)
	var rs []*UserSetting
	err := sqlx.SelectContext(ctx, conn, &rs, conn.Rebind(userSettingForUserSQL), userID)
	return rs, err
}

func (m *customUserSettingModel) Put(ctx context.Context, userID, name, value string) error {
	conn := scorixsqlx.From(ctx, m.conn)
	if value == "" {
		_, err := conn.ExecContext(ctx, conn.Rebind(userSettingClearSQL), userID, name)
		return err
	}
	now := time.Now().UTC()
	_, err := conn.ExecContext(ctx, conn.Rebind(userSettingPutSQL), uuid.NewString(), userID, name, value, now, now)
	return err
}

func (m *customUserSettingModel) DeleteUser(ctx context.Context, userID string) error {
	conn := scorixsqlx.From(ctx, m.conn)
	_, err := conn.ExecContext(ctx, conn.Rebind(userSettingDeleteUserSQL), userID)
	return err
}
