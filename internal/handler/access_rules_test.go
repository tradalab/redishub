package handler_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/tradalab/scorix/fault"
	"github.com/tradalab/scorix/kernel"

	"github.com/tradalab/rdms/internal/svc"
	"github.com/tradalab/rdms/internal/types"
)

func TestASavedPasswordNeverComesBackToTheShell(t *testing.T) {
	d := deploy(t, true)
	admin := d.adminSession()
	c := d.connection("c1", "")
	c.Password, c.SentinelPassword = "hunter2-redis", "hunter2-sentinel"
	admin.ok("connection:upsert", c)
	admin.ok("ssh:upsert", types.SshReq{Id: "s1", Host: "bastion", Port: 22, Username: "ops", Kind: "privatekey", PrivateKey: "-----PRIVATE KEY-----", Passphrase: "hunter2-pass"})
	admin.ok("proxy:upsert", types.ProxyReq{Id: "p1", Protocol: "socks5", Host: "proxy", Port: 1080, Password: "hunter2-proxy"})
	admin.ok("tls:upsert", types.TlsReq{Id: "t1", Name: "tls", Key: "-----TLS KEY-----"})

	for _, list := range []struct {
		name  string
		flags []string
	}{
		{"connection:list", []string{`"passwordSet":true`, `"sentinel_passwordSet":true`}},
		{"ssh:list", []string{`"private_keySet":true`, `"passphraseSet":true`}},
		{"proxy:list", []string{`"passwordSet":true`}},
		{"tls:list", []string{`"keySet":true`}},
	} {
		raw := string(admin.ok(list.name, types.Empty{})[0])
		if strings.Contains(raw, "hunter2") || strings.Contains(raw, "KEY-----") {
			t.Fatalf("%s sent a secret back: %s", list.name, raw)
		}
		for _, flag := range list.flags {
			if !strings.Contains(raw, flag) {
				t.Fatalf("%s lacks %s: %s", list.name, flag, raw)
			}
		}
	}
}

func TestSavingWithoutRetypingThePasswordKeepsIt(t *testing.T) {
	d := deploy(t, true)
	d.redis.RequireAuth("hunter2")
	admin := d.adminSession()
	c := d.connection("c1", "")
	c.Password = "hunter2"
	admin.ok("connection:upsert", c)

	c.Password, c.Name = "", "renamed"
	admin.ok("connection:upsert", c)
	admin.ok("ssh:upsert", types.SshReq{Id: "s1", Host: "bastion", Port: 22, Kind: "password", Password: "ssh-secret"})
	admin.ok("ssh:upsert", types.SshReq{Id: "s1", Host: "bastion", Port: 22, Kind: "password"})

	stored, err := d.sc.ConnectionModel.FindOne(context.Background(), "c1")
	if err != nil {
		t.Fatal(err)
	}
	if stored.Password != "hunter2" || stored.Name != "renamed" {
		t.Fatalf("stored %q / %q, want the kept password and the new name", stored.Password, stored.Name)
	}
	s, err := d.sc.SshModel.FindOne(context.Background(), "s1")
	if err != nil || s.Password != "ssh-secret" {
		t.Fatalf("ssh password %q, %v", s.Password, err)
	}
	admin.ok("client:connect", connectTo("c1"))
}

func TestABrowserCallerNamedLikeTheMachineUserPassesNoRoleCheck(t *testing.T) {
	d := deploy(t, false)
	me := d.as("")
	me.refused("connection:upsert", d.connection("c1", ""), fault.CodeDenied)
	if _, err := d.sc.ConnectionModel.FindOne(context.Background(), "c1"); err == nil {
		t.Fatal("a browser caller created c1 as if it sat at the machine")
	}
}

func TestAViewerOfOneConnectionCannotSeeAnother(t *testing.T) {
	d := deploy(t, true)
	admin := d.adminSession()
	admin.ok("connection:upsert", d.connection("c1", ""))
	admin.ok("connection:upsert", d.connection("c2", ""))
	d.holds("ana", "read", connectionNamed("c1"))
	ana := d.as("ana")

	if got := listedIDs(t, ana.ok("connection:list", types.Empty{})); !slices.Equal(got, []string{"c1"}) {
		t.Fatalf("ana lists %v, want only c1", got)
	}
	ana.ok("client:connect", connectTo("c1"))
	ana.refused("client:connect", connectTo("c2"), fault.CodeDenied)
	ana.refused("client:load-all-keys", types.ClientLoadAllKeysReq{ConnectionId: "c2"}, fault.CodeDenied)

	admin.ok("client:connect", connectTo("c2"))
	var states types.ClientStatesRes
	_ = json.Unmarshal(ana.ok("client:states", types.Empty{})[0], &states)
	for _, s := range states.Items {
		if s.ConnectionId != "c1" {
			t.Fatalf("ana sees the state of %s", s.ConnectionId)
		}
	}
}

func TestAGroupGrantCoversItsConnections(t *testing.T) {
	d := deploy(t, true)
	admin := d.adminSession()
	g := d.group(admin, "prod")
	admin.ok("connection:upsert", d.connection("c1", g))
	admin.ok("connection:upsert", d.connection("c2", g))
	admin.ok("connection:upsert", d.connection("c3", ""))
	d.holds("bob", "read", groupNamed(g))
	bob := d.as("bob")

	if got := listedIDs(t, bob.ok("connection:list", types.Empty{})); !slices.Equal(got, []string{"c1", "c2"}) {
		t.Fatalf("bob lists %v, want c1 and c2", got)
	}
	bob.ok("client:connect", connectTo("c2"))
	bob.refused("client:connect", connectTo("c3"), fault.CodeDenied)
	var groups types.GroupListRes
	_ = json.Unmarshal(bob.ok("group:list", types.Empty{})[0], &groups)
	if len(groups.Items) != 1 || groups.Items[0].Id != g {
		t.Fatalf("bob sees groups %+v", groups.Items)
	}

	admin.ok("connection:upsert", d.connection("c2", ""))
	if got := listedIDs(t, bob.ok("connection:list", types.Empty{})); !slices.Equal(got, []string{"c1"}) {
		t.Fatalf("after c2 left the group bob lists %v", got)
	}
	admin.ok("group:delete", types.IdReq{Id: g})
	if got := listedIDs(t, bob.ok("connection:list", types.Empty{})); len(got) != 0 {
		t.Fatalf("after the group went away bob lists %v", got)
	}
}

func TestAReadOnlyUserCannotWrite(t *testing.T) {
	d := deploy(t, true)
	admin := d.adminSession()
	admin.ok("connection:upsert", d.connection("c1", ""))
	d.holds("ana", "read", connectionNamed("c1"))
	ana := d.as("ana")

	ana.ok("client:connect", connectTo("c1"))
	ana.ok("client:load-all-keys", types.ClientLoadAllKeysReq{ConnectionId: "c1", Count: 10})
	ana.refused("client:key-create", types.ClientKeyCreateReq{ConnectionId: "c1", Key: "k", Kind: "string", ValueString: "v"}, fault.CodeDenied)
	ana.refused("client:key-delete", types.ClientKeyDeleteReq{ConnectionId: "c1", Key: "k"}, fault.CodeDenied)
	ana.refused("console:exec", types.ConsoleInputEvent{ConnectionId: "c1", Command: "SET k v"}, fault.CodeDenied)
	ana.refused("connection:upsert", d.connection("c9", ""), fault.CodeDenied)
	if d.redis.Exists("k") {
		t.Fatal("a reader wrote a key")
	}
}

func TestDangerousCommandsNeedAdminOnAProtectedConnection(t *testing.T) {
	d := deploy(t, true)
	admin := d.adminSession()
	admin.ok("connection:upsert", d.protectedConnection("c1", ""))
	admin.ok("connection:upsert", d.connection("c2", ""))
	d.holds("wes", "write", connectionNamed("c1"))
	d.holds("wes", svc.RoleOwner, connectionNamed("c2"))
	wes := d.as("wes")
	wes.ok("client:connect", connectTo("c1"))
	wes.ok("client:connect", connectTo("c2"))

	wes.ok("console:exec", types.ConsoleInputEvent{ConnectionId: "c1", Command: "SET k v"})
	r := wes.refused("console:exec", types.ConsoleInputEvent{ConnectionId: "c1", Command: "FLUSHALL"}, fault.CodeDenied)
	if r.detail["permission"] != "connection.admin" || r.detail["command"] != "FLUSHALL" {
		t.Fatalf("the refusal does not name the permission and the command: %v", r.detail)
	}
	wes.refused("console:exec", types.ConsoleInputEvent{ConnectionId: "c1", Command: "CONFIG GET maxmemory"}, fault.CodeDenied)
	for _, script := range []string{`EVAL "return redis.call('FLUSHALL')" 0`, "EVALSHA abc 0", "FCALL f 0", "FUNCTION FLUSH"} {
		wes.refused("console:exec", types.ConsoleInputEvent{ConnectionId: "c1", Command: script}, fault.CodeDenied)
	}
	if r := wes.call("client:keys-delete-by-prefix", types.ClientKeysDeleteByPrefixReq{ConnectionId: "c1", Prefix: "k"}); r.code == "" {
		t.Fatal("a writer ran a mass delete")
	}
	wes.ok("console:exec", types.ConsoleInputEvent{ConnectionId: "c2", Command: "CONFIG GET maxmemory"})
	if !d.redis.Exists("k") {
		t.Fatal("a writer flushed the database")
	}
}

func TestFlushingAndMassDeleteNeedARecentSignInOnAProtectedConnection(t *testing.T) {
	d := deploy(t, true)
	admin := d.adminSession()
	admin.ok("connection:upsert", d.protectedConnection("c1", ""))
	admin.ok("client:connect", connectTo("c1"))
	admin.ok("console:exec", types.ConsoleInputEvent{ConnectionId: "c1", Command: "SET k v"})

	for _, cmd := range []string{"FLUSHDB", "FLUSHALL", "CONFIG SET maxmemory 1mb"} {
		r := admin.refused("console:exec", types.ConsoleInputEvent{ConnectionId: "c1", Command: cmd}, fault.CodeStepUp)
		if r.detail["max_age"] != float64(svc.StepUpWindow/time.Second) {
			t.Fatalf("%s step-up detail %v does not ask for a sign-in within the window", cmd, r.detail)
		}
	}
	r := admin.refused("client:keys-delete-by-prefix", types.ClientKeysDeleteByPrefixReq{ConnectionId: "c1", Prefix: "k"}, fault.CodeStepUp)
	if r.detail["max_age"] != float64(svc.StepUpWindow/time.Second) {
		t.Fatalf("mass delete step-up detail %v does not ask for a sign-in within the window", r.detail)
	}
	admin.ok("console:exec", types.ConsoleInputEvent{ConnectionId: "c1", Command: "KEYS *"})
	if !d.redis.Exists("k") {
		t.Fatal("a stale sign-in flushed the database")
	}
}

func TestAScriptThatFlushesNeedsTheSameRecentSignInAsFlushallOnAProtectedConnection(t *testing.T) {
	d := deploy(t, true)
	admin := d.adminSession()
	admin.ok("connection:upsert", d.protectedConnection("c1", ""))
	admin.ok("client:connect", connectTo("c1"))
	admin.ok("console:exec", types.ConsoleInputEvent{ConnectionId: "c1", Command: "SET k v"})

	r := admin.refused("console:exec", types.ConsoleInputEvent{ConnectionId: "c1", Command: `EVAL "return redis.call('FLUSHALL')" 0`}, fault.CodeStepUp)
	if r.detail["max_age"] != float64(svc.StepUpWindow/time.Second) {
		t.Fatalf("EVAL step-up detail %v does not ask for a sign-in within the window", r.detail)
	}
	if !d.redis.Exists("k") {
		t.Fatal("a script run on a stale sign-in flushed the database")
	}
}

func TestStepUpAcceptsOnlyASignInFromTheLastFiveMinutes(t *testing.T) {
	ana := kernel.WithPrincipal(context.Background(), kernel.Principal{Kind: kernel.User, ID: "ana"})
	fresh := kernel.WithAuthInfo(ana, kernel.AuthInfo{AuthTime: time.Now().Add(-time.Minute)})
	stale := kernel.WithAuthInfo(ana, kernel.AuthInfo{AuthTime: time.Now().Add(-svc.StepUpWindow - time.Minute)})
	if err := kernel.RequireRecentSignIn(fresh, svc.StepUpWindow); err != nil {
		t.Fatalf("a sign-in a minute ago: %v", err)
	}
	if err := kernel.RequireRecentSignIn(stale, svc.StepUpWindow); fault.CodeOf(err) != fault.CodeStepUp {
		t.Fatalf("a sign-in six minutes ago: %v", err)
	}
}

func TestStateChangesReachOnlyThoseWhoMayReadTheConnection(t *testing.T) {
	d := deploy(t, true)
	admin := d.adminSession()
	admin.ok("connection:upsert", d.connection("c1", ""))
	admin.ok("connection:upsert", d.connection("c2", ""))
	d.holds("ana", "read", connectionNamed("c1"))
	ana := d.as("ana")
	ana.ok("client:states", types.Empty{})

	admin.ok("client:connect", connectTo("c2"))
	admin.ok("client:connect", connectTo("c1"))
	for _, ev := range ana.statesUntil("c1") {
		if ev.ConnectionId != "c1" {
			t.Fatalf("ana received the state of %s", ev.ConnectionId)
		}
	}
}

func TestAWriterOfOneConnectionImportsIntoItAndNoOther(t *testing.T) {
	d := deploy(t, true)
	admin := d.adminSession()
	admin.ok("connection:upsert", d.connection("c1", ""))
	admin.ok("connection:upsert", d.connection("c2", ""))
	d.holds("wes", "write", connectionNamed("c1"))
	d.holds("wes", "read", connectionNamed("c2"))
	wes := d.as("wes")
	wes.ok("client:connect", connectTo("c1"))
	wes.ok("client:connect", connectTo("c2"))

	file := base64.StdEncoding.EncodeToString([]byte("{\"format\":\"redishub-keys\",\"version\":1}\n{\"key\":\"imported\",\"type\":\"string\",\"ttl\":-1,\"value\":\"v\"}\n"))
	wes.refused("transfer:upload", types.TransferUploadReq{ConnectionId: "c2", Data: file}, fault.CodeDenied)
	var up types.TransferUploadRes
	_ = json.Unmarshal(wes.ok("transfer:upload", types.TransferUploadReq{ConnectionId: "c1", Data: file})[0], &up)
	var inspected types.TransferInspectRes
	_ = json.Unmarshal(wes.ok("transfer:inspect", types.TransferInspectReq{ConnectionId: "c1", Upload: up.Upload})[0], &inspected)
	wes.ok("transfer:import", types.TransferImportReq{ConnectionId: "c1", Token: inspected.Token})
	if !d.redis.Exists("imported") {
		t.Fatal("the writer's import wrote nothing")
	}
}

func TestOnlyAConnectionAdminCanLiftReadOnly(t *testing.T) {
	d := deploy(t, true)
	admin := d.adminSession()
	admin.ok("connection:upsert", d.connection("c1", ""))
	d.holds("wes", "write", connectionNamed("c1"))
	d.holds("ada", svc.RoleOwner, connectionNamed("c1"))
	wes, ada := d.as("wes"), d.as("ada")

	for _, ro := range []bool{true, false} {
		wes.refused("client:set-read-only", types.ClientSetReadOnlyReq{ConnectionId: "c1", ReadOnly: ro}, fault.CodeDenied)
		ada.ok("client:set-read-only", types.ClientSetReadOnlyReq{ConnectionId: "c1", ReadOnly: ro})
	}
}

func TestAReaderCannotChangeSharedPresets(t *testing.T) {
	d := deploy(t, true)
	d.holds("rea", "read", everywhere())
	d.holds("wes", "write", everywhere())
	rea, wes := d.as("rea"), d.as("wes")
	preset := types.SearchPresetUpsertReq{Name: "sessions", Filters: []types.KeyFilter{{Pattern: "session:*"}}, Shared: true}

	rea.refused("preset:upsert", preset, fault.CodeDenied)
	var saved types.UpsertRes
	_ = json.Unmarshal(wes.ok("preset:upsert", preset)[0], &saved)
	rea.ok("preset:list", types.Empty{})
	rea.refused("preset:delete", types.IdReq(saved), fault.CodeDenied)
	wes.ok("preset:delete", types.IdReq(saved))
}

func TestAReaderDisconnectingLeavesOthersConnected(t *testing.T) {
	d := deploy(t, true)
	admin := d.adminSession()
	admin.ok("connection:upsert", d.connection("c1", ""))
	d.holds("ana", "read", connectionNamed("c1"))
	d.holds("bob", "read", connectionNamed("c1"))
	ana, bob := d.as("ana"), d.as("bob")
	general := types.ClientGeneralReq{ConnectionId: "c1"}

	ana.ok("client:connect", connectTo("c1"))
	bob.ok("client:connect", connectTo("c1"))
	ana.ok("client:disconnect", types.ClientDisconnectReq{ConnectionId: "c1"})
	bob.ok("client:general", general)

	bob.ok("client:disconnect", types.ClientDisconnectReq{ConnectionId: "c1"})
	if r := bob.call("client:general", general); r.err == "" {
		t.Fatal("the client outlived its last holder")
	}

	ana.ok("client:connect", connectTo("c1"))
	bob.ok("client:connect", connectTo("c1"))
	admin.ok("client:disconnect", types.ClientDisconnectReq{ConnectionId: "c1"})
	if r := bob.call("client:general", general); r.err == "" {
		t.Fatal("a connection admin could not close the client for everyone")
	}
}
