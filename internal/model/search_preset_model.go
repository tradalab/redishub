package model

import (
	"context"

	scorixsqlx "github.com/tradalab/scorix/module/sqlx"
)

var _ SearchPresetModel = (*customSearchPresetModel)(nil)

const searchPresetDeleteUserSQL = "DELETE FROM `search_preset` WHERE `user_id` = ?"

type (
	SearchPresetModel interface {
		searchPresetModel
		DeleteUser(ctx context.Context, userID string) error
	}

	customSearchPresetModel struct {
		*defaultSearchPresetModel
	}
)

func NewSearchPresetModel(conn func() scorixsqlx.Conn) SearchPresetModel {
	return &customSearchPresetModel{
		defaultSearchPresetModel: newDefaultSearchPresetModel(conn),
	}
}

func (m *customSearchPresetModel) DeleteUser(ctx context.Context, userID string) error {
	conn := scorixsqlx.From(ctx, m.conn)
	_, err := conn.ExecContext(ctx, conn.Rebind(searchPresetDeleteUserSQL), userID)
	return err
}
