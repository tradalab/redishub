package svc

import (
	"context"
	"log"
	"time"

	"github.com/tradalab/scorix/fault"
	"github.com/tradalab/scorix/kernel"
)

const PermissionWrite = "connection.write"

func HoldsEverywhere(ctx context.Context, permission string) error {
	return kernel.Can(ctx, permission, kernel.Resource{})
}

func HoldsOnConnection(ctx context.Context, permission, id string) error {
	return kernel.Can(ctx, permission, kernel.Resource{Type: ResourceConnection, ID: id})
}

func (s *ServiceContext) ReadsAnyConnection(ctx context.Context) error {
	f, planned := kernel.FilterFrom(ctx)
	if !planned || f.Kind == kernel.FilterAlways {
		return nil
	}
	if f.Kind != kernel.FilterNever {
		conns, err := s.ConnectionModel.FindAll(ctx)
		if err != nil {
			return err
		}
		visible := Visible(ctx)
		for _, c := range conns {
			if visible(c.ID) {
				return nil
			}
		}
	}
	return fault.Errorf(fault.CodeDenied, "this needs %s on at least one connection", PermissionRead).With("permission", PermissionRead)
}

func (s *ServiceContext) RecordOpen(ctx context.Context, connectionID string) {
	if s.UserConnectionModel == nil {
		return
	}
	if err := s.UserConnectionModel.Opened(ctx, CallerKey(ctx), connectionID, time.Now()); err != nil {
		log.Printf("remember that %s opened %s: %v", CallerKey(ctx), connectionID, err)
	}
}

var UserSettings = map[string]func(string) bool{
	"language": func(v string) bool { return len(v) <= 16 },
	"theme":    func(v string) bool { return v == "" || v == "light" || v == "dark" || v == "system" },
}

func CheckUserSetting(name, value string) error {
	valid, known := UserSettings[name]
	if !known {
		return fault.Errorf(fault.CodeInvalid, "%q is not a setting kept per user", name).With("field", "name")
	}
	if !valid(value) {
		return fault.Errorf(fault.CodeInvalid, "%q is not a value for %s", value, name).With("field", "value")
	}
	return nil
}
