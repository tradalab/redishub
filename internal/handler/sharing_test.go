package handler_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/tradalab/scorix/fault"

	"github.com/tradalab/rdms/internal/svc"
	"github.com/tradalab/rdms/internal/types"
)

const passwordOfEveryTestUser = "correct horse battery staple"

const firstAdminLogin = "keeper"

func (d *deployment) signsInWithAPassword(login string) (string, *session) {
	d.t.Helper()
	if d.keeper == nil {
		d.holds(d.keeperID, "admin", everywhere())
		_, d.keeper = d.passwordSession(firstAdminLogin)
	}
	var u struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(d.keeper.ok("sys:auth:users:create", map[string]any{"login": login, "password": passwordOfEveryTestUser})[0], &u); err != nil || u.ID == "" {
		d.t.Fatalf("create %s: %v", login, err)
	}
	return d.passwordSession(login)
}

func (d *deployment) passwordSession(login string) (string, *session) {
	d.t.Helper()
	jar, _ := cookiejar.New(nil)
	b := &http.Client{Jar: jar}
	res, err := b.Get(d.site + "/auth/login")
	if err != nil {
		d.t.Fatal(err)
	}
	_ = res.Body.Close()
	base, _ := url.Parse(d.site + "/auth/")
	form := url.Values{"username": {login}, "password": {passwordOfEveryTestUser}}
	for _, c := range jar.Cookies(base) {
		if c.Name == "scorix_csrf" {
			form.Set("csrf", c.Value)
		}
	}
	req, _ := http.NewRequest(http.MethodPost, d.site+"/auth/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Origin", d.site)
	if res, err = b.Do(req); err != nil {
		d.t.Fatal(err)
	}
	_ = res.Body.Close()

	site, _ := url.Parse(d.site)
	h := http.Header{}
	for _, c := range jar.Cookies(site) {
		h.Add("Cookie", c.String())
	}
	if len(h.Values("Cookie")) == 0 {
		d.t.Fatalf("%s got no session cookie: %d", login, res.StatusCode)
	}
	s := d.dial(h)
	var me struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(s.ok("sys:auth:me", map[string]any{})[0], &me)
	return me.ID, s
}

func grantOf(user, role, resourceType, resourceID string) map[string]any {
	return map[string]any{"subjectKind": "user", "subjectId": user, "role": role, "resourceType": resourceType, "resourceId": resourceID}
}

func TestAConnectionAdminCanShareReadButNotAdmin(t *testing.T) {
	d := deployKeepingUsers(t)
	admin := d.adminSession()
	g := d.group(admin, "prod")
	admin.ok("connection:upsert", d.connection("c1", ""))
	admin.ok("connection:upsert", d.connection("c2", ""))
	admin.ok("connection:upsert", d.connection("c3", g))
	owenID, owen := d.signsInWithAPassword("owen")
	d.holds(owenID, svc.RoleOwner, connectionNamed("c1"))
	d.holds(owenID, svc.RoleOwner, groupNamed(g))
	ana := d.as("ana")

	owen.ok("sys:auth:grants:grant", grantOf("ana", "read", svc.ResourceConnection, "c1"))
	owen.ok("sys:auth:grants:grant", grantOf("ana", "write", svc.ResourceGroup, g))
	if got := listedIDs(t, ana.ok("connection:list", types.Empty{})); !slices.Equal(got, []string{"c1", "c3"}) {
		t.Fatalf("ana lists %v after owen shared c1 and the group, want c1 and c3", got)
	}

	r := owen.refused("sys:auth:grants:grant", grantOf("ana", svc.RoleOwner, svc.ResourceConnection, "c1"), fault.CodeDenied)
	if r.detail["role"] != svc.RoleOwner {
		t.Fatalf("the refusal does not name the role: %v", r.detail)
	}
	owen.refused("sys:auth:grants:grant", grantOf("ana", "read", svc.ResourceConnection, "c2"), fault.CodeDenied)
	owen.refused("sys:auth:grants:grant", grantOf("ana", "read", svc.ResourceConnection, "*"), fault.CodeDenied)
	owen.refused("sys:auth:grants:revoke", grantOf(owenID, svc.RoleOwner, svc.ResourceConnection, "c1"), fault.CodeDenied)

	owen.ok("sys:auth:grants:revoke", grantOf("ana", "read", svc.ResourceConnection, "c1"))
	if got := listedIDs(t, ana.ok("connection:list", types.Empty{})); !slices.Equal(got, []string{"c3"}) {
		t.Fatalf("ana lists %v after owen unshared c1, want c3", got)
	}
}

func TestTheSignInPageSpeaksJapaneseToAJapaneseBrowser(t *testing.T) {
	d := deployKeepingUsers(t)
	req, _ := http.NewRequest(http.MethodGet, d.site+"/auth/login", nil)
	req.Header.Set("Accept-Language", "ja-JP,ja;q=0.9,en;q=0.5")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	raw, _ := io.ReadAll(res.Body)
	page := string(raw)
	if res.Header.Get("Content-Language") != "ja" || !strings.Contains(page, "<h1>サインイン</h1>") || !strings.Contains(page, "パスワード") {
		t.Fatalf("the sign-in page for ja: %s %q", res.Header.Get("Content-Language"), page)
	}
}

func TestTheSignInPageShowsTheRedisHubBrandFromALogoReachableWithoutASession(t *testing.T) {
	d := deployKeepingUsers(t)
	res, err := http.Get(d.site + "/auth/login")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	raw, _ := io.ReadAll(res.Body)
	page := string(raw)
	if !strings.Contains(page, "<span>"+svc.SignInTitle+"</span>") || !strings.Contains(page, `<img src="`+svc.SignInLogoURL+`"`) {
		t.Fatalf("the sign-in page carries no RedisHub title and logo: %q", page)
	}
	logo, err := url.Parse(svc.SignInLogoURL)
	if err != nil || logo.Scheme != "https" {
		t.Fatalf("the logo %q is not an https URL, and a path on this site answers 401 before sign-in", svc.SignInLogoURL)
	}
	if csp := res.Header.Get("Content-Security-Policy"); !strings.Contains(csp, "img-src data: https://"+logo.Host) {
		t.Fatalf("the page CSP does not let the logo load: %s", csp)
	}
}
