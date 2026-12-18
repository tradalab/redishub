package handler_test

import (
	"context"
	"encoding/json"
	"slices"
	"testing"

	"github.com/tradalab/scorix/fault"
	"github.com/tradalab/scorix/kernel"

	"github.com/tradalab/rdms/internal/types"
)

type plannedPolicy struct {
	plan     kernel.Filter
	readable map[string]bool
}

func (p plannedPolicy) Allow(_ context.Context, who kernel.Principal, permission string) error {
	if who.ID == "root" {
		return nil
	}
	return fault.Errorf(fault.CodeDenied, "this call needs %s", permission)
}

func (p plannedPolicy) AllowOn(ctx context.Context, who kernel.Principal, permission string, r kernel.Resource) error {
	if who.ID == "root" || (permission == "connection.read" && r.Type == "connection" && p.readable[r.ID]) {
		return nil
	}
	return p.Allow(ctx, who, permission)
}

func (p plannedPolicy) PlanFor(_ context.Context, who kernel.Principal, _, _ string) (kernel.Filter, error) {
	if who.ID == "root" {
		return kernel.Filter{Kind: kernel.FilterAlways}, nil
	}
	return p.plan, nil
}

func TestAConditionalPlanStillListsConnections(t *testing.T) {
	onlyC1 := kernel.Cond{Op: kernel.CondIn, Attr: "id", Values: []any{"c1"}}
	for _, tc := range []struct {
		name string
		plan kernel.Filter
		want []string
	}{
		{"cond", kernel.Filter{Kind: kernel.FilterCond, Cond: &onlyC1}, []string{"c1"}},
		{"nested cond", kernel.Filter{Kind: kernel.FilterCond, Cond: &kernel.Cond{Op: kernel.CondAnd, Args: []kernel.Cond{onlyC1, {Op: kernel.CondNot, Args: []kernel.Cond{{Op: kernel.CondEq, Attr: "id", Value: "c2"}}}}}}, []string{"c1"}},
		{"cond on an unknown attribute", kernel.Filter{Kind: kernel.FilterCond, Cond: &kernel.Cond{Op: kernel.CondEq, Attr: "name", Value: "c1"}}, []string{}},
		{"check", kernel.Filter{Kind: kernel.FilterCheck}, []string{"c1"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := deployUnder(t, plannedPolicy{plan: tc.plan, readable: map[string]bool{"c1": true}})
			root := d.as("root")
			root.ok("connection:upsert", d.connection("c1", ""))
			root.ok("connection:upsert", d.connection("c2", ""))
			ana := d.as("ana")

			if got := listedIDs(t, ana.ok("connection:list", types.Empty{})); !slices.Equal(got, tc.want) {
				t.Fatalf("ana lists %v, want %v", got, tc.want)
			}
		})
	}
}

func TestGroupsStayVisibleThroughTheGateWhenTheEngineCannotPlan(t *testing.T) {
	d := deployUnder(t, plannedPolicy{plan: kernel.Filter{Kind: kernel.FilterCheck}, readable: map[string]bool{"c1": true}})
	root := d.as("root")
	seen := d.group(root, "seen")
	hidden := d.group(root, "hidden")
	root.ok("connection:upsert", d.connection("c1", seen))
	root.ok("connection:upsert", d.connection("c2", hidden))

	var groups types.GroupListRes
	if err := json.Unmarshal(d.as("ana").ok("group:list", types.Empty{})[0], &groups); err != nil {
		t.Fatal(err)
	}
	if len(groups.Items) != 1 || groups.Items[0].Id != seen {
		t.Fatalf("ana sees groups %+v, want only %s", groups.Items, seen)
	}
}
