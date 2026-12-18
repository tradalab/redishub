package handler_test

import (
	"context"
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/tradalab/scorix/app"
	"github.com/tradalab/scorix/authz"
	"github.com/tradalab/scorix/fault"

	"github.com/tradalab/rdms/internal/handler"
	"github.com/tradalab/rdms/internal/svc"
	"github.com/tradalab/rdms/internal/types"
)

func TestOnAnUnprotectedConnectionAWriterRunsScriptsButNoOtherDangerousCommand(t *testing.T) {
	d := deploy(t, true)
	admin := d.adminSession()
	admin.ok("connection:upsert", d.connection("c1", ""))
	d.holds("wes", "write", connectionNamed("c1"))
	wes := d.as("wes")
	wes.ok("client:connect", connectTo("c1"))

	for _, script := range []string{`EVAL "return redis.call('SET','k','v')" 0`, "EVALSHA abc 0", "SCRIPT LOAD x", "FCALL f 0", "FUNCTION LOAD x"} {
		wes.ok("console:exec", types.ConsoleInputEvent{ConnectionId: "c1", Command: script})
	}
	if !d.redis.Exists("k") {
		t.Fatal("the writer's script did not run")
	}
	for _, cmd := range []string{"FLUSHALL", "FLUSHDB", "CONFIG GET maxmemory", "FUNCTION FLUSH", "SCRIPT FLUSH"} {
		r := wes.refused("console:exec", types.ConsoleInputEvent{ConnectionId: "c1", Command: cmd}, fault.CodeDenied)
		if r.detail["permission"] != svc.PermissionAdmin {
			t.Errorf("%s refusal names %v, want %s", cmd, r.detail["permission"], svc.PermissionAdmin)
		}
	}
	d.holds("ana", "read", connectionNamed("c1"))
	ana := d.as("ana")
	ana.ok("client:connect", connectTo("c1"))
	ana.refused("client:get-slow-query", types.ClientGetSlowQueryReq{ConnectionId: "c1"}, fault.CodeDenied)
	for _, script := range []string{"EVAL \"return 1\" 0", "EVAL_RO \"return 1\" 0", "EVALSHA_RO abc 0", "FCALL_RO f 0"} {
		ana.refused("console:exec", types.ConsoleInputEvent{ConnectionId: "c1", Command: script}, fault.CodeDenied)
	}
}

func TestTheStepUpAppliesOnlyWhileAConnectionIsProtected(t *testing.T) {
	d := deploy(t, true)
	admin := d.adminSession()
	admin.ok("connection:upsert", d.connection("c1", ""))
	d.holds("ada", svc.RoleOwner, connectionNamed("c1"))
	ada := d.as("ada")
	ada.ok("client:connect", connectTo("c1"))

	ada.ok("console:exec", types.ConsoleInputEvent{ConnectionId: "c1", Command: "SET k v"})
	ada.ok("console:exec", types.ConsoleInputEvent{ConnectionId: "c1", Command: "FLUSHDB"})
	if d.redis.Exists("k") {
		t.Fatal("the owner's FLUSHDB on an unprotected connection did not run")
	}
	ada.ok("console:exec", types.ConsoleInputEvent{ConnectionId: "c1", Command: "SET k v"})
	ada.ok("client:keys-delete-by-prefix", types.ClientKeysDeleteByPrefixReq{ConnectionId: "c1", Prefix: "k"})

	ada.ok("connection:upsert", d.protectedConnection("c1", ""))
	var listed types.ConnectionListRes
	_ = json.Unmarshal(ada.ok("connection:list", types.Empty{})[0], &listed)
	if len(listed.Items) != 1 || !listed.Items[0].Protected {
		t.Fatalf("the list does not show c1 protected: %+v", listed.Items)
	}
	ada.ok("console:exec", types.ConsoleInputEvent{ConnectionId: "c1", Command: "SET k v"})
	for _, r := range []reply{
		ada.refused("console:exec", types.ConsoleInputEvent{ConnectionId: "c1", Command: "FLUSHDB"}, fault.CodeStepUp),
		ada.refused("console:exec", types.ConsoleInputEvent{ConnectionId: "c1", Command: "EVAL \"return 1\" 0"}, fault.CodeStepUp),
		ada.refused("client:keys-delete-by-prefix", types.ClientKeysDeleteByPrefixReq{ConnectionId: "c1", Prefix: "k"}, fault.CodeStepUp),
	} {
		if r.detail["protected"] != true {
			t.Errorf("a step-up the protected flag asked for does not say so: %v", r.detail)
		}
	}
	if !d.redis.Exists("k") {
		t.Fatal("a stale sign-in deleted keys on a protected connection")
	}
	ada.refused("connection:upsert", d.connection("c1", ""), fault.CodeStepUp)
	_ = json.Unmarshal(ada.ok("connection:list", types.Empty{})[0], &listed)
	if !listed.Items[0].Protected {
		t.Fatal("a stale sign-in switched the protection off")
	}
}

func TestAConsoleTransactionRunsOnlyInsideASessionAndStillChecksEachCommand(t *testing.T) {
	d := deploy(t, true)
	admin := d.adminSession()
	admin.ok("connection:upsert", d.connection("c1", ""))
	d.holds("wes", "write", connectionNamed("c1"))
	d.holds("ana", "read", connectionNamed("c1"))
	wes, ana := d.as("wes"), d.as("ana")
	wes.ok("client:connect", connectTo("c1"))
	ana.ok("client:connect", connectTo("c1"))

	r := wes.refused("console:exec", types.ConsoleInputEvent{ConnectionId: "c1", Command: "MULTI"}, fault.CodeInvalid)
	if r.detail["command"] != "MULTI" {
		t.Fatalf("the refusal without a session names %v", r.detail)
	}
	for _, cmd := range []string{"WATCH k", "MULTI", "SET k v", "EXEC"} {
		wes.ok("console:exec", types.ConsoleInputEvent{ConnectionId: "c1", Command: cmd, Session: "tab1"})
	}
	if !d.redis.Exists("k") {
		t.Fatal("the transaction did not write k")
	}

	ana.ok("console:exec", types.ConsoleInputEvent{ConnectionId: "c1", Command: "MULTI", Session: "tab2"})
	ana.refused("console:exec", types.ConsoleInputEvent{ConnectionId: "c1", Command: "DEL k", Session: "tab2"}, fault.CodeDenied)
	ana.ok("console:exec", types.ConsoleInputEvent{ConnectionId: "c1", Command: "DISCARD", Session: "tab2"})
	for _, cmd := range []string{"SUBSCRIBE ch", "MONITOR", "AUTH x", "CLIENT REPLY OFF"} {
		wes.refused("console:exec", types.ConsoleInputEvent{ConnectionId: "c1", Command: cmd, Session: "tab1"}, fault.CodeInvalid)
	}
	if !d.redis.Exists("k") {
		t.Fatal("a reader deleted k inside a transaction")
	}
}

func TestAdminGrantsOnConnectionsAndGroupsBecomeOwnerAndKeepTheirExpiry(t *testing.T) {
	t.Run("memory", func(t *testing.T) { adminGrantsBecomeOwner(t, deploy(t, true), false) })
	t.Run("sqlite", func(t *testing.T) { adminGrantsBecomeOwner(t, deployKeepingUsers(t), true) })
}

func adminGrantsBecomeOwner(t *testing.T, d *deployment, passwords bool) {
	admin := d.adminSession()
	g := d.group(admin, "prod")
	admin.ok("connection:upsert", d.protectedConnection("c1", ""))
	admin.ok("connection:upsert", d.protectedConnection("c2", g))
	adaID, ada := "ada", (*session)(nil)
	if passwords {
		adaID, ada = d.signsInWithAPassword("ada")
	} else {
		ada = d.as("ada")
	}
	ctx := context.Background()
	until := time.Now().Add(24 * time.Hour).Truncate(time.Second)
	old := []authz.Tuple{
		{Subject: authz.Entity{Type: "user", ID: adaID}, Relation: svc.RoleSuperuser, Resource: connectionNamed("c1"), Expires: until},
		{Subject: authz.Entity{Type: "team", ID: "ops"}, Relation: svc.RoleSuperuser, Resource: groupNamed(g)},
		{Subject: authz.Entity{Type: "user", ID: "dan"}, Relation: svc.RoleSuperuser, Resource: connectionNamed("*")},
	}
	for _, tu := range old {
		if err := d.engine.Grant(ctx, tu); err != nil {
			t.Fatal(err)
		}
	}

	moved, err := d.sc.MigrateOwnerGrants(ctx)
	if err != nil || moved != len(old) {
		t.Fatalf("moved %d grants (%v), want %d", moved, err, len(old))
	}
	for _, tu := range old {
		got, _, err := d.engine.Tuples(ctx, authz.TupleQuery{Subject: tu.Subject, Resource: tu.Resource})
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 1 || got[0].Relation != svc.RoleOwner || !got[0].Expires.Equal(tu.Expires) {
			t.Errorf("%s:%s on %s:%s now holds %+v, want only owner expiring %v", tu.Subject.Type, tu.Subject.ID, tu.Resource.Type, tu.Resource.ID, got, tu.Expires)
		}
	}
	admin.ok("connection:upsert", d.protectedConnection("c3", ""))
	if again, err := d.sc.MigrateOwnerGrants(ctx); err != nil || again != 0 {
		t.Fatalf("a second run moved %d grants (%v), want none", again, err)
	}

	ada.ok("client:connect", connectTo("c1"))
	ada.ok("console:exec", types.ConsoleInputEvent{ConnectionId: "c1", Command: "CONFIG GET maxmemory"})
}

func TestMovingOwnerGrantsOnAFreshInstallChangesNothing(t *testing.T) {
	d := deploy(t, true)
	d.adminSession()
	moved, err := d.sc.MigrateOwnerGrants(context.Background())
	if err != nil || moved != 0 {
		t.Fatalf("a fresh install moved %d grants (%v), want none", moved, err)
	}
}

func TestOperatorAndAuditorDoAdminWorkWithoutConnectionWritesOrGrants(t *testing.T) {
	roles := map[string][]string{}
	for _, r := range handler.Roles {
		roles[r.Name] = r.Permissions
	}
	for _, p := range append(app.OperatorRole().Permissions, svc.PermissionRead) {
		if !slices.Contains(roles["operator"], p) {
			t.Errorf("operator lacks %s, which scorix's operator or read holds", p)
		}
	}
	for _, p := range []string{svc.PermissionRead, app.PermAuditRead, app.PermDirectoryRead} {
		if !slices.Contains(roles["auditor"], p) {
			t.Errorf("auditor lacks %s", p)
		}
	}
	for _, name := range []string{"operator", "auditor", svc.RoleOwner} {
		for _, p := range []string{svc.PermissionWrite, app.PermRolesGrant} {
			if name == svc.RoleOwner && p == svc.PermissionWrite {
				continue
			}
			if slices.Contains(roles[name], p) {
				t.Errorf("%s holds %s", name, p)
			}
		}
	}
	if slices.Contains(roles["auditor"], app.PermUsersManage) {
		t.Error("auditor manages users")
	}
	if handler.Superuser == svc.RoleOwner || handler.Superuser == "operator" || handler.Superuser == "auditor" {
		t.Fatalf("superuser is %s", handler.Superuser)
	}
}

func TestAConsoleWhoseSessionEndedIsToldOnceWhichDatabaseItIsBackOn(t *testing.T) {
	d := deploy(t, true)
	admin := d.adminSession()
	admin.ok("connection:upsert", d.connection("c1", ""))
	d.holds("wes", "write", connectionNamed("c1"))
	wes := d.as("wes")
	wes.ok("client:connect", connectTo("c1"))
	run := func(cmd string) types.ConsoleOutputEvent {
		t.Helper()
		frames := wes.ok("console:exec", types.ConsoleInputEvent{ConnectionId: "c1", Command: cmd, Session: "tab1"})
		var out types.ConsoleOutputEvent
		if len(frames) != 1 || json.Unmarshal(frames[0], &out) != nil {
			t.Fatalf("%s: frames %s", cmd, frames)
		}
		return out
	}
	if out := run("SELECT 3"); out.SessionEnded {
		t.Fatalf("a fresh session reads as ended: %+v", out)
	}
	d.sc.RedisManager.CloseConsoles("c1", "")
	if out := run("GET k"); !out.SessionEnded || out.DatabaseIndex != 0 {
		t.Fatalf("after the session ended: %+v, want session_ended on database 0", out)
	}
	if out := run("GET k"); out.SessionEnded {
		t.Fatalf("the end of the session was reported twice: %+v", out)
	}
}
