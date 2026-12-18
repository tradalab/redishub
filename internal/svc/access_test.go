package svc

import (
	"context"
	"testing"

	"github.com/tradalab/scorix/fault"
	"github.com/tradalab/scorix/kernel"

	"github.com/tradalab/rdms/internal/model"
)

type connectionRows struct {
	model.ConnectionModel
	rows []*model.Connection
}

func (c connectionRows) FindAll(context.Context) ([]*model.Connection, error) { return c.rows, nil }

type readsOnly map[string]bool

func (r readsOnly) Allow(context.Context, kernel.Principal, string) error {
	return fault.New(fault.CodeDenied, "no global role")
}

func (r readsOnly) AllowOn(ctx context.Context, p kernel.Principal, permission string, res kernel.Resource) error {
	if permission == PermissionRead && res.Type == ResourceConnection && r[res.ID] {
		return nil
	}
	return r.Allow(ctx, p, permission)
}

type batchReadsOnly struct{ readsOnly }

func (b batchReadsOnly) AllowMany(ctx context.Context, p kernel.Principal, permission string, rs []kernel.Resource) ([]bool, error) {
	out := make([]bool, len(rs))
	for i, res := range rs {
		out[i] = b.AllowOn(ctx, p, permission, res) == nil
	}
	return out, nil
}

func TestGroupsStayVisibleWhenTheEngineCannotPlan(t *testing.T) {
	s := &ServiceContext{ConnectionModel: connectionRows{rows: []*model.Connection{
		{ID: "c1", GroupID: "prod"},
		{ID: "c2", GroupID: "dev"},
		{ID: "c3"},
	}}}
	readable := readsOnly{"c1": true, "c3": true}
	for name, pol := range map[string]kernel.Policy{"one check each": readable, "one batch": batchReadsOnly{readable}} {
		t.Run(name, func(t *testing.T) {
			ctx := kernel.WithPrincipal(context.Background(), kernel.Principal{Kind: kernel.User, ID: "ana"})
			ctx = kernel.WithPolicy(ctx, pol)
			ctx = kernel.WithFilter(ctx, kernel.Filter{Kind: kernel.FilterCheck})
			visible, err := s.VisibleGroups(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if !visible("prod") || visible("dev") {
				t.Fatalf("prod shown %v, dev shown %v; want only prod, the group of the readable c1", visible("prod"), visible("dev"))
			}
		})
	}
}
