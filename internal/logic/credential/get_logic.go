// Code scaffolded by scorix. Safe to edit.

package credential

import (
	"context"
	"database/sql"
	"errors"

	"github.com/tradalab/rdms/internal/svc"
	"github.com/tradalab/rdms/internal/types"
)

type GetLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetLogic {
	return &GetLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetLogic) Get(params *types.CredentialGetReq) (*types.CredentialReq, error) {
	cred, err := l.svcCtx.ConnectionCredentialModel.FindFor(l.ctx, params.ConnectionId, svc.CallerKey(l.ctx))
	if errors.Is(err, sql.ErrNoRows) {
		return &types.CredentialReq{ConnectionId: params.ConnectionId}, nil
	}
	if err != nil {
		return nil, err
	}
	return &types.CredentialReq{ConnectionId: params.ConnectionId, Username: cred.Username, Password: cred.Password}, nil
}
