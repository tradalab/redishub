// Code scaffolded by scorix. Safe to edit.

package model

import (
	"context"
	"database/sql"

	"github.com/jmoiron/sqlx"
	scorixsqlx "github.com/tradalab/scorix/module/sqlx"
)

var _ ConnectionCredentialModel = (*customConnectionCredentialModel)(nil)

const (
	connectionCredentialFindForSQL          = "SELECT `id`,`connection_id`,`user_id`,`username`,`password`,`created_at`,`updated_at`,`deleted_at` FROM `connection_credential` WHERE `connection_id` = ? AND `user_id` = ? AND `deleted_at` IS NULL LIMIT 1"
	connectionCredentialDeleteForSQL        = "DELETE FROM `connection_credential` WHERE `connection_id` = ? AND `user_id` = ?"
	connectionCredentialDeleteConnectionSQL = "DELETE FROM `connection_credential` WHERE `connection_id` = ?"
	connectionCredentialDeleteUserSQL       = "DELETE FROM `connection_credential` WHERE `user_id` = ?"
)

type (
	ConnectionCredentialModel interface {
		connectionCredentialModel
		FindFor(ctx context.Context, connectionID, userID string) (*ConnectionCredential, error)
		DeleteFor(ctx context.Context, connectionID, userID string) error
		DeleteConnection(ctx context.Context, connectionID string) error
		DeleteUser(ctx context.Context, userID string) error
	}

	customConnectionCredentialModel struct {
		*defaultConnectionCredentialModel
	}
)

func NewConnectionCredentialModel(conn func() scorixsqlx.Conn) ConnectionCredentialModel {
	return &customConnectionCredentialModel{
		defaultConnectionCredentialModel: newDefaultConnectionCredentialModel(conn),
	}
}

func (m *customConnectionCredentialModel) Insert(ctx context.Context, data *ConnectionCredential) (sql.Result, error) {
	enc, err := sealConnectionCredential(data)
	if err != nil {
		return nil, err
	}
	res, err := m.defaultConnectionCredentialModel.Insert(ctx, enc)
	if err == nil {
		data.ID, data.CreatedAt, data.UpdatedAt = enc.ID, enc.CreatedAt, enc.UpdatedAt
	}
	return res, err
}

func (m *customConnectionCredentialModel) Update(ctx context.Context, data *ConnectionCredential) error {
	enc, err := sealConnectionCredential(data)
	if err != nil {
		return err
	}
	if err := m.defaultConnectionCredentialModel.Update(ctx, enc); err != nil {
		return err
	}
	data.UpdatedAt = enc.UpdatedAt
	return nil
}

func (m *customConnectionCredentialModel) FindOne(ctx context.Context, id string) (*ConnectionCredential, error) {
	r, err := m.defaultConnectionCredentialModel.FindOne(ctx, id)
	if err != nil {
		return r, err
	}
	return r, openConnectionCredential(r)
}

func (m *customConnectionCredentialModel) FindMany(ctx context.Context, ids []string) ([]*ConnectionCredential, error) {
	rs, err := m.defaultConnectionCredentialModel.FindMany(ctx, ids)
	if err != nil {
		return rs, err
	}
	for _, r := range rs {
		if err := openConnectionCredential(r); err != nil {
			return rs, err
		}
	}
	return rs, nil
}

func (m *customConnectionCredentialModel) FindAll(ctx context.Context) ([]*ConnectionCredential, error) {
	rs, err := m.defaultConnectionCredentialModel.FindAll(ctx)
	if err != nil {
		return rs, err
	}
	for _, r := range rs {
		if err := openConnectionCredential(r); err != nil {
			return rs, err
		}
	}
	return rs, nil
}

func (m *customConnectionCredentialModel) FindFor(ctx context.Context, connectionID, userID string) (*ConnectionCredential, error) {
	conn := scorixsqlx.From(ctx, m.conn)
	var r ConnectionCredential
	if err := sqlx.GetContext(ctx, conn, &r, conn.Rebind(connectionCredentialFindForSQL), connectionID, userID); err != nil {
		return nil, err
	}
	return &r, openConnectionCredential(&r)
}

func (m *customConnectionCredentialModel) DeleteFor(ctx context.Context, connectionID, userID string) error {
	conn := scorixsqlx.From(ctx, m.conn)
	_, err := conn.ExecContext(ctx, conn.Rebind(connectionCredentialDeleteForSQL), connectionID, userID)
	return err
}

func (m *customConnectionCredentialModel) DeleteConnection(ctx context.Context, connectionID string) error {
	conn := scorixsqlx.From(ctx, m.conn)
	_, err := conn.ExecContext(ctx, conn.Rebind(connectionCredentialDeleteConnectionSQL), connectionID)
	return err
}

func (m *customConnectionCredentialModel) DeleteUser(ctx context.Context, userID string) error {
	conn := scorixsqlx.From(ctx, m.conn)
	_, err := conn.ExecContext(ctx, conn.Rebind(connectionCredentialDeleteUserSQL), userID)
	return err
}
