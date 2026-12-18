package handler_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/tradalab/scorix/authz"
	"github.com/tradalab/scorix/fault"
	"github.com/tradalab/scorix/webview"

	"github.com/tradalab/rdms/internal/handler"
	"github.com/tradalab/rdms/internal/svc"
	"github.com/tradalab/rdms/internal/types"
)

func monitoringRedis(t *testing.T, upstream string) (string, int32) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go relayOrMonitor(c, upstream)
		}
	}()
	host, port, _ := net.SplitHostPort(ln.Addr().String())
	p, _ := strconv.Atoi(port)
	return host, int32(p)
}

func relayOrMonitor(c net.Conn, upstream string) {
	defer func() { _ = c.Close() }()
	r := bufio.NewReader(c)
	buf := make([]byte, 4096)
	n, err := r.Read(buf)
	if err != nil {
		return
	}
	first := buf[:n]
	if bytes.Contains(bytes.ToUpper(first), []byte("MONITOR")) {
		if _, err := io.WriteString(c, "+OK\r\n"); err != nil {
			return
		}
		for i := 0; ; i++ {
			if _, err := io.WriteString(c, "+1789463267.681690 [0 127.0.0.1:1] \"GET\" \"k"+strconv.Itoa(i)+"\"\r\n"); err != nil {
				return
			}
			time.Sleep(20 * time.Millisecond)
		}
	}
	up, err := net.Dial("tcp", upstream)
	if err != nil {
		return
	}
	defer func() { _ = up.Close() }()
	if _, err := up.Write(first); err != nil {
		return
	}
	go func() { _, _ = io.Copy(up, r) }()
	_, _ = io.Copy(c, up)
}

func (d *deployment) monitoredConnection(id string) types.ConnectionReq {
	c := d.connection(id, "")
	c.Host, c.Port = monitoringRedis(d.t, d.redis.Addr())
	return c
}

func (s *session) startMonitor(connectionID string) string {
	s.t.Helper()
	id := s.open("monitor:start", types.MonitorReq{ConnectionId: connectionID})
	msg, more := s.frame(id)
	if !more {
		s.t.Fatalf("monitor:start ended at once: %s %s", msg.ErrorCode, msg.Error)
	}
	var f types.MonitorFrame
	_ = json.Unmarshal(msg.Data, &f)
	if f.Kind != "status" || !f.Active {
		s.t.Fatalf("the first monitor frame is %+v, want an active status", f)
	}
	return id
}

func (s *session) monitorEnd(id string) webview.Message {
	s.t.Helper()
	for {
		msg, more := s.frame(id)
		if !more {
			return msg
		}
	}
}

func (s *session) monitoring(connectionID string) bool {
	s.t.Helper()
	var res types.MonitorStatusRes
	_ = json.Unmarshal(s.ok("monitor:status", types.MonitorReq{ConnectionId: connectionID})[0], &res)
	return res.Active
}

func TestMonitorNeedsAdminOnTheConnection(t *testing.T) {
	d := deploy(t, true)
	admin := d.adminSession()
	admin.ok("connection:upsert", d.monitoredConnection("c1"))
	d.holds("wes", "write", connectionNamed("c1"))
	d.holds("ada", svc.RoleOwner, connectionNamed("c1"))
	wes, ada := d.as("wes"), d.as("ada")
	wes.ok("client:connect", connectTo("c1"))
	ada.ok("client:connect", connectTo("c1"))

	if r := wes.call("monitor:start", types.MonitorReq{ConnectionId: "c1"}); r.code != fault.CodeDenied {
		t.Fatalf("a writer started a monitor: %q %s", r.code, r.err)
	}
	wes.refused("monitor:stop", types.MonitorReq{ConnectionId: "c1"}, fault.CodeDenied)
	id := ada.startMonitor("c1")
	ada.ok("monitor:stop", types.MonitorReq{ConnectionId: "c1"})
	if end := ada.monitorEnd(id); end.State == webview.StateError {
		t.Fatalf("stopping the monitor failed it: %s", end.Error)
	}
}

func TestOneUsersMonitorStopLeavesAnothersRunning(t *testing.T) {
	d := deploy(t, true)
	admin := d.adminSession()
	admin.ok("connection:upsert", d.monitoredConnection("c1"))
	d.holds("ada", svc.RoleOwner, connectionNamed("c1"))
	d.holds("bob", svc.RoleOwner, connectionNamed("c1"))
	ada, bob := d.as("ada"), d.as("bob")
	ada.ok("client:connect", connectTo("c1"))
	bob.ok("client:connect", connectTo("c1"))

	adas := ada.startMonitor("c1")
	bobs := bob.startMonitor("c1")
	ada.ok("monitor:stop", types.MonitorReq{ConnectionId: "c1"})
	ada.monitorEnd(adas)

	if ada.monitoring("c1") {
		t.Fatal("ada's monitor still runs after she stopped it")
	}
	if !bob.monitoring("c1") {
		t.Fatal("ada's stop ended bob's monitor")
	}
	if _, more := bob.frame(bobs); !more {
		t.Fatal("bob's monitor stream ended when ada stopped hers")
	}
}

func TestAMonitorStreamClosesWhenItsGrantIsRevoked(t *testing.T) {
	was := svc.MonitorRecheck
	svc.MonitorRecheck = 50 * time.Millisecond
	t.Cleanup(func() { svc.MonitorRecheck = was })

	d := deploy(t, true)
	admin := d.adminSession()
	admin.ok("connection:upsert", d.monitoredConnection("c1"))
	d.holds("ada", svc.RoleOwner, connectionNamed("c1"))
	ada := d.as("ada")
	ada.ok("client:connect", connectTo("c1"))
	id := ada.startMonitor("c1")

	grant := authz.Tuple{Subject: authz.Entity{Type: "user", ID: "ada"}, Relation: svc.RoleOwner, Resource: connectionNamed("c1")}
	if err := d.sc.Authz().Writer().Revoke(context.Background(), grant); err != nil {
		t.Fatal(err)
	}
	if end := ada.monitorEnd(id); end.ErrorCode != fault.CodeDenied {
		t.Fatalf("the stream ended with %q %q after the grant went, want denied", end.ErrorCode, end.Error)
	}
}

func TestAReadUserRunsReadCommandsButNotWritesInTheConsole(t *testing.T) {
	d := deploy(t, true)
	admin := d.adminSession()
	admin.ok("connection:upsert", d.connection("c1", ""))
	if err := d.redis.Set("k", "v"); err != nil {
		t.Fatal(err)
	}
	d.holds("rea", "read", connectionNamed("c1"))
	d.holds("wes", "write", connectionNamed("c1"))
	rea, wes := d.as("rea"), d.as("wes")
	rea.ok("client:connect", connectTo("c1"))
	wes.ok("client:connect", connectTo("c1"))

	for _, cmd := range []string{"GET k", "STRLEN k", "TTL k", "PING", "OBJECT ENCODING k"} {
		rea.ok("console:exec", types.ConsoleInputEvent{ConnectionId: "c1", Command: cmd})
	}
	r := rea.refused("console:exec", types.ConsoleInputEvent{ConnectionId: "c1", Command: "SET k w"}, fault.CodeDenied)
	if r.detail["permission"] != svc.PermissionWrite || r.detail["command"] != "SET" {
		t.Fatalf("the refusal does not name the permission and the command: %v", r.detail)
	}
	rea.refused("console:exec", types.ConsoleInputEvent{ConnectionId: "c1", Command: "OBJECT FREQ-SET k"}, fault.CodeDenied)
	rea.refused("console:exec", types.ConsoleInputEvent{ConnectionId: "c1", Command: "KEYS *"}, fault.CodeDenied)
	if got, _ := d.redis.Get("k"); got != "v" {
		t.Fatalf("a reader changed k to %q", got)
	}
	wes.ok("console:exec", types.ConsoleInputEvent{ConnectionId: "c1", Command: "SET k w"})
	if got, _ := d.redis.Get("k"); got != "w" {
		t.Fatalf("a writer's SET left k at %q", got)
	}
}

func TestAConnectionAdminCanEditThatConnectionOnly(t *testing.T) {
	d := deploy(t, true)
	admin := d.adminSession()
	g := d.group(admin, "prod")
	admin.ok("connection:upsert", d.connection("c1", ""))
	admin.ok("connection:upsert", d.connection("c2", ""))
	d.holds("ada", svc.RoleOwner, connectionNamed("c1"))
	ada := d.as("ada")

	renamed := d.connection("c1", "")
	renamed.Name = "cache (ada)"
	ada.ok("connection:upsert", renamed)
	if c, err := d.sc.ConnectionModel.FindOne(context.Background(), "c1"); err != nil || c.Name != "cache (ada)" {
		t.Fatalf("ada's edit of c1 was not kept: %+v %v", c, err)
	}
	ada.refused("connection:upsert", d.connection("c2", ""), fault.CodeDenied)
	ada.refused("connection:upsert", d.connection("c9", ""), fault.CodeDenied)
	ada.refused("connection:upsert", d.connection("", ""), fault.CodeDenied)
	ada.refused("connection:upsert", d.connection("c1", g), fault.CodeDenied)
	withSSH := d.connection("c1", "")
	withSSH.SshEnable, withSSH.SshId = true, "s1"
	ada.refused("connection:upsert", withSSH, fault.CodeDenied)
	admin.ok("connection:upsert", d.connection("c1", g))
}

func TestAConnectionAdminWhoMovesTheAddressMustTypeTheStoredPasswordAgain(t *testing.T) {
	d := deploy(t, true)
	admin := d.adminSession()
	withPassword := d.connection("c1", "")
	withPassword.Password = "stored-secret"
	admin.ok("connection:upsert", withPassword)
	d.holds("ada", svc.RoleOwner, connectionNamed("c1"))
	ada := d.as("ada")

	for name, move := range map[string]func(*types.ConnectionReq){
		"host":            func(r *types.ConnectionReq) { r.Host = "attacker.example" },
		"port":            func(r *types.ConnectionReq) { r.Port++ },
		"addrs":           func(r *types.ConnectionReq) { r.Addrs = "attacker.example:6379" },
		"sock":            func(r *types.ConnectionReq) { r.Sock = "/tmp/attacker.sock" },
		"mode":            func(r *types.ConnectionReq) { r.Mode = "sentinel" },
		"sentinel master": func(r *types.ConnectionReq) { r.SentinelMaster = "evil" },
		"addr mapping":    func(r *types.ConnectionReq) { r.AddrMapping = "10.0.0.1:6379=attacker.example:6379" },
	} {
		moved := d.connection("c1", "")
		move(&moved)
		if r := ada.refused("connection:upsert", moved, fault.CodeDenied); r.detail["permission"] != svc.PermissionAdmin {
			t.Errorf("%s: the refusal does not name %s: %v", name, svc.PermissionAdmin, r.detail)
		}
	}
	if c, err := d.sc.ConnectionModel.FindOne(context.Background(), "c1"); err != nil || c.Host == "attacker.example" {
		t.Fatalf("the stored password now goes to another host: %+v %v", c, err)
	}

	renamed := d.connection("c1", "")
	renamed.Name = "kept address"
	ada.ok("connection:upsert", renamed)

	retyped := d.connection("c1", "")
	retyped.Port++
	retyped.Password = "typed-again"
	ada.ok("connection:upsert", retyped)

	elsewhere := d.connection("c1", "")
	elsewhere.Host = "other.example"
	admin.ok("connection:upsert", elsewhere)
}

func TestCommandsThatDestroyOrHandOverAServerNeedARecentSignInOnAProtectedConnection(t *testing.T) {
	d := deploy(t, true)
	admin := d.adminSession()
	admin.ok("connection:upsert", d.protectedConnection("c1", ""))
	admin.ok("client:connect", connectTo("c1"))
	for _, cmd := range []string{"SWAPDB 0 1", "SCRIPT FLUSH", "FUNCTION DELETE lib", "ACL SETUSER bob on", "DEBUG SLEEP 0", "SHUTDOWN NOSAVE"} {
		admin.refused("console:exec", types.ConsoleInputEvent{ConnectionId: "c1", Command: cmd}, fault.CodeStepUp)
	}
}

func (d *deployment) rowsOf(table, user string) int {
	d.t.Helper()
	var n int
	deadline := time.Now().Add(5 * time.Second)
	for {
		err := d.db.Get(&n, "SELECT COUNT(*) FROM "+table+" WHERE user_id = ?", user)
		if err == nil {
			return n
		}
		if !strings.Contains(err.Error(), "SQLITE_BUSY") || time.Now().After(deadline) {
			d.t.Fatal(err)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestDeletingAUserRemovesTheirPersonalData(t *testing.T) {
	d := deployKeepingUsers(t)
	admin := d.adminSession()
	admin.ok("connection:upsert", d.connection("c1", ""))
	perUser := d.connection("c2", "")
	perUser.CredentialMode = svc.CredentialPerUser
	admin.ok("connection:upsert", perUser)
	bossID, boss := d.signsInWithAPassword("boss")
	d.holds(bossID, "admin", everywhere())
	carlID, carl := d.signsInWithAPassword("carl")
	d.holds(carlID, "read", connectionNamed("c1"))
	d.holds(carlID, "read", connectionNamed("c2"))

	carl.ok("pin:set", types.UserConnectionPinReq{ConnectionId: "c1", Pinned: true})
	carl.ok("prefs:set", types.UserSettingSetReq{Name: "theme", Value: "dark"})
	carl.ok("preset:upsert", types.SearchPresetUpsertReq{Name: "mine", Filters: []types.KeyFilter{{Pattern: "a:*"}}})
	carl.ok("credential:save", types.CredentialReq{ConnectionId: "c2", Username: "carl", Password: "redis-pass"})
	key := "user:" + carlID
	tables := []string{"user_connection", "user_setting", "search_preset", "connection_credential"}
	for _, table := range tables {
		if d.rowsOf(table, key) == 0 {
			t.Fatalf("carl kept nothing in %s before the delete", table)
		}
	}

	boss.ok("sys:auth:users:delete", map[string]any{"id": carlID})
	deadline := time.Now().Add(30 * time.Second)
	for _, table := range tables {
		for d.rowsOf(table, key) > 0 {
			if time.Now().After(deadline) {
				t.Fatalf("%s still holds rows of the deleted user", table)
			}
			time.Sleep(20 * time.Millisecond)
		}
	}
}

func (d *deployment) grantsOn(on authz.Entity) []authz.Tuple {
	d.t.Helper()
	ts, _, err := d.engine.Tuples(context.Background(), authz.TupleQuery{Resource: on})
	if err != nil {
		d.t.Fatal(err)
	}
	return ts
}

func TestDeletingAConnectionRevokesItsGrants(t *testing.T) {
	d := deploy(t, true)
	admin := d.adminSession()
	g := d.group(admin, "prod")
	admin.ok("connection:upsert", d.connection("c1", g))
	admin.ok("connection:upsert", d.connection("c2", ""))
	d.holds("ana", "read", connectionNamed("c1"))
	d.holds("ana", "write", connectionNamed("c1"))
	d.holds("ana", "read", connectionNamed("c2"))
	d.holds("bob", "read", groupNamed(g))

	admin.ok("connection:delete", types.IdReq{Id: "c1"})
	if left := d.grantsOn(connectionNamed("c1")); len(left) != 0 {
		t.Fatalf("grants outlived connection c1: %+v", left)
	}
	if len(d.grantsOn(connectionNamed("c2"))) != 1 {
		t.Fatal("deleting c1 revoked a grant on c2")
	}
	admin.ok("group:delete", types.IdReq{Id: g})
	if left := d.grantsOn(groupNamed(g)); len(left) != 0 {
		t.Fatalf("grants outlived the group: %+v", left)
	}

}

func holderOf(t *testing.T, res types.AccessWhoRes, name, via string) types.AccessHolder {
	t.Helper()
	for _, h := range res.Holders {
		if h.Name == name && h.Via == via {
			return h
		}
	}
	t.Fatalf("no holder %q via %s in %+v", name, via, res.Holders)
	return types.AccessHolder{}
}

func TestWhoCanAccessNamesGrantsGroupsEveryResourceGlobalRolesAndTeamMembers(t *testing.T) {
	d := deployKeepingUsers(t)
	admin := d.adminSession()
	g := d.group(admin, "prod")
	admin.ok("connection:upsert", d.connection("c1", g))
	admin.ok("connection:upsert", d.connection("c2", ""))
	owenID, owen := d.signsInWithAPassword("owen")
	anaID, ana := d.signsInWithAPassword("ana")
	bobID, _ := d.signsInWithAPassword("bob")
	catID, _ := d.signsInWithAPassword("cat")
	danID, _ := d.signsInWithAPassword("dan")
	ctx := context.Background()
	var team struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(d.keeper.ok("sys:auth:teams:create", map[string]any{"name": "ops"})[0], &team); err != nil || team.ID == "" {
		t.Fatalf("create the team: %v", err)
	}
	d.keeper.ok("sys:auth:teams:addMember", map[string]any{"teamId": team.ID, "userId": bobID})
	d.holds(owenID, svc.RoleOwner, connectionNamed("c1"))
	d.holds(anaID, "read", connectionNamed("c1"))
	if err := d.engine.Grant(ctx, authz.Tuple{Subject: authz.Entity{Type: "team", ID: team.ID}, Relation: "write", Resource: groupNamed(g)}); err != nil {
		t.Fatal(err)
	}
	d.holds(catID, "read", everywhere())
	d.holds(danID, "read", connectionNamed("*"))

	var res types.AccessWhoRes
	_ = json.Unmarshal(owen.ok("access:who", types.AccessWhoReq{ResourceType: svc.ResourceConnection, ResourceId: "c1"})[0], &res)
	if h := holderOf(t, res, "ana", svc.ViaResource); h.Role != "read" {
		t.Fatalf("ana holds %q", h.Role)
	}
	holderOf(t, res, "owen", svc.ViaResource)
	ops := holderOf(t, res, "ops", svc.ViaGroup)
	if ops.ViaName != "prod" || ops.Role != "write" || len(ops.Members) != 1 || ops.Members[0].Name != "bob" {
		t.Fatalf("the team through the group reads %+v", ops)
	}
	holderOf(t, res, "dan", svc.ViaEvery)
	holderOf(t, res, "cat", svc.ViaGlobal)

	ana.refused("access:who", types.AccessWhoReq{ResourceType: svc.ResourceConnection, ResourceId: "c1"}, fault.CodeDenied)
	owen.refused("access:who", types.AccessWhoReq{ResourceType: svc.ResourceConnection, ResourceId: "c2"}, fault.CodeDenied)
	owen.refused("access:who", types.AccessWhoReq{ResourceType: "ssh", ResourceId: "s1"}, fault.CodeInvalid)

	var people types.AccessPeopleRes
	_ = json.Unmarshal(owen.ok("access:people", types.AccessPeopleReq{ResourceType: svc.ResourceConnection, ResourceId: "c1", Query: "b"})[0], &people)
	if len(people.People) != 1 || people.People[0].Id != bobID || !strings.HasPrefix(people.People[0].Name, "bob") {
		t.Fatalf("searching b finds %+v", people.People)
	}
	ana.refused("access:people", types.AccessPeopleReq{ResourceType: svc.ResourceConnection, ResourceId: "c1", Query: "b"}, fault.CodeDenied)
}

func TestWhoCanAccessAsksAboutEveryDeclaredRole(t *testing.T) {
	var declared []string
	for _, r := range handler.Roles {
		declared = append(declared, r.Name)
	}
	if !slices.Equal(declared, svc.AccessRoles) {
		t.Fatalf("access:who reads global holders of %v, the proto declares %v", svc.AccessRoles, declared)
	}
}
