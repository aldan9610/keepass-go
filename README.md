# keepass-go

A clean-room reimplementation of a KeePassXC-style password manager, built with **Go + Wails v2** and a **Svelte 5 + TypeScript** frontend. Reads and writes native **KDBX 3.1 and KDBX 4** database files.

> **Status:** early development. See the roadmap below.

## Motivation

KeePassXC is an excellent open-source password manager. This project explores what a modern, Go-based desktop password manager with the same look & feel and full file compatibility would look like: one binary, a web-tech UI powered by Wails, and the battle-tested KDBX format.

## Features (roadmap)

- [x] Project scaffold (Wails v2 + Svelte 5 + TS)
- [ ] Open / create / save KDBX 3.1 and KDBX 4 databases
- [ ] Group tree, entry table, entry preview panel
- [ ] Entry / group CRUD, recycle bin, history, attachments, TOTP
- [ ] Password generator (passwords & passphrases)
- [ ] Search with term syntax (field:, is:expired, has:totp, …)
- [ ] Auto-Type (best effort)
- [ ] Browser integration (best effort)
- [ ] ES / EN interface

## Development

Requirements: Go 1.23+, Node.js 20+, and the [Wails CLI](https://wails.io):

```bash
wails doctor
wails dev
```

Build a production binary:

```bash
wails build
```

## License

MIT — see [LICENSE](LICENSE).

## Disclaimer

This project is not affiliated with, endorsed by, or connected to the KeePassXC team. "KeePassXC" is a trademark of its owners. This is an independent, clean-room implementation that interoperates with the open KDBX file format.
