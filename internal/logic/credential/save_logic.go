// Code scaffolded by scorix. Safe to edit.

package credential

import (
	"context"
	"database/sql"
	"errors"

	"github.com/tradalab/scorix/fault"
	"github.com/tradalab/scorix/redact"

	"github.com/tradalab/rdms/internal/model"
	"github.com/tradalab/rdms/internal/svc"
	"github.com/tradalab/rdms/internal/types"
)

type SaveLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSaveLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SaveLogic {
	return &SaveLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SaveLogic) Save(params *types.CredentialReq) (*types.Empty, error) {
	conn, err := l.svcCtx.ConnectionModel.FindOne(l.ctx, params.ConnectionId)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fault.Errorf(fault.CodeNotFound, "no such connection")
	}
	if err != nil {
		return nil, err
	}
	if !svc.PerUser(conn) {
		return nil, fault.Errorf(fault.CodeInvalid, "connection %s shares one Redis sign-in; only a per_user connection keeps your own", conn.Name).With("field", "connection_id")
	}
	owner := svc.CallerKey(l.ctx)
	cred, err := l.svcCtx.ConnectionCredentialModel.FindFor(l.ctx, conn.ID, owner)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		_, err = l.svcCtx.ConnectionCredentialModel.Insert(l.ctx, &model.ConnectionCredential{
			ConnectionID: conn.ID, UserID: owner, Username: params.Username, Password: params.Password,
		})
	case err == nil:
		redact.KeepString(&params.Password, cred.Password)
		cred.Username, cred.Password = params.Username, params.Password
		err = l.svcCtx.ConnectionCredentialModel.Update(l.ctx, cred)
	}
	if err != nil {
		return nil, err
	}
	l.svcCtx.RedisManager.RemoveOwned(conn.ID, owner)
	return new(types.Empty), nil
}
