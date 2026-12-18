package svc

import (
	"context"
	"fmt"
	"time"

	"github.com/tradalab/scorix/app"
	"github.com/tradalab/scorix/authz"
	"github.com/tradalab/scorix/kernel"

	"github.com/tradalab/rdms/internal/model"
)

const (
	ResourceConnection = "connection"
	ResourceGroup      = "connection_group"
	PermissionRead     = "connection.read"
	PermissionAdmin    = "connection.admin"
	StepUpWindow       = 5 * time.Minute
	RoleOwner          = "owner"
	RoleSuperuser      = "admin"
)

var AccessRoles = []string{"read", "write", RoleOwner, "auditor", "operator", RoleSuperuser}

func WithSharing(z app.Authz) app.Authz {
	z.SharePermission = PermissionAdmin
	z.ShareableRoles = []string{"read", "write"}
	return z
}

func Caller(ctx context.Context) kernel.Principal {
	if p, ok := kernel.PrincipalFrom(ctx); ok {
		return p
	}
	return app.LocalPrincipal()
}

func CallerKey(ctx context.Context) string {
	p := Caller(ctx)
	return string(p.Kind) + ":" + p.ID
}

func Visible(ctx context.Context) func(id string) bool {
	f, ok := kernel.FilterFrom(ctx)
	if !ok {
		return func(string) bool { return true }
	}
	return func(id string) bool {
		v, err := f.Match(id, nil)
		switch {
		case err != nil:
			return false
		case v == kernel.NeedsCheck:
			return kernel.Can(ctx, PermissionRead, kernel.Resource{Type: ResourceConnection, ID: id}) == nil
		}
		return v == kernel.Allowed
	}
}

func ConnectionEntity(id string) authz.Entity {
	return authz.Entity{Type: ResourceConnection, ID: id}
}

func GroupEntity(id string) authz.Entity {
	return authz.Entity{Type: ResourceGroup, ID: id}
}

func (s *ServiceContext) Hierarchy() authz.Hierarchy {
	if s.Authz == nil {
		return nil
	}
	az := s.Authz()
	if az == nil {
		return nil
	}
	return az.Hierarchy()
}

func (s *ServiceContext) GroupGrantsReachConnections() bool {
	return s.Authz == nil || s.Authz() == nil || s.Hierarchy() != nil
}

func (s *ServiceContext) PlaceConnection(ctx context.Context, id, from, to string) error {
	h := s.Hierarchy()
	if h == nil || from == to {
		return nil
	}
	if from != "" {
		if err := h.DeleteParent(ctx, ConnectionEntity(id), GroupEntity(from)); err != nil {
			return err
		}
	}
	if to != "" {
		return h.SetParent(ctx, ConnectionEntity(id), GroupEntity(to))
	}
	return nil
}

func (s *ServiceContext) RevokeGrantsOn(ctx context.Context, resource authz.Entity) error {
	if s.Authz == nil {
		return nil
	}
	az := s.Authz()
	if az == nil {
		return nil
	}
	w := az.Writer()
	if w == nil {
		return nil
	}
	var all []authz.Tuple
	page := authz.Page{Limit: 500}
	for {
		ts, next, err := w.Tuples(ctx, authz.TupleQuery{Resource: resource, Page: page})
		if err != nil {
			return err
		}
		all = append(all, ts...)
		if next == "" {
			break
		}
		page.Token = next
	}
	for _, t := range all {
		if t.Resource.Type != resource.Type || t.Resource.ID != resource.ID {
			continue
		}
		if err := w.Revoke(ctx, authz.Tuple{Subject: t.Subject, Relation: t.Relation, Resource: t.Resource}); err != nil {
			return err
		}
	}
	return nil
}

func (s *ServiceContext) MigrateOwnerGrants(ctx context.Context) (int, error) {
	if s.Authz == nil {
		return 0, nil
	}
	az := s.Authz()
	if az == nil || az.Writer() == nil {
		return 0, nil
	}
	w := az.Writer()
	moved := 0
	for _, typ := range []string{ResourceConnection, ResourceGroup} {
		var found []authz.Tuple
		page := authz.Page{Limit: 500}
		for {
			ts, next, err := w.Tuples(ctx, authz.TupleQuery{Relation: RoleSuperuser, Resource: authz.Entity{Type: typ}, Page: page})
			if err != nil {
				return moved, err
			}
			found = append(found, ts...)
			if next == "" {
				break
			}
			page.Token = next
		}
		for _, t := range found {
			if t.Relation != RoleSuperuser || t.Resource.Type != typ {
				continue
			}
			owner := authz.Tuple{Subject: t.Subject, Relation: RoleOwner, Resource: t.Resource, Expires: t.Expires}
			if err := w.Grant(ctx, owner); err != nil {
				return moved, fmt.Errorf("move the admin grant of %s:%s on %s:%s to owner: %w", t.Subject.Type, t.Subject.ID, typ, t.Resource.ID, err)
			}
			if err := w.Revoke(ctx, authz.Tuple{Subject: t.Subject, Relation: RoleSuperuser, Resource: t.Resource}); err != nil {
				return moved, err
			}
			moved++
		}
	}
	return moved, nil
}

func (s *ServiceContext) SyncResourceTree(ctx context.Context) error {
	h := s.Hierarchy()
	if h == nil {
		return nil
	}
	conns, err := s.ConnectionModel.FindAll(ctx)
	if err != nil {
		return err
	}
	for _, c := range conns {
		parents, err := h.Parents(ctx, ConnectionEntity(c.ID))
		if err != nil {
			return err
		}
		placed := false
		for _, p := range parents {
			switch {
			case p.Type != ResourceGroup:
			case p.ID == c.GroupID:
				placed = true
			default:
				if err := h.DeleteParent(ctx, ConnectionEntity(c.ID), p); err != nil {
					return err
				}
			}
		}
		if !placed && c.GroupID != "" {
			if err := h.SetParent(ctx, ConnectionEntity(c.ID), GroupEntity(c.GroupID)); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *ServiceContext) VisibleGroups(ctx context.Context) (func(id string) bool, error) {
	f, planned := kernel.FilterFrom(ctx)
	if !planned || f.Kind == kernel.FilterAlways {
		return func(string) bool { return true }, nil
	}
	conns, err := s.ConnectionModel.FindAll(ctx)
	if err != nil {
		return nil, err
	}
	shown, err := visibleAmong(ctx, f, conns)
	if err != nil {
		return nil, err
	}
	groups := map[string]bool{}
	for i, c := range conns {
		if c.GroupID != "" && shown[i] {
			groups[c.GroupID] = true
		}
	}
	return func(id string) bool { return groups[id] }, nil
}

func visibleAmong(ctx context.Context, f kernel.Filter, conns []*model.Connection) ([]bool, error) {
	p, named := kernel.PrincipalFrom(ctx)
	pol, admitted := kernel.PolicyFrom(ctx)
	batch, batches := pol.(kernel.ResourceBatchPolicy)
	if f.Kind == kernel.FilterCheck && named && admitted && batches && len(conns) > 0 {
		rs := make([]kernel.Resource, len(conns))
		for i, c := range conns {
			rs[i] = kernel.Resource{Type: ResourceConnection, ID: c.ID}
		}
		allowed, err := batch.AllowMany(ctx, p, PermissionRead, rs)
		if err != nil {
			return nil, err
		}
		if len(allowed) != len(rs) {
			return nil, fmt.Errorf("the policy answered %d of %d connections", len(allowed), len(rs))
		}
		return allowed, nil
	}
	visible := Visible(ctx)
	shown := make([]bool, len(conns))
	for i, c := range conns {
		shown[i] = visible(c.ID)
	}
	return shown, nil
}
