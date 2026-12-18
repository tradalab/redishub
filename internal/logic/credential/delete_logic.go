// Code scaffolded by scorix. Safe to edit.

package credential

import (
	"context"

	"github.com/tradalab/rdms/internal/svc"
	"github.com/tradalab/rdms/internal/types"
)

type DeleteLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteLogic {
	return &DeleteLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteLogic) Delete(params *types.CredentialGetReq) (*types.Empty, error) {
	owner := svc.CallerKey(l.ctx)
	if err := l.svcCtx.ConnectionCredentialModel.DeleteFor(l.ctx, params.ConnectionId, owner); err != nil {
		return nil, err
	}
	l.svcCtx.RedisManager.RemoveOwned(params.ConnectionId, owner)
	return new(types.Empty), nil
}
