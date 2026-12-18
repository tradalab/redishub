package main

import (
	"context"
	"embed"
	"errors"
	"flag"
	"io/fs"
	"log"
	"os"

	"github.com/tradalab/rdms/internal/handler"
	"github.com/tradalab/rdms/internal/svc"
	"github.com/tradalab/scorix/app"
	"github.com/tradalab/scorix/auth"
	traymod "github.com/tradalab/scorix/module/systemtray"
)

//go:embed all:.scorix/dist
var embeddedPublic embed.FS

//go:embed scorix.yaml
var manifest []byte

//go:embed assets/icon.ico
var trayIcon []byte

func authzOptions() app.Authz {
	return svc.WithSharing(app.Authz{Roles: handler.Roles, Superuser: handler.Superuser})
}

func main() {
	log.SetFlags(log.Ltime)
	if app.IsCLI(os.Args[1:], nil) {
		os.Exit(app.RunCLI(manifest, os.Args[1:], func(a *app.App) error {
			setup(a, auth.Options{})
			return nil
		}, app.Options{Manifest: manifest, Authz: authzOptions()}))
	}
	mode := flag.String("mode", envOr("SCORIX_MODE", "app"), "run mode: app | web (env: SCORIX_MODE)")
	addr := flag.String("addr", "", "web listen address override (default: manifest web.host:port / SCORIX_WEB_*)")
	webToken := flag.String("web-token", os.Getenv("SCORIX_WEB_TOKEN"), "web mode access token (env: SCORIX_WEB_TOKEN); off loopback, web mode needs this or a SCORIX_WEB_* sign-in, or refuses to start")
	configPath := flag.String("config", "", "runtime config overlay YAML (or set SCORIX_CONFIG)")
	flag.Parse()

	site, err := fs.Sub(embeddedPublic, ".scorix/dist")
	if err != nil {
		log.Fatal(err)
	}

	events := &svc.IdentityEvents{}
	a, err := app.New(app.Options{
		URL:               "scorix://app/index.html",
		Manifest:          manifest,
		WebToken:          *webToken,
		RuntimeConfigPath: *configPath,
		Authz:             authzOptions(),
	})
	if err != nil {
		log.Fatal(err)
	}
	a.Serve("scorix", site)

	a.Module(traymod.New(trayIcon))

	sc := setup(a, auth.Options{Hooks: events.Hooks()})
	events.Attach(sc)
	sc.Web = *mode == "web"
	defer sc.RedisManager.CloseAll()

	a.OnReady(func(*app.App) {
		ctx := context.Background()
		if err := sc.MigrateSettings(ctx); err != nil {
			log.Printf("settings migration failed (will retry next start): %v", err)
		}
		if err := sc.MigrateSecrets(ctx); err != nil {
			log.Printf("secrets migration failed (will retry next start): %v", err)
		}
		if !sc.GroupGrantsReachConnections() {
			log.Printf("the authz engine keeps no parent links, so a grant on a connection group does not reach its connections; grant each connection")
		}
		if err := sc.SyncResourceTree(ctx); err != nil {
			log.Printf("placing connections in their groups for grants failed (will retry next start): %v", err)
		}
		if n, err := sc.MigrateOwnerGrants(ctx); err != nil {
			log.Printf("renaming admin grants on connections and groups to owner failed (will retry next start): %v", err)
		} else if n > 0 {
			log.Printf("renamed %d admin grants on connections and groups to owner", n)
		}
	})

	if *mode == "web" {
		listen := *addr
		if listen == "" {
			listen = a.WebAddr()
		}
		log.Printf("RedisHub (web) on http://%s", listen)
		if err := a.RunWeb(listen); err != nil {
			log.Fatal(err)
		}
		return
	}
	if err := a.Run(); err != nil {
		if errors.Is(err, app.ErrAlreadyRunning) {
			return // the running instance was activated
		}
		log.Fatal(err)
	}
}

func setup(a *app.App, ao auth.Options) *svc.ServiceContext {
	sc := svc.NewServiceContext(a, ao)
	sc.RouteStates(sc)
	handler.RegisterHandlers(a, sc)
	return sc
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
