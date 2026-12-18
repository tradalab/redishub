// Code scaffolded by scorix. Safe to edit.

package pin

import (
	"context"

	"github.com/tradalab/rdms/internal/svc"
	"github.com/tradalab/rdms/internal/types"
)

type ListLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListLogic {
	return &ListLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListLogic) List(params *types.Empty) (*types.UserConnectionListRes, error) {
	rows, err := l.svcCtx.UserConnectionModel.ForUser(l.ctx, svc.CallerKey(l.ctx))
	if err != nil {
		return nil, err
	}
	visible := svc.Visible(l.ctx)
	items := make([]types.UserConnectionItem, 0, len(rows))
	for _, r := range rows {
		if !visible(r.ConnectionID) {
			continue
		}
		item := types.UserConnectionItem{ConnectionId: r.ConnectionID, Pinned: r.Pinned != 0}
		if r.LastOpened.Valid {
			item.LastOpened = r.LastOpened.Time.Unix()
		}
		items = append(items, item)
	}
	return &types.UserConnectionListRes{Items: items}, nil
}
