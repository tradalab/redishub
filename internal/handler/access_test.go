package handler_test

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/gorilla/websocket"
	"github.com/jmoiron/sqlx"
	"github.com/pressly/goose/v3"
	"github.com/tradalab/scorix/app"
	"github.com/tradalab/scorix/auth"
	"github.com/tradalab/scorix/auth/authz/local"
	"github.com/tradalab/scorix/auth/identity"
	"github.com/tradalab/scorix/auth/identity/backend"
	"github.com/tradalab/scorix/auth/identity/memory"
	"github.com/tradalab/scorix/auth/identity/password"
	"github.com/tradalab/scorix/auth/identity/sqlstore/provider"
	"github.com/tradalab/scorix/authz"
	"github.com/tradalab/scorix/kernel"
	scorixsqlx "github.com/tradalab/scorix/module/sqlx"
	scorixsecrets "github.com/tradalab/scorix/secrets"
	"github.com/tradalab/scorix/webview"
	_ "modernc.org/sqlite"

	"github.com/tradalab/rdms/idl/migration"
	"github.com/tradalab/rdms/internal/events"
	"github.com/tradalab/rdms/internal/handler"
	"github.com/tradalab/rdms/internal/model"
	"github.com/tradalab/rdms/internal/svc"
	"github.com/tradalab/rdms/internal/types"
)

const userHeader = "X-Test-User"

type deployment struct {
	t        *testing.T
	sc       *svc.ServiceContext
	db       *sqlx.DB
	engine   authz.Writer
	url      string
	site     string
	redis    *miniredis.Miniredis
	keeper   *session
	keeperID string
}

func sealWithATestKey(t *testing.T) {
	t.Helper()
	var k [32]byte
	_, _ = rand.Read(k[:])
	t.Setenv("SCORIX_MASTER_KEY", base64.StdEncoding.EncodeToString(k[:]))
	store, err := scorixsecrets.OpenFromEnv("com.tradalab.redishub.test", "SCORIX_MASTER_KEY")
	if err != nil {
		t.Fatal(err)
	}
	model.SetSecretCodec(store)
}

func migratedDB(t *testing.T) *sqlx.DB {
	t.Helper()
	db, err := sqlx.Open("sqlite", filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := goose.SetDialect("sqlite3"); err != nil {
		t.Fatal(err)
	}
	goose.SetBaseFS(migration.FS)
	goose.SetLogger(goose.NopLogger())
	defer goose.SetBaseFS(nil)
	if err := goose.UpContext(context.Background(), db.DB, migration.Dir); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

func deploy(t *testing.T, signedIn bool) *deployment {
	t.Helper()
	return boot(t, signedIn, false, nil)
}

func deployUnder(t *testing.T, pol kernel.Policy) *deployment {
	t.Helper()
	return boot(t, true, false, pol)
}

func deployKeepingUsers(t *testing.T) *deployment {
	t.Helper()
	return boot(t, true, true, nil)
}

func boot(t *testing.T, signedIn, keepsUsers bool, pol kernel.Policy) *deployment {
	t.Helper()
	sealWithATestKey(t)
	if signedIn {
		t.Setenv("SCORIX_WEB_TRUSTED_PROXIES", "127.0.0.1/32,::1/128")
		t.Setenv("SCORIX_WEB_TRUSTED_HEADER", userHeader)
	}
	if keepsUsers {
		t.Setenv("SCORIX_WEB_LOCAL", "1")
		t.Setenv("SCORIX_WEB_SESSIONS", "")
	}
	db := migratedDB(t)
	conn := func() scorixsqlx.Conn { return db }
	relations := local.NewMemoryRelations()
	teams := memory.NewTeams()
	people := memory.NewUsers()
	engine := local.New(handler.Roles, local.Stores{Users: people, Teams: teams, Bindings: teams, Relations: relations})
	sc := &svc.ServiceContext{
		Web:                       true,
		RedisManager:              svc.NewManager(),
		ConnectionModel:           model.NewConnectionModel(conn),
		SshModel:                  model.NewSshModel(conn),
		TlsModel:                  model.NewTlsModel(conn),
		ProxyModel:                model.NewProxyModel(conn),
		GroupModel:                model.NewGroupModel(conn),
		SearchPresetModel:         model.NewSearchPresetModel(conn),
		ConnectionCredentialModel: model.NewConnectionCredentialModel(conn),
		UserConnectionModel:       model.NewUserConnectionModel(conn),
		UserSettingModel:          model.NewUserSettingModel(conn),
	}
	t.Cleanup(sc.RedisManager.CloseAll)

	events := &svc.IdentityEvents{}
	z := app.Authz{Roles: handler.Roles, Superuser: handler.Superuser}
	if pol == nil && !keepsUsers {
		z.Engine = engine
	}
	a, err := app.New(app.Options{
		URL:    "scorix://app/index.html",
		Authz:  svc.WithSharing(z),
		Policy: pol,
	})
	if err != nil {
		t.Fatal(err)
	}
	keeper := ""
	ao := auth.Options{Hooks: events.Hooks(), Pages: svc.AuthPages()}
	if keepsUsers {
		users := filepath.Join(t.TempDir(), "users.db")
		keeper = seedUser(t, users, firstAdminLogin)
		mod := scorixsqlx.New(scorixsqlx.WithDriver("sqlite"))
		mod.RegisterDriver("sqlite", func(dsn string) (*sqlx.DB, error) { return sqlx.Connect("sqlite", dsn) })
		a.SetModuleConfig("sqlx", map[string]any{"dsn": users})
		a.Module(mod)
		ao.Store = provider.New(mod.SQL, "sqlite")
	}
	users := auth.New(ao)
	a.UseAuth(users)
	sc.Directory = users.Directory
	events.Attach(sc)
	sc.Authz = a.Authz
	sc.RouteStates(a)
	a.Serve("scorix", fstest.MapFS{"index.html": {Data: []byte("<html></html>")}})
	handler.RegisterHandlers(a, sc)
	ts := httptest.NewServer(a.Handler())
	t.Cleanup(ts.Close)
	var grants authz.Writer = engine
	if keepsUsers {
		grants = a.Authz().Writer()
	}
	return &deployment{t: t, sc: sc, db: db, engine: grants, url: "ws" + strings.TrimPrefix(ts.URL, "http") + "/ipc", site: ts.URL, redis: miniredis.RunT(t), keeperID: keeper}
}

func seedUser(t *testing.T, file, login string) string {
	t.Helper()
	ctx := context.Background()
	db, err := sql.Open("sqlite", file)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	b, err := provider.New(func() *sql.DB { return db }, "sqlite")(ctx, backend.OpenOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Release()
	now := time.Now()
	u := identity.User{ID: identity.NewID(), Login: login, Kind: identity.Person, Source: "local", Stamp: identity.NewStamp(), Created: now, Updated: now}
	if err := b.Accounts.Create(ctx, u); err != nil {
		t.Fatal(err)
	}
	phc, err := password.Hash(passwordOfEveryTestUser)
	if err != nil {
		t.Fatal(err)
	}
	if err := b.Accounts.SetPassword(ctx, u.ID, phc); err != nil {
		t.Fatal(err)
	}
	return u.ID
}

func (d *deployment) holds(user, role string, on authz.Entity) {
	d.t.Helper()
	if err := d.engine.Grant(context.Background(), authz.Tuple{Subject: authz.Entity{Type: "user", ID: user}, Relation: role, Resource: on}); err != nil {
		d.t.Fatal(err)
	}
}

func everywhere() authz.Entity { return authz.Entity{} }

func connectionNamed(id string) authz.Entity {
	return authz.Entity{Type: svc.ResourceConnection, ID: id}
}

func groupNamed(id string) authz.Entity { return authz.Entity{Type: svc.ResourceGroup, ID: id} }

type session struct {
	t    *testing.T
	ws   *websocket.Conn
	next int
}

func (d *deployment) as(user string) *session {
	d.t.Helper()
	h := http.Header{}
	if user != "" {
		h.Set(userHeader, user)
	}
	return d.dial(h)
}

func (d *deployment) dial(h http.Header) *session {
	d.t.Helper()
	ws, res, err := websocket.DefaultDialer.Dial(d.url, h)
	if err != nil {
		d.t.Fatalf("open the socket with %v: %v", h, err)
	}
	_ = res.Body.Close()
	d.t.Cleanup(func() { _ = ws.Close() })
	return &session{t: d.t, ws: ws}
}

type reply struct {
	frames []json.RawMessage
	code   string
	detail map[string]any
	err    string
}

var streams = map[string]bool{
	"client:keys-delete-by-prefix": true, "console:exec": true, "transfer:import": true, "monitor:start": true,
}

func (s *session) open(name string, req any) string {
	s.t.Helper()
	s.next++
	id := "c" + strconv.Itoa(s.next)
	data, err := json.Marshal(req)
	if err != nil {
		s.t.Fatal(err)
	}
	msg := webview.Message{ID: id, Kind: webview.KindCommand, Name: name, Data: data}
	if streams[name] {
		msg.Kind, msg.State = webview.KindRPC, webview.StateOpen
	}
	raw, _ := json.Marshal(msg)
	if err := s.ws.WriteMessage(websocket.TextMessage, raw); err != nil {
		s.t.Fatal(err)
	}
	return id
}

func (s *session) frame(id string) (webview.Message, bool) {
	s.t.Helper()
	_ = s.ws.SetReadDeadline(time.Now().Add(5 * time.Second))
	for {
		_, data, err := s.ws.ReadMessage()
		if err != nil {
			s.t.Fatalf("read: %v", err)
		}
		var msg webview.Message
		_ = json.Unmarshal(data, &msg)
		if msg.ID == id {
			return msg, msg.State == webview.StateMsg
		}
	}
}

func (s *session) call(name string, req any) reply {
	s.t.Helper()
	id := s.open(name, req)
	var r reply
	for {
		msg, more := s.frame(id)
		if more {
			r.frames = append(r.frames, msg.Data)
			continue
		}
		if msg.Kind == webview.KindCommand && msg.State == webview.StateDone {
			r.frames = append(r.frames, msg.Data)
		}
		if msg.State == webview.StateError {
			r.code, r.err = msg.ErrorCode, msg.Error
			_ = json.Unmarshal(msg.ErrorData, &r.detail)
		}
		return r
	}
}

func (s *session) statesUntil(connectionID string) []types.ClientStateEvent {
	s.t.Helper()
	_ = s.ws.SetReadDeadline(time.Now().Add(5 * time.Second))
	var got []types.ClientStateEvent
	for {
		_, data, err := s.ws.ReadMessage()
		if err != nil {
			s.t.Fatalf("no state of %s arrived: %v", connectionID, err)
		}
		var msg webview.Message
		_ = json.Unmarshal(data, &msg)
		if msg.Kind != webview.KindEvent || msg.Name != events.EventClientState {
			continue
		}
		var ev types.ClientStateEvent
		_ = json.Unmarshal(msg.Data, &ev)
		got = append(got, ev)
		if ev.ConnectionId == connectionID {
			return got
		}
	}
}

func (s *session) ok(name string, req any) []json.RawMessage {
	s.t.Helper()
	r := s.call(name, req)
	if r.code != "" || r.err != "" {
		s.t.Fatalf("%s: %s %s", name, r.code, r.err)
	}
	return r.frames
}

func (s *session) refused(name string, req any, code string) reply {
	s.t.Helper()
	r := s.call(name, req)
	if r.code != code {
		s.t.Fatalf("%s: code %q (%s), want %q", name, r.code, r.err, code)
	}
	return r
}

func (d *deployment) redisAt() (string, int32) {
	host, port, _ := net.SplitHostPort(d.redis.Addr())
	p, _ := strconv.Atoi(port)
	return host, int32(p)
}

func (d *deployment) connection(id, group string) types.ConnectionReq {
	host, port := d.redisAt()
	return types.ConnectionReq{Id: id, Name: id, Mode: "standalone", Network: "tcp", Host: host, Port: port, DialTimeout: 5, ExecTimeout: 5, GroupId: group}
}

func (d *deployment) protectedConnection(id, group string) types.ConnectionReq {
	c := d.connection(id, group)
	c.Protected = true
	return c
}

func (d *deployment) adminSession() *session {
	d.holds("root", "admin", everywhere())
	return d.as("root")
}

func (d *deployment) group(admin *session, name string) string {
	d.t.Helper()
	var res types.UpsertRes
	_ = json.Unmarshal(admin.ok("group:upsert", types.GroupUpsertReq{Name: name})[0], &res)
	return res.Id
}

func listedIDs(t *testing.T, frames []json.RawMessage) []string {
	t.Helper()
	var res types.ConnectionListRes
	if err := json.Unmarshal(frames[0], &res); err != nil {
		t.Fatal(err)
	}
	ids := []string{}
	for _, c := range res.Items {
		ids = append(ids, c.Id)
	}
	return ids
}

func connectTo(id string) types.ClientConnectReq { return types.ClientConnectReq{ConnectionId: id} }
