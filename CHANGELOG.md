# Changelog

---

## [1.20.0]

### 🚀 Features

- **web:** Sign-in for the web build. With `SCORIX_WEB_LOCAL=1` RedisHub keeps its own users: a one-time setup link for the first admin, invites, password resets, sessions you can see and revoke, personal access tokens, an audit log, and command-line rescue. Single sign-on through one or more OIDC providers works alone or beside it, and their groups can become teams and roles
- **web:** Two-step sign-in with an authenticator app and passkeys, required per role if you choose
- **access:** Six roles - `read`, `write`, `owner`, `auditor`, `operator`, `admin` - granted everywhere, on one connection or on a group, to a person or a team, with an expiry if you want. **Share** on a connection or group shows who can open it and why
- **connections:** A **Protected** switch per connection. On a protected connection `FLUSHALL`, `CONFIG SET`, scripts, **Delete keys by prefix** and the other destructive commands need `owner` and a sign-in from the last 5 minutes
- **connections:** Each person can sign in to Redis with their own ACL user instead of the login saved on the connection, so Redis applies their own rights
- **console:** `MULTI`, `EXEC`, `DISCARD`, `WATCH`, `UNWATCH` and `SELECT` run in the console, on a Redis connection kept for that tab, and the prompt follows the database you select
- **workspace:** Pinned and recent connections, personal search presets, and language and theme are kept per account in the web build
- **updater:** Updates download inside the app with progress and Cancel, then install now or when you quit; a version can be skipped, and the AppImage updates itself
- **updater:** If a new version fails to start, RedisHub goes back to the previous one and says so once
- **packaging:** A `.deb` package for Debian and Ubuntu, and Releases carry an `appcast.json` so the updater picks the right file for each install

### 🐛 Fixes

- **connections:** A connection saved with a dial timeout of 0 opens again, with the default of 60 seconds
- **settings:** The version shown in Settings is the one of the running app
- **web:** Password reset links and sign-in links stop working once the account's password, email or user name changes

### ⚠️ Behavior changes

- **web:** The web build no longer starts on a public address without a sign-in method (`SCORIX_WEB_LOCAL`, OIDC or `SCORIX_WEB_TOKEN`)
- **connections:** Every connection that existed before 1.20.0 is protected after the upgrade; new connections start unprotected
- **connections:** Changing where a connection points, or how it signs in to Redis, deletes the Redis logins people saved for it
- **web:** Slow Query needs `owner` on the connection, since the slow log shows other clients' commands and their arguments
- **security:** Saved passwords on connections and on SSH, TLS and proxy profiles are write-only: forms show **Set** and keep the stored value when left empty
- **web:** Confirming who you are before a protected action asks for every factor you have: your password and your authenticator code, or a passkey if you have only passkeys
- **macos:** The app is ad-hoc signed, so a downloaded copy is no longer reported as damaged. It is still not signed with an Apple Developer ID, so macOS asks once before opening it

### 🔧 Chores

- **deps:** Scorix v0.49.0 and Lyra 3.28.0

---

## [1.19.0]

### 🚀 Features

- **ssh:** SSH host keys are pinned. The first time a tunnel reaches a bastion, RedisHub shows its fingerprint and asks whether to trust it - from Test in the SSH form, Test in the connection form, or when the connection opens. If the bastion later shows a different key, the prompt says so with a red confirm button, and nothing connects until you choose. Before this, any host key was accepted
- **updater:** Release notes are drawn with headings, lists, bold, `code` and links, in the update toast and the settings panel, and GitHub Releases now carry them
- **sidebar:** The connection filter ignores Vietnamese accents - `da nang` finds `Máy Đà Nẵng`

### 🐛 Fixes

- **ssh:** Connections through an SSH tunnel keep RESP3 and their read and write timeouts, which were turned off for tunnels before
- **ssh:** A connection still open when its bastion changed host key now asks again instead of retrying forever behind "Cannot reach the server"

### ⚠️ Behavior changes

- **ssh:** After upgrading, every saved SSH config asks once to trust its host key, since no key was pinned before
- **ssh:** Saving an SSH config keeps its pinned key; changing its host or port drops the pin
- **security:** A secret that cannot be decrypted on this machine reads as empty and is kept as it is on save, instead of showing the ciphertext as the password
- **settings:** Settings move into `store.json` beside the database on first launch; nothing to do by hand

### 🔧 Chores

- **deps:** Scorix v0.42.0 and Lyra 3.19.0 - connection forms, the connection tree, release notes, SSH dialing, secrets, ordering and settings now come from the shared framework

---

## [1.18.1]

### 🔧 Chores

- **ci:** Scorix v0.37.1 - the macOS build moves to the `macos-15` runner, because GitHub retired `macos-14` and the 1.18.0 release stopped before anything was published. 1.18.1 ships everything listed under 1.18.0

---

## [1.18.0]

### 🚀 Features

- **sidebar:** Drag to reorder groups and connections. Drop a connection on a group to move it there, or on the empty space below the tree to take it out of its group. The order is saved; new items go to the end. Dragging is off while the filter is in use
- **analysis:** Memory by prefix - a sampled or full scan draws a tree-map of memory per key prefix, three levels deep, with the delimiter of your choice (`:` `/` `.` `|` `_`). Click a block to open it
- **key-browser:** Export keys to a file as NDJSON (one key per line with its type, TTL and full value, binary as base64) or MessagePack (smaller, binary kept as is) - a single key or a prefix from its menu, or everything matching the filter from the button beside Load All. Streams keep their consumer groups and where each one stands, though not their consumers or pending entries. In the web app the browser downloads the file
- **analysis, slow-log:** Export results - the full analysis report as JSON, the largest keys and memory by prefix as CSV, and the slow log as CSV or JSON. CSV files open in Excel with Vietnamese and Japanese intact
- **key-browser:** Import keys from a RedisHub export - pick the file from the browser menu, see how many keys it holds per type, how many already exist and which lines cannot be read, then choose whether to overwrite and whether to keep TTLs. Each key is written in one MULTI, so it never appears half written. Either format is read, told apart by its content. Blocked on read-only connections. In the web app the file is uploaded from the browser, up to 1 GB

### 🐛 Fixes

- **sidebar:** Deleting a group no longer hides its connections - they move to the top level, after the ones already there, and any a past delete hid show up again
- **key-browser, sidebar:** Keys, connections and groups sort naturally - `key2` before `key10`, upper and lower case mixed, and accented Vietnamese names beside their plain letter instead of at the end
- **i18n:** The Key List headers, the bulk-delete confirm button, the empty filter result and the SSH, TLS and proxy form errors showed raw translation keys (`ttl`, `size`, `keys`, `delete_all`, `no_keys_match`, `validation_error`) instead of text
- **key-browser:** The Load More and Load All buttons had the raw keys `load_more` and `load_all` as their tooltips

### 🔧 Chores

- **deps:** Scorix v0.36.0 - on Linux the AppImage adds itself to the app menu, named after the app identifier
- **app:** Connections and groups gain a saved order, added to an existing database on launch

---

## [1.17.0]

### 🚀 Features

- **connection:** Tags - label a connection with anything the group does not already say (team, region, cluster); type one and press Enter or a comma, with the tags already in use offered as you type
- **sidebar:** The filter matches a connection's host, cluster and sentinel addresses, socket and tags as well as its name, and opens every group that holds a match
- **sidebar:** Groups you left open stay open across restarts, and a group row counts its connected, connecting and unreachable connections, so an outage is visible with the group collapsed
- **connection:** The unreachable banner says when RedisHub tries again (30s after a failed check, backing off to 60s while the server stays down)
- **sidebar:** Every open connection gets its own icon in the left rail, tinted with its color and carrying its state dot, in place of the single Browser icon. A click returns to the tab you last used on that connection; right-click to disconnect. The Connections icon is now a folder tree, so it no longer looks like a connection
- **key-browser:** Filters, key type and expanded folders are kept per connection and database, so switching back finds the view as you left it
- **connection:** In the desktop app, closing the last tab of a connection disconnects it, so nothing stays open that no tab shows. Web mode keeps the connection, since other people on the server may be using it

### 🐛 Fixes

- **key-browser:** A filter typed on one connection or database was carried over and run against the next one you opened
- **connection:** Deleting a connection that was open left its client and heartbeat running and its tabs on screen; it now closes both
- **shell:** Disconnecting the connection you were browsing while another one still had tabs open crashed the window (React #301); the browser now moves to the connection that took over

---

## [1.16.0]

### 🚀 Features

- **connection:** Live connection state - a dot in the sidebar, on every tab and in the console shows connecting, connected with its round-trip time, or unreachable, and a tab whose server stops answering gets a banner with a Reconnect button. Every window and browser tab sees the same state
- **connection:** Colors for connections and groups - pick one of eight; a connection with no color of its own wears its group's, and its icon follows the type (standalone, sentinel, cluster)
- **app:** An About panel, and automatic update checks can be turned off in web mode
- **key-browser:** The database picker names the database, `DB3 (15)`, instead of showing counts alone

### 🐛 Fixes

- **ssh:** A tunnel died seconds after connecting, because the deadline set for the handshake was never cleared, and never recovered once the bastion restarted or a NAT mapping expired. Tunnels now stay up, redial a dropped session, and close on disconnect
- **shell:** On macOS and Linux, and in web mode served over plain http anywhere but localhost, no tab could be opened and Copy key name did nothing - both used browser APIs that need a secure context
- **connection:** Disconnect closes every database that connection opened and its tabs, leaves the connection you are browsing untouched, and no longer reports an error for a connection that was never opened
- **graph:** A server without the graph module says so, in the graph view and in New Key, instead of showing `ERR unknown command 'GRAPH.QUERY'`. A read-only connection to a module without `GRAPH.RO_QUERY` gets its own message
- **graph:** The graph survives a window resize, and Reload keeps the query you typed
- **monitor:** The Monitor tab no longer shows RedisHub's own health-check pings
- **sidebar:** The dot beside the database name stayed green while the server was unreachable
- **docker:** The web image build skipped every native build script, because `pnpm-workspace.yaml` was not copied into the install stage

### 🔧 Chores

- **deps:** Scorix v0.28.0, golang.org/x/crypto v0.57.0 and x/net v0.59.0, closing seven reachable SSH vulnerabilities
- **app:** Schema changes ship as goose migrations, so an existing database gains new columns on launch

---

## [1.15.1]

### 🐛 Fixes

- **docker:** The web image failed to build - `go.mod` moved to Go 1.27 but `Dockerfile_web` still pulled `golang:1.26-alpine`, so `go mod download` refused with `go.mod requires go >= 1.27.0`. Desktop builds were unaffected; only the container image was missing for 1.15.0

---

## [1.15.0]

### 🚀 Features

- **shell:** RedisGraph support - a `graphdata` key opens into a Cypher console with syntax highlighting and schema-aware completion, and the answer reads either as an interactive node-link graph or as the raw table. Create graph keys from the New Key dialog and filter the browser by graph type. Works against RedisGraph and FalkorDB
- **shell:** RedisJSON support - browse and edit `ReJSON-RL` documents in a dedicated editor, create JSON keys from the New Key dialog, and filter the browser by JSON type. Requires a server with the RedisJSON module (bundled in Redis 8 core)
- **shell:** New **Analysis** tab - keyspace profiling with key counts by type, power-of-two size distribution, memory overview, TTL spread and the largest keys, in three modes (INFO-only / sampled / full scan) with live progress and cancel
- **key-browser:** Advanced filtering - substring, glob and regex patterns, several at once, with exclude and ignore-case per pattern and saveable filter presets
- **app:** Run in the background - closing the window hides RedisHub to the system tray instead of quitting, with Open/Quit from the tray menu (Windows, Linux)
- **updater:** Release notes are shown when an update is offered, and the settings dialog carries the runtime version
- **i18n:** Vietnamese language support

### 🐛 Fixes

- **cluster:** The key browser, key search and bulk delete only ever saw one master's keys on a Redis Cluster - a bare `SCAN` is routed to a single node and then reports it is done. All keyspace walks now fan out across every master
- **shell:** The JSON editor failed to start its language service in web mode, logging `Monaco initialization: error` and falling back to running it on the main thread
- **shell:** Keys with no expiry showed a TTL of `0s` instead of `—` in the largest-keys table
- **updater:** Automatic update checks could not be turned off
- **shell:** External links opened inside the app window instead of the system browser

### 🔧 Chores

- **deps:** Scorix runtime v0.25.0, Lyra 2.3.0, pnpm 11.22.0, Node 24
- **dev:** A FalkorDB box joins the local Redis stack, because `redis:8` carries no graph module

---

## [1.14.0]

### 🚀 Features

- **shell:** Redesign the key-detail view — a richer header (type badge, one-click copy, humanized TTL) and a live metadata strip showing length, memory footprint (`MEMORY USAGE`), and internal encoding (`OBJECT ENCODING`) (#89)
- **shell:** Add infinite-scroll loading to the collection value tables (Hash, List, Set, ZSet, Stream) for smoother browsing of large keys

### ♻️ Improvements & Refactors

- **ui:** Adopt the **Lyra** design system across the app for a more consistent, polished interface
- **shell:** Rework the Insert Row drawer and inline value editors
- **shell:** Refine the connection form layout
- **ui:** Always-visible row actions in value tables (previously revealed only on hover)

### 🔧 Chores

- **ui:** Use the official GitHub mark for the sidebar link

---

## [1.13.0]

### 🚀 Features

- **connection:** Add per-connection **Read-only Mode** — server-enforced blocking of every write command (detected from the live Redis `COMMAND` table, with a curated fallback), gated mutating UI actions, console feedback, and clear indicators, for safely exploring production data (#88)

### 🐛 Fixes

- **windows:** Fix the application GUI failing to launch/render on Windows

### ♻️ Improvements & Refactors

- **shell:** Consolidate the key-browser header's view actions (Key List, General, Console, Pub/Sub, Monitor, Slow Query) into a single **Views** menu to reduce clutter
- **deps:** Update Scorix runtime to v0.9.2

### 🔧 Chores

- **ui:** Add settings panel icon

---

## [1.12.0]

### 🚀 Features

- **shell:** Every open tab keeps its state while you switch between tabs (#87)
- **core:** Migrate to the Scorix native runtime (no-CGO WebView2) for a lighter, faster desktop app
- **ipc:** Move Go ↔ JS communication to the auto-injected `window.scorix` bridge

### 🐛 Fixes

- **windows:** Fix blurry UI on high-DPI / scaled displays by enabling Per-Monitor-V2 DPI awareness
- **keys:** Fix load-all-keys behavior and TTL formatting

### ♻️ Improvements & Refactors

- **shell:** Rework the data layer onto TanStack Query API hooks for more predictable state (#86)
- **core:** Migrate business logic to the new Scorix model layer (#84)
- **test:** Add Vitest setup and tests for the command engine

---

## [1.11.0]

### 🚀 Features

- **monitor:** Add real-time Redis MONITOR support with performance warnings (#71)
- **ui:** Add Compact Mode for higher density layout (#69)
- **command:** Upgrade Command Palette with smart suggestions, persistent history, and safety confirmations for dangerous commands (#81)
- **keys:** Add bulk delete keys by prefix (#74)
- **connection:** Add manual and auto-refresh controls for connection details (#76)
- **core:** Upgrade to Next.js 15 and Shadcn UI (#68)
- **docker:** Support multi-platform web docker builds (#73)

### 🐛 Fixes

- **editor:** Stabilize code editor behavior and focus
- **ui:** Fix crash in key creation dialog
- **ui:** Fix handling of empty keys in tree view

---

## [1.10.0]

### 🚀 Features

- **ui:** Add table view mode for keys (#32)
- **ui:** Add server info sidebar
- **pubsub:** Add Redis Pub/Sub support (#34)
- **core:** Auto-load keys on scroll
- **deps:** Update Scorix to v0.3.0 (system tray, single instance, background running)

### 🐛 Fixes

- **ui:** Fix overflow and scroll issues
- **connection:** Fix connection group update creating duplicate groups

---

## [1.9.0]

### 🚀 Features

- **proxy:** Support HTTP and SOCKS5 proxies for Redis connections
- **ui:** Enhanced tab management with pinning and bulk closing (Close All, Close Others)
- **web:** Full support for **Web Mode**, allowing RedisHub to run as a central web server
- **web:** Improved context menu and event handling for web performance
- **seo:** Optimized meta tags and social sharing in documentation site

### 🐛 Fixes

- **ssh:** Improved SSH tunnel stability and reconnection logic
- **ui:** Fixed event bubbling issues in web tab context menu
- **sentinel:** Support for separate Sentinel credentials and NAT address mapping

---

## [1.8.0]

### 🚀 Features

- **macos:** Add macOS support (#42)
- **ui:** Add tab-based interface (#36)

### ⚡ Performance

- **search:** Improve key search performance (#27)
- **tree:** Optimize tree for handling large number of keys (#27)

### 🐛 Fixes

- **group:** Fix incorrect key count in groups (#27)

---

## [1.7.0]

### 🚀 Features

- **connection:** Enhanced Sentinel support with separate Master/Sentinel credentials and grouping
- **connection:** Robust Cluster support with seed address import functionality
- **connection:** Implement Address Mapping (NAT Traversal) for reaching internal Docker/NAT nodes
- **connection:** Dynamic SSH Dialer support for discovery-based connections (Sentinel/Cluster)
- **updater:** Add silent update setting and rate limit for check-update
- **ui:** Add multi-tab validation indicators (error dots on tabs)
- **i18n:** Added support for new connection fields and better localizations
- **linux:** Support Linux release and AppImage artifacts

### 🐛 Fixes

- **connection:** Fix "expected string, received null" Zod validation error
- **ssh:** Fix SSH connection stability and `panic in queuedNewConn` by reusing SSH clients
- **docker:** Fix dev networking with `RDH_HOST_IP` for proper node announcement
- **updater:** Refactor updater to use provider pattern and improved setting management

### ♻️ Improvements & Refactors

- **refactor:** Decouple SSH tunneling from static port forwarding using custom `Dialer`
- **ui:** Improve connection form layout and alignment
- **scripts:** Update build and dev orchestration scripts

---

## [1.6.0]

### 🚀 Features

- **release:** Add release script and update environment configuration
- **connection:** Add SSL/TLS support
- **ssh:** Support using private key content instead of file path
- **connection:** Load key size and add connection form panel options
- **deps:** Update Scorix version

### 🐛 Fixes

- **select:** Prevent unselecting the currently selected option

### ♻️ Improvements & Refactors

- **config:** Increase default timeout to 60 seconds

---

## [1.5.0]

### 🚀 Features

- **ssh:** Support SSH tunnel connections (#19)
- **settings:** Update settings dialog UI (#21)
- **group:** Use context and API hooks for group management (#20)
- **connection:** Use context and API hooks for connection management
- **windows:** Upgrade Windows packer configuration (#22)
- **config:** Add connection timeout configuration

### 🐛 Fixes

- Fix bridge logic injection

### 📝 Documentation

- Use Git-based download links
- Add documentation site using Nextra (#18)

### ♻️ Improvements & Refactors

- Update CSS styles and coding conventions

### 🔧 Chores

- Bump Go dependencies

---

## [1.4.0]

### 🚀 Features

- **shell:** Add external links (GitHub, Bug Report, Documentation) to sidebar and settings dialog
- **core:** Update Scorix version and upgrade to Go 1.26.0 (#16)
- **build:** Add Windows Docker builder (#15)
- **build:** Add Linux build support (#14)

### 🛠 CI

- **workflows:** Add Windows release workflow (#17)
- **workflows:** Update action triggers

### 🐛 Fixes

- Resolve UI blocking issue

---

## [1.3.0]

### 🚀 Features

- **key-stream:** Add key creation and entry insertion for Redis Stream (#13)
- **ui:** Handle loading states in key detail and general UI (#11)
- **ui:** Upgrade slow query screen (#10)
- **console:** Handle dangerous commands in console (#7)
- **console:** Add theme support for console (#6)
- **core:** Remove elements from data structures (#8)
- **core:** Add delete confirmation provider (#9)

### 📝 Documentation

- Upgrade documentation (#12)

---

## [1.2.0]

### 🚀 Features

- **setting:** Automatic update check
- **core:** Add test connection feature
- **core:** Use UUIDv7 for better ordering and performance (#5)

### ♻️ Improvements & Refactors

- **refactor:** UI simplification (#4)
- **refactor:** Remove unused code (#3)

---

## [1.1.0]

### 🚀 Features

- **setting:** Save user settings
- **i18n:** Japanese language support
- **i18n:** Basic internationalization system
- **ui:** Show key count

### 📝 Documentation

- Add documentation website
