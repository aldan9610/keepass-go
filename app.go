package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"keepass-go/internal/db"
)

// App is the Wails application context.
type App struct {
	ctx       context.Context
	manager   *db.Manager
	clipboard Clipboard
	settings  *Settings
	i18n      *I18n

	// clipboard clearing
	clearTimer   *time.Timer
	clearTimerMu sync.Mutex
}

func NewApp() *App {
	return &App{
		manager:  db.NewManager(),
		settings: loadSettings(),
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.i18n = NewI18n(a.settings.Language)
	a.clipboard = newWailsClipboard()
}

// ---------- clipboard ----------

// Clipboard abstracts the runtime clipboard (also stub-able in tests).
type Clipboard interface {
	SetText(ctx context.Context, text string) error
}

type wailsClipboard struct{}

func newWailsClipboard() Clipboard { return wailsClipboard{} }

func (wailsClipboard) SetText(ctx context.Context, text string) error {
	return wruntime.ClipboardSetText(ctx, text)
}

// scheduleClipboardClear wipes the clipboard after d, unless re-scheduled.
func (a *App) scheduleClipboardClear(d time.Duration) {
	a.clearTimerMu.Lock()
	defer a.clearTimerMu.Unlock()
	if a.clearTimer != nil {
		a.clearTimer.Stop()
	}
	a.clearTimer = time.AfterFunc(d, func() {
		// Wails has no clipboard-read, so we unconditionally clear — the
		// same trade-off KeePassXC makes with its fallback on X11.
		if a.ctx != nil {
			_ = wruntime.ClipboardSetText(a.ctx, "")
		}
	})
}

// ---------- settings ----------

// Settings are persisted app preferences (KeePassXC "Application Settings").
type Settings struct {
	Language         string `json:"language"`         // "en" | "es"
	HidePasswords    bool   `json:"hidePasswords"`    // show asterisks in UI
	ClipClearSeconds int    `json:"clipClearSeconds"` // 0 = keep
	LockOnIdle       bool   `json:"lockOnIdle"`
	LockIdleSeconds  int    `json:"lockIdleSeconds"`
	AutoSaveOnExit   bool   `json:"autoSaveOnExit"`
	AutoSaveOnLock   bool   `json:"autoSaveOnLock"` // also on lock databases / idle lock
	ShowGroupPanel   bool   `json:"showGroupPanel"`
	ShowPreviewPanel bool   `json:"showPreviewPanel"`
	RememberLastFile bool   `json:"rememberLastFile"`
	LastFile         string `json:"lastFile"`
	Theme            string `json:"theme"` // "auto" | "light" | "dark"
	ConfirmDelete    bool   `json:"confirmDelete"`
}

func defaultSettings() *Settings {
	return &Settings{
		Language:         "en",
		HidePasswords:    true,
		ClipClearSeconds: 10,
		LockIdleSeconds:  300,
		ShowGroupPanel:   true,
		ShowPreviewPanel: true,
		ConfirmDelete:    true,
		Theme:            "auto",
	}
}

func settingsPath() string {
	base, err := os.UserConfigDir()
	if err != nil {
		base = os.TempDir()
	}
	return filepath.Join(base, "keepass-go", "settings.json")
}

func loadSettings() *Settings {
	s := defaultSettings()
	data, err := os.ReadFile(settingsPath())
	if err == nil {
		_ = json.Unmarshal(data, s)
	}
	return s
}

func (a *App) saveSettings() {
	path := settingsPath()
	_ = os.MkdirAll(filepath.Dir(path), 0700)
	data, _ := json.MarshalIndent(a.settings, "", "  ")
	_ = writeFileAtomically(path, data)
}

// GetSettings exposes settings to the frontend.
func (a *App) GetSettings() *Settings { return a.settings }

// SetSettings updates and persists settings.
func (a *App) SetSettings(in Settings) map[string]interface{} {
	prevLang := a.settings.Language
	*a.settings = in
	a.saveSettings()
	if in.Language != prevLang {
		a.i18n = NewI18n(in.Language)
	}
	return map[string]interface{}{"ok": true}
}

// SetLanguage switches the UI language without touching other settings.
func (a *App) SetLanguage(lang string) map[string]interface{} {
	if lang != "en" && lang != "es" {
		return fail("unsupported language")
	}
	a.settings.Language = lang
	a.saveSettings()
	a.i18n = NewI18n(lang)
	return map[string]interface{}{"ok": true}
}

// t translates a key with the current language.
func (a *App) t(key string) string {
	if a.i18n == nil {
		return key
	}
	return a.i18n.T(key)
}

// ---------- file helpers ----------

// writeFileAtomically writes via temp file + rename.
func writeFileAtomically(path string, data []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// ---------- native dialogs ----------

func (a *App) openDialog(title string, filters []string) (string, error) {
	return wruntime.OpenFileDialog(a.ctx, wruntime.OpenDialogOptions{
		Title:   title,
		Filters: dialogFilters(filters),
	})
}

func (a *App) saveDialog(title string, filters []string, defaultName string) (string, error) {
	return wruntime.SaveFileDialog(a.ctx, wruntime.SaveDialogOptions{
		Title:           title,
		Filters:         dialogFilters(filters),
		DefaultFilename: defaultName,
	})
}

func dialogFilters(raw []string) []wruntime.FileFilter {
	var out []wruntime.FileFilter
	for _, f := range raw {
		i := indexOf(f, "|")
		if i < 0 {
			continue
		}
		out = append(out, wruntime.FileFilter{DisplayName: f[:i], Pattern: f[i+1:]})
	}
	return out
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

// ---------- window helpers ----------

// msgBox shows a native message box.
func (a *App) msgBox(kind, title, message string) {
	var t wruntime.DialogType
	switch kind {
	case "warning":
		t = wruntime.WarningDialog
	case "error":
		t = wruntime.ErrorDialog
	case "question":
		t = wruntime.QuestionDialog
	default:
		t = wruntime.InfoDialog
	}
	_, _ = wruntime.MessageDialog(a.ctx, wruntime.MessageDialogOptions{
		Type: t, Title: title, Message: message,
	})
}

// ConfirmQuestion shows a native yes/no dialog, returns true on "Yes".
func (a *App) ConfirmQuestion(title, message string) bool {
	res, err := wruntime.MessageDialog(a.ctx, wruntime.MessageDialogOptions{
		Type:          wruntime.QuestionDialog,
		Title:         title,
		Message:       message,
		Buttons:       []string{a.t("yes"), a.t("no")},
		DefaultButton: a.t("no"),
		CancelButton:  a.t("no"),
	})
	if err != nil {
		return false
	}
	return res == a.t("yes")
}
