package svc

import (
	"context"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/tradalab/scorix/auth"
	"github.com/tradalab/scorix/auth/identity"
	"github.com/tradalab/scorix/authz"
	"github.com/tradalab/scorix/fault"
	"github.com/tradalab/scorix/kernel"

	"github.com/tradalab/rdms/internal/types"
)

const (
	ViaResource = "resource"
	ViaGroup    = "group"
	ViaEvery    = "every"
	ViaGlobal   = "global"

	whoMaxHolders   = 1000
	peopleMaxLimit  = 20
	peopleDefault   = 10
	whoAncestorHops = 4
)

var viaOrder = map[string]int{ViaResource: 0, ViaGroup: 1, ViaEvery: 2, ViaGlobal: 3}

func AdminOnResource(ctx context.Context, typ, id string) (authz.Entity, error) {
	if typ != ResourceConnection && typ != ResourceGroup {
		return authz.Entity{}, fault.Errorf(fault.CodeInvalid, "resource_type is %q; use %s or %s", typ, ResourceConnection, ResourceGroup).With("field", "resource_type")
	}
	if id == "" || id == "*" {
		return authz.Entity{}, fault.New(fault.CodeInvalid, "resource_id must name one resource").With("field", "resource_id")
	}
	if err := kernel.Can(ctx, PermissionAdmin, kernel.Resource{Type: typ, ID: id}); err != nil {
		return authz.Entity{}, err
	}
	return authz.Entity{Type: typ, ID: id}, nil
}

type namer struct {
	ctx   context.Context
	dir   auth.Directory
	users map[string]string
	teams map[string]string
}

func (n *namer) user(id string) string {
	if name, ok := n.users[id]; ok {
		return name
	}
	name := id
	if n.dir != nil {
		if u, err := n.dir.User(n.ctx, id); err == nil {
			name = userLabel(u.Login, u.Name)
		}
	}
	n.users[id] = name
	return name
}

func (n *namer) team(id string) string {
	if name, ok := n.teams[id]; ok {
		return name
	}
	name := id
	if n.dir != nil {
		if t, err := n.dir.Team(n.ctx, id); err == nil {
			name = t.Name
		}
	}
	n.teams[id] = name
	return name
}

func (n *namer) members(id string) []types.AccessMember {
	out := []types.AccessMember{}
	if n.dir == nil {
		return out
	}
	users, err := n.dir.Members(n.ctx, id)
	if err != nil {
		return out
	}
	for _, u := range users {
		name := userLabel(u.Login, u.Name)
		n.users[u.ID] = name
		out = append(out, types.AccessMember{Id: u.ID, Name: name})
	}
	return out
}

func userLabel(login, name string) string {
	if name != "" && name != login {
		return login + " (" + name + ")"
	}
	return login
}

func expiresText(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

func (s *ServiceContext) WhoCanAccess(ctx context.Context, resource authz.Entity) (*types.AccessWhoRes, error) {
	dir := s.directory()
	n := &namer{ctx: ctx, dir: dir, users: map[string]string{}, teams: map[string]string{}}
	out := &types.AccessWhoRes{Holders: []types.AccessHolder{}}

	add := func(kind, id, role, via, viaID, viaName string, expires time.Time) {
		h := types.AccessHolder{SubjectKind: kind, SubjectId: id, Role: role, Via: via, ViaId: viaID, ViaName: viaName, ExpiresAt: expiresText(expires), Members: []types.AccessMember{}}
		if kind == string(identity.SubjectTeam) {
			h.Name = n.team(id)
			h.Members = n.members(id)
		} else {
			h.Name = n.user(id)
		}
		out.Holders = append(out.Holders, h)
	}

	if err := s.grantsReaching(ctx, resource, func(t authz.Tuple, via, viaID, viaName string) {
		add(t.Subject.Type, t.Subject.ID, t.Relation, via, viaID, viaName, t.Expires)
	}); err != nil {
		return nil, err
	}
	if dir != nil {
		truncated, err := globalHolders(ctx, dir, func(r auth.Ref, role string) {
			add(string(r.Kind), r.ID, role, ViaGlobal, "", "", r.Expires)
		})
		if err != nil {
			return nil, err
		}
		out.Truncated = truncated
	}

	sort.SliceStable(out.Holders, func(i, j int) bool {
		a, b := out.Holders[i], out.Holders[j]
		if viaOrder[a.Via] != viaOrder[b.Via] {
			return viaOrder[a.Via] < viaOrder[b.Via]
		}
		return strings.ToLower(a.Name) < strings.ToLower(b.Name)
	})
	return out, nil
}

func (s *ServiceContext) grantsReaching(ctx context.Context, resource authz.Entity, emit func(t authz.Tuple, via, viaID, viaName string)) error {
	if s.Authz == nil || s.Authz() == nil || s.Authz().Writer() == nil {
		return nil
	}
	w := s.Authz().Writer()
	each := func(on authz.Entity, fn func(authz.Tuple)) error {
		page := authz.Page{Limit: 500}
		for {
			ts, next, err := w.Tuples(ctx, authz.TupleQuery{Resource: on, Page: page})
			if err != nil {
				return err
			}
			for _, t := range ts {
				if t.Resource.Type == on.Type && t.Resource.ID == on.ID {
					fn(t)
				}
			}
			if next == "" {
				return nil
			}
			page.Token = next
		}
	}
	if err := each(resource, func(t authz.Tuple) { emit(t, ViaResource, "", "") }); err != nil {
		return err
	}
	if h := s.Hierarchy(); h != nil {
		frontier := []authz.Entity{resource}
		for range whoAncestorHops {
			var next []authz.Entity
			for _, child := range frontier {
				parents, err := h.Parents(ctx, child)
				if err != nil {
					return err
				}
				for _, p := range parents {
					name := s.resourceName(ctx, p)
					if err := each(p, func(t authz.Tuple) { emit(t, ViaGroup, p.ID, name) }); err != nil {
						return err
					}
					next = append(next, p)
				}
			}
			if len(next) == 0 {
				break
			}
			frontier = next
		}
	}
	return each(authz.Entity{Type: resource.Type, ID: "*"}, func(t authz.Tuple) { emit(t, ViaEvery, "", "") })
}

func (s *ServiceContext) resourceName(ctx context.Context, e authz.Entity) string {
	switch e.Type {
	case ResourceGroup:
		if s.GroupModel != nil {
			if g, err := s.GroupModel.FindOne(ctx, e.ID); err == nil && g.Name != "" {
				return g.Name
			}
		}
	case ResourceConnection:
		if s.ConnectionModel != nil {
			if c, err := s.ConnectionModel.FindOne(ctx, e.ID); err == nil && c.Name != "" {
				return c.Name
			}
		}
	}
	return e.ID
}

func globalHolders(ctx context.Context, dir auth.Directory, emit func(auth.Ref, string)) (bool, error) {
	seen := 0
	for _, role := range AccessRoles {
		refs, err := dir.Holders(ctx, role)
		if errors.Is(err, auth.ErrNoBindings) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		for _, r := range refs {
			if seen >= whoMaxHolders {
				return true, nil
			}
			seen++
			emit(r, role)
		}
	}
	return false, nil
}

func (s *ServiceContext) People(ctx context.Context, query string, limit int) (*types.AccessPeopleRes, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, fault.New(fault.CodeInvalid, "a search needs a query").With("field", "query")
	}
	switch {
	case limit <= 0:
		limit = peopleDefault
	case limit > peopleMaxLimit:
		limit = peopleMaxLimit
	}
	dir := s.directory()
	if dir == nil {
		return nil, fault.New(fault.CodeUnavailable, "this server keeps no users; set SCORIX_WEB_LOCAL=1")
	}
	found, err := dir.Search(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	out := &types.AccessPeopleRes{People: []types.AccessPerson{}}
	for _, e := range found {
		name := e.Name
		if e.Kind == string(identity.SubjectUser) {
			name = userLabel(e.Login, e.DisplayName)
		}
		out.People = append(out.People, types.AccessPerson{Kind: e.Kind, Id: e.ID, Name: name})
	}
	sort.SliceStable(out.People, func(i, j int) bool { return strings.ToLower(out.People[i].Name) < strings.ToLower(out.People[j].Name) })
	return out, nil
}
