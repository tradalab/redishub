// Code scaffolded by scorix. Safe to edit.

package pin

import (
	"context"
	"database/sql"
	"errors"

	"github.com/tradalab/scorix/fault"

	"github.com/tradalab/rdms/internal/svc"
	"github.com/tradalab/rdms/internal/types"
)

type SetLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSetLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetLogic {
	return &SetLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SetLogic) Set(params *types.UserConnectionPinReq) (*types.Empty, error) {
	if _, err := l.svcCtx.ConnectionModel.FindOne(l.ctx, params.ConnectionId); errors.Is(err, sql.ErrNoRows) {
		return nil, fault.Errorf(fault.CodeNotFound, "no connection %s", params.ConnectionId)
	} else if err != nil {
		return nil, err
	}
	if err := l.svcCtx.UserConnectionModel.Pin(l.ctx, svc.CallerKey(l.ctx), params.ConnectionId, params.Pinned); err != nil {
		return nil, err
	}
	return new(types.Empty), nil
}
