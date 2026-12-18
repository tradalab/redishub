// Code scaffolded by scorix. Safe to edit.

package prefs

import (
	"context"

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

func (l *SetLogic) Set(params *types.UserSettingSetReq) (*types.Empty, error) {
	if err := svc.CheckUserSetting(params.Name, params.Value); err != nil {
		return nil, err
	}
	if err := l.svcCtx.UserSettingModel.Put(l.ctx, svc.CallerKey(l.ctx), params.Name, params.Value); err != nil {
		return nil, err
	}
	return new(types.Empty), nil
}
