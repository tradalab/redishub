// Code scaffolded by scorix. Safe to edit.

package access

import (
	"context"

	"github.com/tradalab/rdms/internal/svc"
	"github.com/tradalab/rdms/internal/types"
)

type PeopleLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPeopleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PeopleLogic {
	return &PeopleLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}
func (l *PeopleLogic) People(params *types.AccessPeopleReq) (*types.AccessPeopleRes, error) {
	if _, err := svc.AdminOnResource(l.ctx, params.ResourceType, params.ResourceId); err != nil {
		return nil, err
	}
	return l.svcCtx.People(l.ctx, params.Query, int(params.Limit))
}
