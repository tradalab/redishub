package svc

import (
	"context"
	"errors"
	"sync/atomic"

	"github.com/tradalab/scorix/auth"
	"github.com/tradalab/scorix/auth/identity"
	"github.com/tradalab/scorix/kernel"
)

func (s *ServiceContext) directory() auth.Directory {
	if s.Directory == nil {
		return nil
	}
	return s.Directory()
}

type IdentityEvents struct {
	sc atomic.Pointer[ServiceContext]
}

func (h *IdentityEvents) Attach(sc *ServiceContext) { h.sc.Store(sc) }

const ForgetSink = "redishub-forget"

func (h *IdentityEvents) Hooks() *identity.Hooks {
	return &identity.Hooks{Durable: map[string]func(context.Context, identity.Event) error{ForgetSink: h.forget}}
}

func (h *IdentityEvents) forget(ctx context.Context, e identity.Event) error {
	if e.Type != identity.EventUserDeleted || e.User == "" {
		return nil
	}
	sc := h.sc.Load()
	if sc == nil {
		return errors.New("redishub has not started yet, so the deleted user's data waits for a retry")
	}
	return sc.ForgetUser(ctx, e.User)
}

func (s *ServiceContext) ForgetUser(ctx context.Context, userID string) error {
	var errs []error
	for _, kind := range []kernel.Kind{kernel.User, kernel.Service} {
		key := string(kind) + ":" + userID
		if s.UserConnectionModel != nil {
			errs = append(errs, s.UserConnectionModel.DeleteUser(ctx, key))
		}
		if s.UserSettingModel != nil {
			errs = append(errs, s.UserSettingModel.DeleteUser(ctx, key))
		}
		if s.SearchPresetModel != nil {
			errs = append(errs, s.SearchPresetModel.DeleteUser(ctx, key))
		}
		if s.ConnectionCredentialModel != nil {
			errs = append(errs, s.ConnectionCredentialModel.DeleteUser(ctx, key))
		}
		if s.RedisManager != nil {
			s.RedisManager.RemoveOwner(key)
		}
	}
	return errors.Join(errs...)
}
