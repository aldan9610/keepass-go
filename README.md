# keepass-go

A clean-room reimplementation of a KeePassXC-style password manager built with **Go + Wails v2** and a **Svelte 5 + TypeScript** frontend. Reads and writes native **KDBX 3.1 / 4.0 / 4.1** database files, keeping full interoperability with KeePassXC and KeePass 2.x.

![Main view](docs/screenshots/04-main-view.png)

## Features

- **KDBX compatibility**: open, create and save KDBX 3.1, 4.0 and 4.1 files with password, key file, or both (via [gokeepasslib](https://github.com/tobischo/gokeepasslib)). Atomic saves (temp file + rename), header regeneration on credential change.
- **Full entry/group management**: CRUD with history snapshots (respecting metadata limits), drag-style move, recycle bin (lazy creation, restore, empty), custom attributes, attachments (KDBX3 pool + KDBX4 inner header), custom icons, expiry with `is:expired` awareness.
- **TOTP**: reads all KeePassXC storage formats (`otpauth://` URIs, KeeOtp, legacy seed/settings, KeePass2 native custom data), RFC 6238 with SHA1/256/512 + Steam encoder, live countdown in the preview panel.
- **Search**: KeePassXC term syntax — free words, `user:`/`title:`/`url:`/`notes:`/`group:`/`tag:`/`attr:`, `is:expired`, `is:weak`, `has:totp`, `-term` exclusion, `+term` exact.
- **Password generator**: character classes (upper/lower/digits/braces/punctuation/quotes/dashes/math/logograms/extended ASCII), exclusions, look-alike removal, hex mode, EFF large wordlist passphrases (7,776 words) with separators and casing, live entropy/strength meter.
- **Auto-Type**: full KeePassXC sequence parser (`{USERNAME}`, `{TAB}`, `{DELAY x}`, modifiers `^ % + ~`, unknown-token passthrough) with a testable action model; OS keystroke injection is a no-op stub on platforms without support.
- **UI**: faithful KeePassXC layout — menu bar, toolbar with database tabs, group tree, sortable entry table, preview panel with TOTP, context menus, keyboard shortcuts (Ctrl+N/O/S/F/B/L, Del, Enter, arrows, F1), native file/message dialogs, toasts.
- **i18n**: complete English and Spanish interfaces (218 keys), switchable live.
- **Security**: clipboard auto-clear (configurable), hide-passwords mode, settings persisted under the user config dir.

| Entry editor | Icon picker |
|---|---|
| ![Entry editor](docs/screenshots/05-entry-editor.png) | ![Icons](docs/screenshots/07-icon-picker.png) |

| Password generator | Spanish UI |
|---|---|
| ![Generator](docs/screenshots/08-generator.png) | ![Spanish](docs/screenshots/10-spanish.png) |

## Development

Requirements: Go 1.23+, Node.js 20+, Wails CLI v2, GTK3 + WebKit2GTK dev packages (Linux).

```bash
wails doctor   # check dependencies
wails dev      # live-reload development
wails build    # production build
go test ./...  # backend tests (KDBX roundtrips, TOTP, search, generator, autotype)
```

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

- [x] Core: KDBX 3.1/4 open-create-save, key files, atomic writes
- [x] Entries/groups: CRUD, history, recycle bin, attachments, icons, TOTP
- [x] Search, generator, settings, i18n EN/ES
- [x] Auto-Type sequence parser (execution needs per-platform backends)
- [ ] Browser integration (keepassxc-browser protocol) — not implemented
- [ ] YubiKey challenge-response, KeeShare, Secret Service (D-Bus)

## License

MIT — see [LICENSE](LICENSE).

## Disclaimer

This project is not affiliated with, endorsed by, or connected to the KeePassXC team. "KeePassXC" is a trademark of its owners. This is an independent, clean-room implementation that interoperates with the open KDBX file format. KDBX handling is powered by gokeepasslib (MIT).
