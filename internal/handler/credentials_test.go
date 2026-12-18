package handler_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/tradalab/scorix/kernel"

	"github.com/tradalab/rdms/internal/svc"
	"github.com/tradalab/rdms/internal/types"
)

func TestPerUserCredentialsAreNeverSharedBetweenUsers(t *testing.T) {
	d := deploy(t, true)
	d.redis.RequireUserAuth("ana", "ana-secret")
	d.redis.RequireUserAuth("bob", "bob-secret")
	admin := d.adminSession()
	c := d.connection("c1", "")
	c.CredentialMode = svc.CredentialPerUser
	admin.ok("connection:upsert", c)
	d.holds("ana", "read", connectionNamed("c1"))
	d.holds("bob", "read", connectionNamed("c1"))
	ana, bob := d.as("ana"), d.as("bob")

	ana.refused("client:connect", connectTo("c1"), svc.CodeCredentialsRequired)
	ana.ok("credential:save", types.CredentialReq{ConnectionId: "c1", Username: "ana", Password: "ana-secret"})
	ana.ok("client:connect", connectTo("c1"))

	bob.refused("client:connect", connectTo("c1"), svc.CodeCredentialsRequired)
	if raw := string(bob.ok("credential:get", types.CredentialGetReq{ConnectionId: "c1"})[0]); strings.Contains(raw, "ana") || strings.Contains(raw, "passwordSet") {
		t.Fatalf("bob reads ana's credential: %s", raw)
	}
	bob.ok("credential:save", types.CredentialReq{ConnectionId: "c1", Username: "bob", Password: "bob-secret"})
	bob.ok("client:connect", connectTo("c1"))

	raw := string(ana.ok("credential:get", types.CredentialGetReq{ConnectionId: "c1"})[0])
	if strings.Contains(raw, "ana-secret") || !strings.Contains(raw, `"passwordSet":true`) || !strings.Contains(raw, `"username":"ana"`) {
		t.Fatalf("ana's own credential reads %s", raw)
	}
	for user, want := range map[string]string{"ana": "ana", "bob": "bob"} {
		ctx := kernel.WithPrincipal(context.Background(), kernel.Principal{Kind: kernel.User, ID: user})
		cli, err := d.sc.RedisManager.Get(ctx, "c1", 0)
		if err != nil {
			t.Fatalf("%s has no client of their own: %v", user, err)
		}
		if cli.Cfg.Username != want {
			t.Fatalf("%s talks to Redis as %q", user, cli.Cfg.Username)
		}
	}

	var stored []string
	if err := d.db.Select(&stored, "SELECT password FROM connection_credential"); err != nil {
		t.Fatal(err)
	}
	if len(stored) != 2 || strings.Contains(strings.Join(stored, ","), "secret") {
		t.Fatalf("credential rows are not one sealed row per person: %v", stored)
	}

	bob.ok("credential:delete", types.CredentialGetReq{ConnectionId: "c1"})
	bob.refused("client:connect", connectTo("c1"), svc.CodeCredentialsRequired)
	ana.ok("client:general", types.ClientGeneralReq{ConnectionId: "c1"})
}

func TestAPerUserConnectionStateReachesOnlyItsOwner(t *testing.T) {
	d := deploy(t, true)
	d.redis.RequireUserAuth("ana", "ana-secret")
	admin := d.adminSession()
	c := d.connection("c1", "")
	c.CredentialMode = svc.CredentialPerUser
	admin.ok("connection:upsert", c)
	d.redis.RequireUserAuth("team", "team-secret")
	shared := d.connection("c2", "")
	shared.Username, shared.Password = "team", "team-secret"
	admin.ok("connection:upsert", shared)
	for _, user := range []string{"ana", "bob"} {
		d.holds(user, "read", connectionNamed("c1"))
		d.holds(user, "read", connectionNamed("c2"))
	}
	ana, anaTab, bob := d.as("ana"), d.as("ana"), d.as("bob")
	anaTab.ok("client:states", types.Empty{})
	bob.ok("client:states", types.Empty{})

	ana.ok("credential:save", types.CredentialReq{ConnectionId: "c1", Username: "ana", Password: "ana-secret"})
	ana.ok("client:connect", connectTo("c1"))
	if got := anaTab.statesUntil("c1"); got[len(got)-1].ConnectionId != "c1" {
		t.Fatalf("ana's other tab missed her own state: %+v", got)
	}

	admin.ok("client:connect", connectTo("c2"))
	for _, ev := range bob.statesUntil("c2") {
		if ev.ConnectionId == "c1" {
			t.Fatalf("bob received ana's state of c1: %+v", ev)
		}
	}
	owned := func(s *session) bool {
		var res types.ClientStatesRes
		_ = json.Unmarshal(s.ok("client:states", types.Empty{})[0], &res)
		for _, st := range res.Items {
			if st.ConnectionId == "c1" {
				return true
			}
		}
		return false
	}
	if !owned(ana) {
		t.Fatal("ana does not see the state of her own c1 client")
	}
	if owned(bob) {
		t.Fatal("bob reads the state of ana's c1 client")
	}
}

func TestTheConsoleAsksForCredentialsOnAPerUserConnection(t *testing.T) {
	d := deploy(t, true)
	d.redis.RequireUserAuth("ana", "ana-secret")
	admin := d.adminSession()
	c := d.connection("c1", "")
	c.CredentialMode = svc.CredentialPerUser
	admin.ok("connection:upsert", c)
	d.holds("ana", "read", connectionNamed("c1"))
	ana := d.as("ana")

	r := ana.refused("client:console-connect", connectTo("c1"), svc.CodeCredentialsRequired)
	if r.detail["connection_id"] != "c1" {
		t.Fatalf("the refusal names no connection to save credentials for: %+v", r.detail)
	}
	ana.ok("credential:save", types.CredentialReq{ConnectionId: "c1", Username: "ana", Password: "ana-secret"})
	ana.ok("client:console-connect", connectTo("c1"))
}

func TestChangingWhereOrHowAPerUserConnectionSignsInForgetsEveryonesCredentials(t *testing.T) {
	d := deploy(t, true)
	admin := d.adminSession()
	c := d.connection("c1", "")
	c.CredentialMode = svc.CredentialPerUser
	admin.ok("connection:upsert", c)
	d.holds("ana", "read", connectionNamed("c1"))
	ana := d.as("ana")
	stored := func() int {
		var n int
		if err := d.db.Get(&n, "SELECT COUNT(*) FROM connection_credential"); err != nil {
			t.Fatal(err)
		}
		return n
	}

	ana.ok("credential:save", types.CredentialReq{ConnectionId: "c1", Username: "ana", Password: "ana-secret"})
	shared := c
	shared.CredentialMode = svc.CredentialShared
	admin.ok("connection:upsert", shared)
	admin.ok("connection:upsert", c)
	if n := stored(); n != 0 {
		t.Fatalf("a round trip through shared kept %d credentials for whatever address comes next", n)
	}

	ana.ok("credential:save", types.CredentialReq{ConnectionId: "c1", Username: "ana", Password: "ana-secret"})
	moved := c
	moved.Port++
	admin.ok("connection:upsert", moved)
	if n := stored(); n != 0 {
		t.Fatalf("pointing the connection at another port kept %d credentials", n)
	}
	ana.refused("client:connect", connectTo("c1"), svc.CodeCredentialsRequired)
}
