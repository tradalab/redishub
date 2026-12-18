package handler_test

import (
	"slices"
	"testing"

	"github.com/tradalab/rdms/internal/handler"
)

func TestEveryRoleReadsSharedSettingsAndOnlyAdminWritesThem(t *testing.T) {
	for _, r := range handler.Roles {
		if !slices.Contains(r.Permissions, "scorix.store.read") {
			t.Errorf("role %s cannot read shared settings", r.Name)
		}
		if writes := slices.Contains(r.Permissions, "scorix.store.write"); writes != (r.Name == handler.Superuser) {
			t.Errorf("role %s writes shared settings = %v, want only %s", r.Name, writes, handler.Superuser)
		}
	}
}
