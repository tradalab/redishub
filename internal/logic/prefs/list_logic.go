// Code scaffolded by scorix. Safe to edit.

package prefs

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

func (l *ListLogic) List(params *types.Empty) (*types.UserSettingListRes, error) {
	rows, err := l.svcCtx.UserSettingModel.ForUser(l.ctx, svc.CallerKey(l.ctx))
	if err != nil {
		return nil, err
	}
	items := make([]types.UserSettingItem, 0, len(rows))
	for _, r := range rows {
		if _, known := svc.UserSettings[r.Name]; known {
			items = append(items, types.UserSettingItem{Name: r.Name, Value: r.Value})
		}
	}
	return &types.UserSettingListRes{Items: items}, nil
}
