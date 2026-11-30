# keepass-go

A clean-room reimplementation of a KeePassXC-style password manager built with **Go + Wails v2** and a **Svelte 5 + TypeScript** frontend. Reads and writes native **KDBX 3.1 / 4.0 / 4.1** database files, keeping full interoperability with KeePassXC and KeePass 2.x.

![Main view](docs/screenshots/04-main-view.png)

## Features

- **KDBX compatibility**: open, create and save KDBX 3.1, 4.0 and 4.1 files with password, key file, or both (via [gokeepasslib](https://github.com/tobischo/gokeepasslib)). Atomic saves (temp file + rename), header regeneration on credential change.
- **Full entry/group management**: CRUD with history snapshots (respecting metadata limits), drag-style move, recycle bin (lazy creation, restore, empty), custom attributes, attachments (KDBX3 pool + KDBX4 inner header), custom icons, expiry with `is:expired` awareness.
- **TOTP**: reads all KeePassXC storage formats (`otpauth://` URIs, KeeOtp, legacy seed/settings, KeePass2 native custom data), RFC 6238 with SHA1/256/512 + Steam encoder, live countdown in the preview panel.
- **Search**: KeePassXC term syntax — free words, `user:`/`title:`/`url:`/`notes:`/`group:`/`tag:`/`attr:`, `is:expired`, `is:weak`, `has:totp`, `-term` exclusion, `+term` exact.
- **Password generator**: character classes (upper/lower/digits/braces/punctuation/quotes/dashes/math/logograms/extended ASCII), exclusions, look-alike removal, hex mode, EFF large wordlist passphrases (7,776 words) with separators and casing, live entropy/strength meter.
- **Auto-Type**: full KeePassXC sequence parser (`{USERNAME}`, `{TAB}`, `{DELAY x}`, modifiers `^ % + ~`, unknown-token passthrough) **plus real keystroke injection** — xdotool on Linux (X11/XWayland) and Win32 SendInput on Windows (no cgo); trigger with `Ctrl+Shift+T` or the context menu, resolved sequence = entry override → innermost group default → KeePassXC default.
- **CSV import/export** (KeePassXC-compatible columns): export every entry incl. TOTP as `otpauth://` URIs; import with a column-mapping dialog and auto-detected headers (KeePassXC/KeePass1/Bitwarden-style).
- **Duplicate entry** (Ctrl+D) copies attachments, TOTP and history with a fresh UUID, and groups move via drag & drop in the tree.
- **UI**: faithful KeePassXC layout — menu bar, toolbar with database tabs, group tree, sortable entry table, preview panel with TOTP, context menus, keyboard shortcuts (Ctrl+N/O/S/F/B/L/Q, Del, Enter, arrows, F1), native file/message dialogs, toasts. Light/dark/auto themes (KDE Breeze palette).
- **i18n**: complete English and Spanish interfaces (243 keys), switchable live.
- **Security**: clipboard auto-clear (configurable), lock-on-idle, hide-passwords mode, settings persisted under the user config dir.

| Entry editor | Icon picker |
|---|---|
| ![Entry editor](docs/screenshots/05-entry-editor.png) | ![Icons](docs/screenshots/07-icon-picker.png) |

| Password generator | Dark theme |
|---|---|
| ![Generator](docs/screenshots/08-generator.png) | ![Dark](docs/screenshots/11-dark-theme.png) |

### Session & database management

- **Lock databases (Ctrl+L)**: closes every session server-side (master keys and decrypted content wiped from memory), then offers re-unlock; also fires automatically after a configurable idle timeout.
- **Quit (Ctrl+Q)**: auto-saves dirty databases and remembers the last opened file if the corresponding settings are on.
- **Database Settings**: edit database name/description, enable/disable the recycle bin, history limits — plus the KDF security tab (Argon2 iterations/memory/parallelism, AES rounds) with a **transform-time benchmark** that calibrates the KDF to a target unlock time, KeePassXC-style. The same calibration is offered in the new-database wizard.
- **Entry history**: browse, **restore to any snapshot** and delete individual versions from the entry editor's History tab.
- **Custom icons**: upload PNG/JPG icons (≤ 512 KiB) from the entry editor's Icon tab; they round-trip through the KDBX file.

### Reports (KeePassXC-style)

| Health Check | HIBP |
|---|---|
| ![Health Check](docs/screenshots/12-reports-health.png) | ![Reports dark](docs/screenshots/13-reports-dark.png) |

- **Health Check**: flags weak (< 65 bits entropy), short (< 12 chars), reused, old (> 2 years unchanged) and title/username-similar passwords, sorted by severity.
- **Have I Been Pwned?**: checks every password against a local HIBP "Pwned Passwords" SHA-1 list (`.txt`, optional `HASH:COUNT` format). Fully offline — only SHA-1 digests are compared, passwords never leave the machine.
- **Statistics**: entries, unique passwords, TOTP/attachments/URL coverage, expiry outlook, average/min/max entropy, average password age, group count.

## Development

Requirements: Go 1.27.3 (pinned in `go.mod`; GOTOOLCHAIN downloads it automatically), Node.js 20+, Wails CLI v2, GTK3 + WebKit2GTK dev packages (Linux).

```bash
wails doctor   # check dependencies
wails dev      # live-reload development
wails build    # production build
go test ./...  # backend tests (KDBX roundtrips, TOTP, search, generator, autotype)
```

### Offline builds (vendored dependencies)

All Go dependencies are vendored in `vendor/`, so the backend compiles with no network access — only the Go toolchain and (for the frontend) the prebuilt `frontend/dist` are needed:

```bash
# backend only, fully offline (both the app and its tests):
GOPROXY=off go build ./...
GOPROXY=off go test ./...

# full app offline, using the prebuilt frontend assets (no npm required):
#   Linux:   tags webkit2_41,production + CGO (needs WebKit dev libs)
#   Windows: CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags="-H windowsgui" .
GOPROXY=off CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w -H windowsgui" -o keepass-go.exe .

# offline frontend rebuild too: node_modules/ ships in the release archive
cd frontend && npm run build   # then rebuild the backend to embed it
```

After changing dependencies: `go mod tidy && go mod vendor`.

Regenerate the i18n tables and TS bindings after editing `i18n.go`:

```bash
python3 scripts/gen_i18n.py
wails generate module
```

### Visual UI testing

The frontend ships a mock of the Go bindings (`frontend/mock/App.js`) so the whole UI can be driven in a plain browser:

```bash
cd frontend && npm run build && npx vite preview
```

## Architecture

```
main.go, app.go, api.go, i18n.go    Wails bindings, settings, EN/ES translations
internal/db/                        KDBX sessions: manager, entries, groups, totp,
                                    search, generator, attachments, dto, util (+tests)
internal/autotype/                  Auto-Type sequence parser (+tests)
frontend/src/                       Svelte 5 UI (stores, 20 components, i18n, icons)
```

## Status & roadmap

- [x] Core: KDBX 3.1/4 open-create-save, key files, atomic writes, KDF calibration
- [x] Entries/groups: CRUD, history (browse/restore/delete), recycle bin, attachments, custom icons (incl. upload), TOTP
- [x] Search, generator, settings, i18n EN/ES, light/dark themes
- [x] Reports: Health Check, HIBP (offline SHA-1 lists), Statistics
- [x] Lock databases / idle lock / quit flows with auto-save and last-file memory
- [x] Auto-Type: parser + real injection (xdotool / Win32 SendInput), Ctrl+Shift+T
- [x] CSV import/export (KeePassXC-compatible, mapping dialog, TOTP roundtrip)
- [x] Duplicate entry with attachments/TOTP/history; group drag & drop
- [ ] Browser integration (keepassxc-browser protocol) — not implemented
- [ ] YubiKey challenge-response, KeeShare, Secret Service (D-Bus), merge/sync

## License

MIT — see [LICENSE](LICENSE).

## Disclaimer

This project is not affiliated with, endorsed by, or connected to the KeePassXC team. "KeePassXC" is a trademark of its owners. This is an independent, clean-room implementation that interoperates with the open KDBX file format. KDBX handling is powered by gokeepasslib (MIT).
