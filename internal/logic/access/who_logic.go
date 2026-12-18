// Code scaffolded by scorix. Safe to edit.

package access

import (
	"context"

	"github.com/tradalab/rdms/internal/svc"
	"github.com/tradalab/rdms/internal/types"
)

type WhoLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewWhoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *WhoLogic {
	return &WhoLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}
func (l *WhoLogic) Who(params *types.AccessWhoReq) (*types.AccessWhoRes, error) {
	on, err := svc.AdminOnResource(l.ctx, params.ResourceType, params.ResourceId)
	if err != nil {
		return nil, err
	}
	return l.svcCtx.WhoCanAccess(l.ctx, on)
}
