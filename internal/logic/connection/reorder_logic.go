// Code scaffolded by scorix. Safe to edit.

package connection

import (
	"context"

	"github.com/tradalab/rdms/internal/svc"
	"github.com/tradalab/rdms/internal/types"
)

type ReorderLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewReorderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ReorderLogic {
	return &ReorderLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ReorderLogic) Reorder(params *types.ConnectionReorderReq) (*types.Empty, error) {
	if params.GroupId != "" {
		if _, err := l.svcCtx.GroupModel.FindOne(l.ctx, params.GroupId); err != nil {
			return nil, err
		}
	}
	moved, err := l.svcCtx.ConnectionModel.FindMany(l.ctx, params.Ids)
	if err != nil {
		return nil, err
	}
	if err := l.svcCtx.ConnectionModel.Reorder(l.ctx, params.GroupId, params.Ids); err != nil {
		return nil, err
	}
	for _, c := range moved {
		if err := l.svcCtx.PlaceConnection(l.ctx, c.ID, c.GroupID, params.GroupId); err != nil {
			return nil, err
		}
	}
	return new(types.Empty), nil
}
