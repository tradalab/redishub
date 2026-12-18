package preset

import (
	"context"
	"database/sql"
	"errors"

	"github.com/tradalab/scorix/fault"

	"github.com/tradalab/rdms/internal/model"
	"github.com/tradalab/rdms/internal/svc"
)

func findPresetOf(ctx context.Context, sc *svc.ServiceContext, id string) (*model.SearchPreset, error) {
	p, err := sc.SearchPresetModel.FindOne(ctx, id)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && p.UserID != "" && p.UserID != svc.CallerKey(ctx)) {
		return nil, fault.Errorf(fault.CodeNotFound, "no search preset %s", id)
	}
	return p, err
}

func mayChange(ctx context.Context, sc *svc.ServiceContext, shared bool) error {
	if shared {
		return svc.HoldsEverywhere(ctx, svc.PermissionWrite)
	}
	return sc.ReadsAnyConnection(ctx)
}
