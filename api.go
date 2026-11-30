package main

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"keepass-go/internal/autotype"
	"keepass-go/internal/db"
)

// ---------- database lifecycle ----------

// OpenDatabaseResult is returned by OpenDatabase.
type OpenDatabaseResult struct {
	OK      bool       `json:"ok"`
	Error   string     `json:"error,omitempty"`
	Session string     `json:"session,omitempty"`
	Info    *db.DBInfo `json:"info,omitempty"`
	Tree    *db.GroupNode `json:"tree,omitempty"`
}

// OpenDatabase opens a KDBX file with credentials.
func (a *App) OpenDatabase(path, password, keyFile string) OpenDatabaseResult {
	s, err := a.manager.Open(path, password, keyFile)
	if err != nil {
		// map common errors to friendly, KeePassXC-style messages
		msg := err.Error()
		if strings.Contains(msg, "cannot decode database") {
			msg = a.t("wrongCredentialsOrFile")
		}
		return OpenDatabaseResult{OK: false, Error: msg}
	}
	return OpenDatabaseResult{
		OK:      true,
		Session: s.ID,
		Info:    a.infoOf(s),
		Tree:    s.Tree(),
	}
}

// CreateDatabaseResult is returned by CreateDatabase.
type CreateDatabaseResult struct {
	OK      bool       `json:"ok"`
	Error   string     `json:"error,omitempty"`
	Session string     `json:"session,omitempty"`
	Info    *db.DBInfo `json:"info,omitempty"`
	Tree    *db.GroupNode `json:"tree,omitempty"`
}

// CreateDatabase creates a new database file.
func (a *App) CreateDatabase(path, password, keyFile string, version int, name, description string) CreateDatabaseResult {
	s, err := a.manager.Create(path, password, keyFile, version, name, description)
	if err != nil {
		return CreateDatabaseResult{OK: false, Error: err.Error()}
	}
	return CreateDatabaseResult{
		OK:      true,
		Session: s.ID,
		Info:    a.infoOf(s),
		Tree:    s.Tree(),
	}
}

// CreateDatabaseWithKdf creates a database with calibrated KDF parameters
// (wizard transform-time slider).
func (a *App) CreateDatabaseWithKdf(path, password, keyFile string, version int, name, description string, iterations float64, memoryKB float64, parallelism float64) CreateDatabaseResult {
	s, err := a.manager.CreateWithKdf(path, password, keyFile, version, name, description,
		uint64(iterations), uint64(memoryKB), uint32(parallelism))
	if err != nil {
		return CreateDatabaseResult{OK: false, Error: err.Error()}
	}
	return CreateDatabaseResult{
		OK:      true,
		Session: s.ID,
		Info:    a.infoOf(s),
		Tree:    s.Tree(),
	}
}

// CalibrateKdf returns the Argon2 iteration count whose derivation time is
// closest to targetMs on this machine.
func (a *App) CalibrateKdf(targetMs float64, memoryMiB float64, parallelism float64) map[string]interface{} {
	if targetMs < 50 || targetMs > 5000 {
		return fail("target time must be between 50 and 5000 ms")
	}
	if memoryMiB < 1 || memoryMiB > 2048 {
		return fail("memory must be between 1 and 2048 MiB")
	}
	if parallelism < 1 || parallelism > 8 {
		return fail("parallelism must be between 1 and 8")
	}
	iters := db.CalibrateArgon2(int(targetMs), uint32(memoryMiB), uint32(parallelism))
	return map[string]interface{}{
		"ok":         true,
		"iterations": iters,
		"memoryKB":   uint64(memoryMiB) * 1024,
		"parallelism": uint32(parallelism),
	}
}

// SaveDatabase persists a session, optionally regenerating the header
// (fresh master seed, like KeePassXC's "reencrypt" on credential change).
func (a *App) SaveDatabase(sessionID string) map[string]interface{} {
	s := a.manager.Get(sessionID)
	if s == nil {
		return map[string]interface{}{"ok": false, "error": a.t("unknownDatabase")}
	}
	if err := s.Save(); err != nil {
		return map[string]interface{}{"ok": false, "error": err.Error()}
	}
	s.Dirty = false
	return map[string]interface{}{"ok": true}
}

// SaveDatabaseAs saves under a new path.
func (a *App) SaveDatabaseAs(sessionID, path string) map[string]interface{} {
	s := a.manager.Get(sessionID)
	if s == nil {
		return map[string]interface{}{"ok": false, "error": a.t("unknownDatabase")}
	}
	if err := s.SaveAs(path); err != nil {
		return map[string]interface{}{"ok": false, "error": err.Error()}
	}
	s.Dirty = false
	return map[string]interface{}{"ok": true, "info": a.infoOf(s)}
}

// CloseDatabase closes a tab (frontend confirms unsaved changes first).
func (a *App) CloseDatabase(sessionID string) map[string]interface{} {
	if err := a.manager.Close(sessionID); err != nil {
		return map[string]interface{}{"ok": false, "error": err.Error()}
	}
	return map[string]interface{}{"ok": true}
}

// DatabaseInfo returns tab/title info for a session.
func (a *App) DatabaseInfo(sessionID string) *db.DBInfo {
	s := a.manager.Get(sessionID)
	if s == nil {
		return nil
	}
	return a.infoOf(s)
}

// ListDatabases returns the info of every open tab.
func (a *App) ListDatabases() []*db.DBInfo {
	var out []*db.DBInfo
	for _, id := range a.manager.List() {
		if s := a.manager.Get(id); s != nil {
			out = append(out, a.infoOf(s))
		}
	}
	return out
}

func (a *App) infoOf(s *db.Session) *db.DBInfo {
	return &db.DBInfo{
		ID:          s.ID,
		FileName:    s.FileName(),
		Path:        s.Path,
		Version:     s.Version(),
		Name:        s.DB.Content.Meta.DatabaseName,
		Description: s.DB.Content.Meta.DatabaseDescription,
		Dirty:       s.Dirty,
		RecycleBinEnabled: s.DB.Content.Meta.RecycleBinEnabled.Bool,
	}
}

// ChangeDatabaseCredentials updates master password / key file before save.
func (a *App) ChangeDatabaseCredentials(sessionID, password, keyFile string) map[string]interface{} {
	s := a.manager.Get(sessionID)
	if s == nil {
		return fail(a.t("unknownDatabase"))
	}
	if err := s.ChangeCredentials(password, keyFile); err != nil {
		return map[string]interface{}{"ok": false, "error": err.Error()}
	}
	return map[string]interface{}{"ok": true}
}

// UpdateDatabaseSettings applies database metadata (name, description,
// recycle bin, history limits) — the Database Settings dialog.
func (a *App) UpdateDatabaseSettings(sessionID string, in db.DatabaseSettingsInput) map[string]interface{} {
	s := a.manager.Get(sessionID)
	if s == nil {
		return fail(a.t("unknownDatabase"))
	}
	if err := s.UpdateDatabaseSettings(in); err != nil {
		return map[string]interface{}{"ok": false, "error": err.Error()}
	}
	return map[string]interface{}{"ok": true, "info": a.infoOf(s)}
}

// GetKdfInfo returns the KDF parameters of an open session.
func (a *App) GetKdfInfo(sessionID string) map[string]interface{} {
	s := a.manager.Get(sessionID)
	if s == nil {
		return fail(a.t("unknownDatabase"))
	}
	info := s.GetKdfInfo()
	return map[string]interface{}{
		"ok": true, "algorithm": info.Algorithm,
		"iterations": info.Iterations, "memoryKB": info.MemoryKB,
		"parallelism": info.Parallelism,
	}
}

// SetKdfParams updates the KDF parameters of an open session.
func (a *App) SetKdfParams(sessionID string, iterations float64, memoryKB float64, parallelism float64) map[string]interface{} {
	s := a.manager.Get(sessionID)
	if s == nil {
		return fail(a.t("unknownDatabase"))
	}
	if err := s.SetKdf(uint64(iterations), uint64(memoryKB), uint32(parallelism)); err != nil {
		return map[string]interface{}{"ok": false, "error": err.Error()}
	}
	return map[string]interface{}{"ok": true}
}

// ---------- reports (health check / HIBP / statistics) ----------

// GetHealthCheck analyses password health (weak, reused, old, similar...).
func (a *App) GetHealthCheck(sessionID string) map[string]interface{} {
	s := a.manager.Get(sessionID)
	if s == nil {
		return fail(a.t("unknownDatabase"))
	}
	rep, err := s.HealthCheck()
	if err != nil {
		return fail(err.Error())
	}
	return map[string]interface{}{"ok": true, "report": rep}
}

// CheckHIBP checks every password against a local HIBP "Pwned Passwords"
// SHA-1 list (.txt). The check is entirely offline: passwords never leave
// the machine, only their SHA-1 digests are compared.
func (a *App) CheckHIBP(sessionID, listPath string) map[string]interface{} {
	s := a.manager.Get(sessionID)
	if s == nil {
		return fail(a.t("unknownDatabase"))
	}
	data, err := os.ReadFile(listPath)
	if err != nil {
		return fail(a.t("hibpCannotRead"))
	}
	hashes := db.ParseHIBPSha1List(data)
	if len(hashes) == 0 {
		return fail(a.t("hibpEmptyList"))
	}
	rep, err := s.CheckHIBP(hashes)
	if err != nil {
		return fail(err.Error())
	}
	return map[string]interface{}{"ok": true, "report": rep, "hashes": len(hashes)}
}

// GetStatistics returns database-wide statistics for the Reports dialog.
func (a *App) GetStatistics(sessionID string) map[string]interface{} {
	s := a.manager.Get(sessionID)
	if s == nil {
		return fail(a.t("unknownDatabase"))
	}
	rep, err := s.Statistics()
	if err != nil {
		return fail(err.Error())
	}
	return map[string]interface{}{"ok": true, "report": rep}
}

// RestoreHistoryItem restores an old snapshot of an entry (flat index).
func (a *App) RestoreHistoryItem(sessionID, entryID string, index int) map[string]interface{} {
	s := a.manager.Get(sessionID)
	if s == nil {
		return fail(a.t("unknownDatabase"))
	}
	if err := s.RestoreHistoryItem(entryID, index); err != nil {
		return map[string]interface{}{"ok": false, "error": err.Error()}
	}
	return map[string]interface{}{"ok": true}
}

// DeleteHistoryItem removes one snapshot from an entry's history.
func (a *App) DeleteHistoryItem(sessionID, entryID string, index int) map[string]interface{} {
	s := a.manager.Get(sessionID)
	if s == nil {
		return fail(a.t("unknownDatabase"))
	}
	if err := s.DeleteHistoryItem(entryID, index); err != nil {
		return map[string]interface{}{"ok": false, "error": err.Error()}
	}
	return map[string]interface{}{"ok": true}
}

// LockDatabase closes the session, dropping the master key and decrypted
// content from memory. The path is returned so the UI can offer re-unlock;
// the password is never sent back to the frontend.
func (a *App) LockDatabase(sessionID string) map[string]interface{} {
	s := a.manager.Get(sessionID)
	if s == nil {
		return map[string]interface{}{"ok": false, "error": a.t("unknownDatabase")}
	}
	path, dirty := s.Path, s.Dirty
	_ = a.manager.Close(sessionID)
	return map[string]interface{}{
		"ok": true, "path": path, "dirty": dirty,
	}
}

// LockAll closes every open session (Lock databases / Ctrl+L, idle timeout).
// Returns the list of locked paths, with a "dirty" flag per path, so the UI
// can offer re-unlock. Unsaved changes stay on disk only if autoSave ran.
func (a *App) LockAll() map[string]interface{} {
	if a.settings.AutoSaveOnExit || a.settings.AutoSaveOnLock {
		a.saveAllDirty()
	}
	type locked struct {
		Path  string `json:"path"`
		Dirty bool   `json:"dirty"`
	}
	var out []locked
	for _, id := range a.manager.List() {
		s := a.manager.Get(id)
		if s == nil {
			continue
		}
		out = append(out, locked{Path: s.Path, Dirty: s.Dirty})
		_ = a.manager.Close(id)
	}
	return map[string]interface{}{"ok": true, "locked": out}
}

// Quit terminates the application (menu Quit / Ctrl+Q). Auto-save and
// last-file bookkeeping happen here so they also apply to a window close.
func (a *App) Quit() map[string]interface{} {
	if a.settings.AutoSaveOnExit {
		a.saveAllDirty()
	}
	a.rememberLastFile()
	if a.ctx != nil {
		wruntime.Quit(a.ctx)
	}
	return map[string]interface{}{"ok": true}
}

func (a *App) saveAllDirty() {
	for _, id := range a.manager.List() {
		s := a.manager.Get(id)
		if s != nil && s.Dirty {
			if err := s.Save(); err == nil {
				s.Dirty = false
			}
		}
	}
}

// rememberLastFile stores the active database path (or none) for
// "reopen last database on start".
func (a *App) rememberLastFile() {
	ids := a.manager.List()
	if a.settings.RememberLastFile && len(ids) > 0 {
		if s := a.manager.Get(ids[len(ids)-1]); s != nil {
			a.settings.LastFile = s.Path
		}
	} else if !a.settings.RememberLastFile {
		a.settings.LastFile = ""
	}
	a.saveSettings()
}

// ---------- groups ----------

// GetTree returns the group tree of a session.
func (a *App) GetTree(sessionID string) *db.GroupNode {
	s := a.manager.Get(sessionID)
	if s == nil {
		return nil
	}
	return s.Tree()
}

// GetEntries returns the entry rows of a group.
func (a *App) GetEntries(sessionID, groupID string) []db.EntryRow {
	s := a.manager.Get(sessionID)
	if s == nil {
		return nil
	}
	rows, err := s.Entries(groupID)
	if err != nil {
		return nil
	}
	return rows
}

// CreateGroup / UpdateGroup / DeleteGroup / MoveGroup / SortGroup / EmptyRecycleBin

func (a *App) CreateGroup(sessionID, parentID string, in db.GroupInput) map[string]interface{} {
	s := a.manager.Get(sessionID)
	if s == nil {
		return fail(a.t("unknownDatabase"))
	}
	node, err := s.CreateGroup(parentID, in)
	if err != nil {
		return fail(err.Error())
	}
	return map[string]interface{}{"ok": true, "group": node}
}

func (a *App) UpdateGroup(sessionID, groupID string, in db.GroupInput) map[string]interface{} {
	s := a.manager.Get(sessionID)
	if s == nil {
		return fail(a.t("unknownDatabase"))
	}
	node, err := s.UpdateGroup(groupID, in)
	if err != nil {
		return fail(err.Error())
	}
	return map[string]interface{}{"ok": true, "group": node}
}

func (a *App) DeleteGroup(sessionID, groupID string, force bool) map[string]interface{} {
	s := a.manager.Get(sessionID)
	if s == nil {
		return fail(a.t("unknownDatabase"))
	}
	if err := s.DeleteGroup(groupID, force); err != nil {
		return fail(err.Error())
	}
	return map[string]interface{}{"ok": true}
}

func (a *App) MoveGroup(sessionID, groupID, destGroupID string) map[string]interface{} {
	s := a.manager.Get(sessionID)
	if s == nil {
		return fail(a.t("unknownDatabase"))
	}
	if err := s.MoveGroup(groupID, destGroupID); err != nil {
		return fail(err.Error())
	}
	return map[string]interface{}{"ok": true}
}

func (a *App) SortGroup(sessionID, groupID string, descending bool) map[string]interface{} {
	s := a.manager.Get(sessionID)
	if s == nil {
		return fail(a.t("unknownDatabase"))
	}
	if err := s.SortGroup(groupID, descending); err != nil {
		return fail(err.Error())
	}
	return map[string]interface{}{"ok": true}
}

func (a *App) EmptyRecycleBin(sessionID string) map[string]interface{} {
	s := a.manager.Get(sessionID)
	if s == nil {
		return fail(a.t("unknownDatabase"))
	}
	if err := s.EmptyRecycleBin(); err != nil {
		return fail(err.Error())
	}
	return map[string]interface{}{"ok": true}
}

// ---------- entries ----------

func (a *App) GetEntryDetail(sessionID, entryID string) *db.EntryDetail {
	s := a.manager.Get(sessionID)
	if s == nil {
		return nil
	}
	d, err := s.EntryDetail(entryID)
	if err != nil {
		return nil
	}
	return d
}

func (a *App) CreateEntry(sessionID, groupID string, in db.EntryInput) map[string]interface{} {
	s := a.manager.Get(sessionID)
	if s == nil {
		return fail(a.t("unknownDatabase"))
	}
	d, err := s.CreateEntry(groupID, in)
	if err != nil {
		return fail(err.Error())
	}
	return map[string]interface{}{"ok": true, "entry": d}
}

func (a *App) UpdateEntry(sessionID, entryID string, in db.EntryInput) map[string]interface{} {
	s := a.manager.Get(sessionID)
	if s == nil {
		return fail(a.t("unknownDatabase"))
	}
	d, err := s.UpdateEntry(entryID, in)
	if err != nil {
		return fail(err.Error())
	}
	return map[string]interface{}{"ok": true, "entry": d}
}

// DeleteEntry moves to recycle bin unless force.
func (a *App) DeleteEntry(sessionID, entryID string, force bool) map[string]interface{} {
	s := a.manager.Get(sessionID)
	if s == nil {
		return fail(a.t("unknownDatabase"))
	}
	if err := s.DeleteEntry(entryID, force); err != nil {
		return fail(err.Error())
	}
	return map[string]interface{}{"ok": true}
}

func (a *App) RestoreEntry(sessionID, entryID string) map[string]interface{} {
	s := a.manager.Get(sessionID)
	if s == nil {
		return fail(a.t("unknownDatabase"))
	}
	if err := s.RestoreEntry(entryID); err != nil {
		return fail(err.Error())
	}
	return map[string]interface{}{"ok": true}
}

func (a *App) MoveEntry(sessionID, entryID, destGroupID string) map[string]interface{} {
	s := a.manager.Get(sessionID)
	if s == nil {
		return fail(a.t("unknownDatabase"))
	}
	if err := s.MoveEntry(entryID, destGroupID); err != nil {
		return fail(err.Error())
	}
	return map[string]interface{}{"ok": true}
}

func (a *App) GetHistory(sessionID, entryID string) []db.HistoryItem {
	s := a.manager.Get(sessionID)
	if s == nil {
		return nil
	}
	h, err := s.History(entryID)
	if err != nil {
		return nil
	}
	return h
}

// ---------- search ----------

func (a *App) Search(sessionID, query, limitGroupID string) []db.EntryRow {
	s := a.manager.Get(sessionID)
	if s == nil {
		return nil
	}
	rows, err := s.Search(query, limitGroupID)
	if err != nil {
		return nil
	}
	return rows
}

func (a *App) AllTags(sessionID string) []string {
	s := a.manager.Get(sessionID)
	if s == nil {
		return nil
	}
	return s.AllTags()
}

// ---------- TOTP ----------

// TotpResult carries the code plus seconds until it rotates.
type TotpResult struct {
	Code    string `json:"code"`
	Seconds int    `json:"seconds"`
	Error   string `json:"error,omitempty"`
}

func (a *App) GetTOTP(sessionID, entryID string) TotpResult {
	s := a.manager.Get(sessionID)
	if s == nil {
		return TotpResult{Error: a.t("unknownDatabase")}
	}
	code, secs, err := s.GetTOTP(entryID)
	if err != nil {
		return TotpResult{Error: err.Error()}
	}
	return TotpResult{Code: code, Seconds: secs}
}

func (a *App) SetTOTP(sessionID, entryID string, cfg db.TotpConfig) map[string]interface{} {
	s := a.manager.Get(sessionID)
	if s == nil {
		return fail(a.t("unknownDatabase"))
	}
	if err := s.SetTOTP(entryID, cfg); err != nil {
		return fail(err.Error())
	}
	return map[string]interface{}{"ok": true}
}

func (a *App) RemoveTOTP(sessionID, entryID string) map[string]interface{} {
	s := a.manager.Get(sessionID)
	if s == nil {
		return fail(a.t("unknownDatabase"))
	}
	if err := s.RemoveTOTP(entryID); err != nil {
		return fail(err.Error())
	}
	return map[string]interface{}{"ok": true}
}

// ---------- attachments ----------

// AddAttachment receives base64 data from the frontend.
func (a *App) AddAttachment(sessionID, entryID, name, dataB64 string) map[string]interface{} {
	s := a.manager.Get(sessionID)
	if s == nil {
		return fail(a.t("unknownDatabase"))
	}
	data, err := base64.StdEncoding.DecodeString(dataB64)
	if err != nil {
		return fail("invalid base64 data")
	}
	if err := s.AddAttachment(entryID, name, data); err != nil {
		return fail(err.Error())
	}
	return map[string]interface{}{"ok": true}
}

// AddAttachmentFromFile reads a local file and attaches it (native-file flow).
func (a *App) AddAttachmentFromFile(sessionID, entryID, path string) map[string]interface{} {
	s := a.manager.Get(sessionID)
	if s == nil {
		return fail(a.t("unknownDatabase"))
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return fail(err.Error())
	}
	name := filepath.Base(path)
	if err := s.AddAttachment(entryID, name, data); err != nil {
		return fail(err.Error())
	}
	return map[string]interface{}{"ok": true, "name": name, "size": len(data)}
}

// GetAttachment returns base64 content for download/preview.
func (a *App) GetAttachment(sessionID, entryID string, refID int) map[string]interface{} {
	s := a.manager.Get(sessionID)
	if s == nil {
		return fail(a.t("unknownDatabase"))
	}
	data, err := s.GetAttachment(entryID, refID)
	if err != nil {
		return fail(err.Error())
	}
	return map[string]interface{}{"ok": true, "data": base64.StdEncoding.EncodeToString(data), "size": len(data)}
}

func (a *App) DeleteAttachment(sessionID, entryID string, refID int) map[string]interface{} {
	s := a.manager.Get(sessionID)
	if s == nil {
		return fail(a.t("unknownDatabase"))
	}
	if err := s.DeleteAttachment(entryID, refID); err != nil {
		return fail(err.Error())
	}
	return map[string]interface{}{"ok": true}
}

// SaveAttachmentAs saves an attachment to disk (base64 -> file).
func (a *App) SaveAttachmentAs(sessionID, entryID string, refID int, destPath string) map[string]interface{} {
	s := a.manager.Get(sessionID)
	if s == nil {
		return fail(a.t("unknownDatabase"))
	}
	data, err := s.GetAttachment(entryID, refID)
	if err != nil {
		return fail(err.Error())
	}
	if err := writeFileAtomically(destPath, data); err != nil {
		return fail(err.Error())
	}
	return map[string]interface{}{"ok": true}
}

// ---------- custom icons ----------

func (a *App) GetCustomIcons(sessionID string) []db.CustomIcon {
	s := a.manager.Get(sessionID)
	if s == nil {
		return nil
	}
	return s.CustomIcons()
}

func (a *App) AddCustomIcon(sessionID, name, dataB64 string) map[string]interface{} {
	s := a.manager.Get(sessionID)
	if s == nil {
		return fail(a.t("unknownDatabase"))
	}
	data, err := base64.StdEncoding.DecodeString(dataB64)
	if err != nil {
		return fail("invalid base64 data")
	}
	u, err := s.AddCustomIcon(data, name)
	if err != nil {
		return fail(err.Error())
	}
	return map[string]interface{}{"ok": true, "uuid": u}
}

// AddCustomIconFromFile reads an image file and adds it as custom icon.
func (a *App) AddCustomIconFromFile(sessionID, path string) map[string]interface{} {
	s := a.manager.Get(sessionID)
	if s == nil {
		return fail(a.t("unknownDatabase"))
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return fail(err.Error())
	}
	if len(data) > 512*1024 {
		return fail("icon file too large (max 512 KiB)")
	}
	u, err := s.AddCustomIcon(data, filepath.Base(path))
	if err != nil {
		return fail(err.Error())
	}
	return map[string]interface{}{"ok": true, "uuid": u, "name": filepath.Base(path)}
}

// ---------- password generator ----------

// GeneratorResult carries a generated value and its entropy.
type GeneratorResult struct {
	Value   string `json:"value"`
	Entropy int    `json:"entropy"`
	Strength string `json:"strength"`
	Error   string `json:"error,omitempty"`
}

func (a *App) GeneratePassword(cfg db.GeneratorConfig) GeneratorResult {
	v, err := db.Generate(cfg)
	if err != nil {
		return GeneratorResult{Error: err.Error()}
	}
	bits := db.Entropy(cfg)
	return GeneratorResult{Value: v, Entropy: bits, Strength: db.StrengthLabel(bits)}
}

// EstimateEntropy exposes entropy for the entry form's strength meter.
func (a *App) EstimateEntropy(password string) int {
	return db.EstimateEntropyBits(password)
}

// ---------- clipboard ----------

// CopyToClipboard copies text and schedules a clear after clearSeconds
// (0 = never; KeePassXC default is 10s but the user configures it).
func (a *App) CopyToClipboard(text string, clearSeconds int) map[string]interface{} {
	if a.clipboard != nil {
		if err := a.clipboard.SetText(a.ctx, text); err != nil {
			return fail(err.Error())
		}
	}
	if clearSeconds > 0 {
		a.scheduleClipboardClear(time.Duration(clearSeconds) * time.Second)
	}
	return map[string]interface{}{"ok": true}
}

// ---------- file dialogs (database, key files, attachments) ----------

// OpenFileDialog opens a native open dialog with filter presets.
func (a *App) OpenFileDialog2(title, filterKind string) string {
	filters := []string{}
	switch filterKind {
	case "kdbx":
		filters = []string{"KeePass 2 Database (*.kdbx)|*.kdbx|All files (*.*)|*.*"}
	case "keyfile":
		filters = []string{"Key files (*.keyx;*.key)|*.keyx;*.key|All files (*.*)|*.*"}
	case "icon":
		filters = []string{"Images (*.png;*.jpg;*.svg)|*.png;*.jpg;*.svg|All files (*.*)|*.*"}
	case "csv":
		filters = []string{"CSV files (*.csv)|*.csv|All files (*.*)|*.*"}
	default:
		filters = []string{"All files (*.*)|*.*"}
	}
	path, err := a.openDialog(title, filters)
	if err != nil || path == "" {
		return ""
	}
	return path
}

// SaveFileDialog2 opens a native save dialog with filter presets.
func (a *App) SaveFileDialog2(title, filterKind, defaultName string) string {
	filters := []string{}
	switch filterKind {
	case "kdbx":
		filters = []string{"KeePass 2 Database (*.kdbx)|*.kdbx"}
	case "csv":
		filters = []string{"CSV files (*.csv)|*.csv"}
	case "attachment":
		filters = []string{"All files (*.*)|*.*"}
	default:
		filters = []string{"All files (*.*)|*.*"}
	}
	path, err := a.saveDialog(title, filters, defaultName)
	if err != nil || path == "" {
		return ""
	}
	return path
}

// ---------- duplicate / csv / auto-type ----------

// DuplicateEntry clones the entry (attachments, TOTP and history included)
// into the same group with a new UUID.
func (a *App) DuplicateEntry(sessionID, entryID string) map[string]interface{} {
	s := a.manager.Get(sessionID)
	if s == nil {
		return fail(a.t("unknownDatabase"))
	}
	d, err := s.DuplicateEntry(entryID)
	if err != nil {
		return fail(err.Error())
	}
	return map[string]interface{}{"ok": true, "entry": d}
}

// ExportDatabaseCSV writes every entry as KeePassXC-compatible CSV.
func (a *App) ExportDatabaseCSV(sessionID, destPath string) map[string]interface{} {
	s := a.manager.Get(sessionID)
	if s == nil {
		return fail(a.t("unknownDatabase"))
	}
	data, err := s.ExportCSV()
	if err != nil {
		return fail(err.Error())
	}
	if err := writeFileAtomically(destPath, data); err != nil {
		return fail(err.Error())
	}
	return map[string]interface{}{"ok": true}
}

// CSVHeaderResult carries the header of a CSV file plus the guessed mapping.
type CSVHeaderResult struct {
	OK      bool           `json:"ok"`
	Error   string         `json:"error,omitempty"`
	Header  []string       `json:"header,omitempty"`
	Mapping db.CSVMapping  `json:"mapping"`
}

// ParseCSVHeader reads the header of a CSV file and guesses the field
// mapping so the import dialog can pre-select columns.
func (a *App) ParseCSVHeader(path string) CSVHeaderResult {
	header, _, err := db.ParseCSVFile(path)
	if err != nil {
		return CSVHeaderResult{OK: false, Error: err.Error(), Mapping: db.GuessCSVMapping(nil)}
	}
	return CSVHeaderResult{OK: true, Header: header, Mapping: db.GuessCSVMapping(header)}
}

// ImportDatabaseCSV imports entries from a CSV file using the given column
// mapping (indices as returned by ParseCSVHeader; -1 = unmapped).
func (a *App) ImportDatabaseCSV(sessionID, path string, mapping db.CSVMapping) map[string]interface{} {
	s := a.manager.Get(sessionID)
	if s == nil {
		return fail(a.t("unknownDatabase"))
	}
	res, err := s.ImportCSVFile(path, mapping)
	if err != nil {
		return fail(err.Error())
	}
	return map[string]interface{}{"ok": true, "result": res}
}

// AutoTypeEntry resolves the effective sequence of the entry and types it
// into the focused window after delayMs (time to switch windows).
func (a *App) AutoTypeEntry(sessionID, entryID string, delayMs int) map[string]interface{} {
	s := a.manager.Get(sessionID)
	if s == nil {
		return fail(a.t("unknownDatabase"))
	}
	actions, seq, err := s.BuildAutoTypeActions(entryID)
	if err != nil {
		return fail(err.Error())
	}
	if delayMs < 0 {
		delayMs = 0
	}
	if delayMs > 15000 {
		delayMs = 15000
	}
	if delayMs > 0 {
		time.Sleep(time.Duration(delayMs) * time.Millisecond)
	}
	if err := autotype.Execute(actions, autotype.NewExecutor()); err != nil {
		return fail(fmt.Sprintf("%v (sequence: %s)", err, seq))
	}
	return map[string]interface{}{"ok": true}
}

// ---------- utils ----------

func fail(msg string) map[string]interface{} {
	return map[string]interface{}{"ok": false, "error": msg}
}

