package handler_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/tradalab/scorix/fault"

	"github.com/tradalab/rdms/internal/types"
)

func presetsOf(t *testing.T, s *session) map[string]bool {
	t.Helper()
	var res types.SearchPresetListRes
	if err := json.Unmarshal(s.ok("preset:list", types.Empty{})[0], &res); err != nil {
		t.Fatal(err)
	}
	out := map[string]bool{}
	for _, p := range res.Items {
		out[p.Name] = p.Shared
	}
	return out
}

func savedPreset(t *testing.T, s *session, name string, shared bool) string {
	t.Helper()
	var res types.UpsertRes
	if err := json.Unmarshal(s.ok("preset:upsert", types.SearchPresetUpsertReq{Name: name, Shared: shared})[0], &res); err != nil {
		t.Fatal(err)
	}
	return res.Id
}

func TestAUsersPresetIsInvisibleToOthers(t *testing.T) {
	d := deploy(t, true)
	admin := d.adminSession()
	admin.ok("connection:upsert", d.connection("c1", ""))
	d.holds("ana", "read", connectionNamed("c1"))
	d.holds("bob", "read", connectionNamed("c1"))
	ana, bob := d.as("ana"), d.as("bob")

	mine := savedPreset(t, ana, "ana-only", false)
	savedPreset(t, admin, "team", true)

	if got := presetsOf(t, ana); len(got) != 2 || got["ana-only"] || !got["team"] {
		t.Fatalf("ana sees %v, want her own preset and the shared one marked shared", got)
	}
	if got := presetsOf(t, bob); len(got) != 1 || !got["team"] {
		t.Fatalf("bob sees %v, want only the shared preset", got)
	}
	bob.refused("preset:delete", types.IdReq{Id: mine}, fault.CodeNotFound)
	bob.ok("preset:upsert", types.SearchPresetUpsertReq{Id: mine, Name: "taken"})
	if got := presetsOf(t, ana); got["taken"] || len(got) != 2 {
		t.Fatalf("bob writing to ana's preset id changed what ana sees: %v", got)
	}
}

func TestOnlyAGlobalWriterKeepsSharedPresets(t *testing.T) {
	d := deploy(t, true)
	admin := d.adminSession()
	admin.ok("connection:upsert", d.connection("c1", ""))
	d.holds("ana", "write", connectionNamed("c1"))
	d.holds("wes", "write", everywhere())
	ana, wes := d.as("ana"), d.as("wes")

	ana.refused("preset:upsert", types.SearchPresetUpsertReq{Name: "x", Shared: true}, fault.CodeDenied)
	shared := savedPreset(t, wes, "team", true)
	ana.refused("preset:upsert", types.SearchPresetUpsertReq{Id: shared, Name: "team"}, fault.CodeDenied)
	ana.refused("preset:delete", types.IdReq{Id: shared}, fault.CodeDenied)
	wes.ok("preset:delete", types.IdReq{Id: shared})

	d.as("nobody").refused("preset:upsert", types.SearchPresetUpsertReq{Name: "x"}, fault.CodeDenied)
}

func pinsOf(t *testing.T, s *session) []types.UserConnectionItem {
	t.Helper()
	var res types.UserConnectionListRes
	if err := json.Unmarshal(s.ok("pin:list", types.Empty{})[0], &res); err != nil {
		t.Fatal(err)
	}
	return res.Items
}

func TestPinsAndRecentOpensBelongToTheCallerAndFollowTheirGrants(t *testing.T) {
	d := deploy(t, true)
	admin := d.adminSession()
	admin.ok("connection:upsert", d.connection("c1", ""))
	admin.ok("connection:upsert", d.connection("c2", ""))
	d.holds("ana", "read", connectionNamed("c1"))
	d.holds("bob", "read", connectionNamed("c1"))
	ana, bob := d.as("ana"), d.as("bob")

	ana.ok("pin:set", types.UserConnectionPinReq{ConnectionId: "c1", Pinned: true})
	ana.ok("client:connect", connectTo("c1"))
	ana.refused("pin:set", types.UserConnectionPinReq{ConnectionId: "c2", Pinned: true}, fault.CodeDenied)

	got := pinsOf(t, ana)
	if len(got) != 1 || got[0].ConnectionId != "c1" || !got[0].Pinned || got[0].LastOpened == 0 {
		t.Fatalf("ana's pins %+v, want c1 pinned and opened", got)
	}
	if got := pinsOf(t, bob); len(got) != 0 {
		t.Fatalf("bob sees ana's pins: %+v", got)
	}

	admin.ok("pin:set", types.UserConnectionPinReq{ConnectionId: "c2", Pinned: true})
	d.holds("bob", "read", connectionNamed("c2"))
	if got := pinsOf(t, bob); len(got) != 0 {
		t.Fatalf("bob sees the admin's pin on c2: %+v", got)
	}

	admin.ok("connection:delete", types.IdReq{Id: "c1"})
	if got := pinsOf(t, ana); len(got) != 0 {
		t.Fatalf("a deleted connection stays in ana's pins: %+v", got)
	}
}

func TestUISettingsArePerUser(t *testing.T) {
	d := deploy(t, true)
	admin := d.adminSession()
	admin.ok("connection:upsert", d.connection("c1", ""))
	d.holds("ana", "read", connectionNamed("c1"))
	d.holds("bob", "read", connectionNamed("c1"))
	ana, bob := d.as("ana"), d.as("bob")

	ana.ok("prefs:set", types.UserSettingSetReq{Name: "language", Value: "ja"})
	ana.ok("prefs:set", types.UserSettingSetReq{Name: "theme", Value: "dark"})
	ana.refused("prefs:set", types.UserSettingSetReq{Name: "autoupdate", Value: "1"}, fault.CodeInvalid)
	ana.refused("prefs:set", types.UserSettingSetReq{Name: "theme", Value: "neon"}, fault.CodeInvalid)

	read := func(s *session) []string {
		var res types.UserSettingListRes
		if err := json.Unmarshal(s.ok("prefs:list", types.Empty{})[0], &res); err != nil {
			t.Fatal(err)
		}
		out := []string{}
		for _, it := range res.Items {
			out = append(out, it.Name+"="+it.Value)
		}
		slices.Sort(out)
		return out
	}
	if got := read(ana); !slices.Equal(got, []string{"language=ja", "theme=dark"}) {
		t.Fatalf("ana's settings %v", got)
	}
	if got := read(bob); len(got) != 0 {
		t.Fatalf("bob sees ana's settings: %v", got)
	}
	ana.ok("prefs:set", types.UserSettingSetReq{Name: "theme", Value: ""})
	if got := read(ana); !slices.Equal(got, []string{"language=ja"}) {
		t.Fatalf("clearing theme left %v", got)
	}
}

func TestOpeningAnotherDatabaseLeavesEveryoneElsesClientOpen(t *testing.T) {
	d := deploy(t, true)
	admin := d.adminSession()
	admin.ok("connection:upsert", d.connection("c1", ""))
	d.holds("ana", "read", connectionNamed("c1"))
	d.holds("bob", "read", connectionNamed("c1"))
	ana, bob := d.as("ana"), d.as("bob")
	var before string
	if err := d.db.Get(&before, "SELECT updated_at FROM connection WHERE id = 'c1'"); err != nil {
		t.Fatal(err)
	}

	ana.ok("client:connect", connectTo("c1"))
	bob.ok("client:connect", types.ClientConnectReq{ConnectionId: "c1", DatabaseIndex: 1})

	var after string
	var lastDb int
	if err := d.db.QueryRow("SELECT updated_at, last_db FROM connection WHERE id = 'c1'").Scan(&after, &lastDb); err != nil {
		t.Fatal(err)
	}
	if after != before {
		t.Fatalf("a reader's connect rewrote the connection row: updated_at %s became %s, which reopens every cached client", before, after)
	}
	if lastDb != 1 {
		t.Fatalf("last_db is %d, want 1", lastDb)
	}
}
