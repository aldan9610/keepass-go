// Package db wraps gokeepasslib with the session management, DTO conversion
// and domain operations (recycle bin, history, references) that keepass-go needs.
package db

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	g "github.com/tobischo/gokeepasslib/v3"
	w "github.com/tobischo/gokeepasslib/v3/wrappers"
)

// Session holds one open database.
type Session struct {
	ID       string
	Path     string
	DB       *g.Database
	Password string
	KeyFile  string // path of key file, "" if none
	Dirty    bool   // unsaved changes

	// prevParents remembers where entries lived before being moved to the
	// recycle bin, for Restore Entry. KDBX 3.1 cannot persist this in the
	// file (PreviousParentGroup is 4.1-only), so we track it in memory too.
	prevParents map[string]string

	// clipboard expiry and lock helpers live in the app layer, not here
	mu sync.Mutex
}

func (s *Session) rememberParent(entryID, groupID string) {
	if s.prevParents == nil {
		s.prevParents = map[string]string{}
	}
	s.prevParents[entryID] = groupID
}

// Manager keeps all open sessions (one per open tab, KeePassXC style).
type Manager struct {
	mu       sync.Mutex
	sessions map[string]*Session
	order    []string // tab order
	nextID   int
}

func NewManager() *Manager {
	return &Manager{sessions: map[string]*Session{}}
}

// Open opens an existing KDBX file with password and optional key file path.
func (m *Manager) Open(path, password, keyFile string) (*Session, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("cannot open file: %w", err)
	}
	defer file.Close()

	db := g.NewDatabase()
	db.Credentials, err = buildCredentials(password, keyFile)
	if err != nil {
		return nil, err
	}

	if err := g.NewDecoder(file).Decode(db); err != nil {
		return nil, fmt.Errorf("cannot decode database: %w", err)
	}
	if err := db.UnlockProtectedEntries(); err != nil {
		return nil, fmt.Errorf("cannot unlock protected entries: %w", err)
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	m.nextID++
	id := fmt.Sprintf("db-%d", m.nextID)
	s := &Session{ID: id, Path: path, DB: db, Password: password, KeyFile: keyFile}
	m.sessions[id] = s
	m.order = append(m.order, id)
	return s, nil
}

// Create creates a new database and writes it to path.
func (m *Manager) Create(path, password, keyFile string, version int, name string, description string) (*Session, error) {
	var db *g.Database
	switch version {
	case 31:
		db = g.NewDatabase(g.WithDatabaseKDBXVersion3())
	case 40:
		db = g.NewDatabase(g.WithDatabaseKDBXVersion40())
	default: // 41 and anything else: KDBX 4.1 (KeePassXC recommended)
		db = g.NewDatabase(g.WithDatabaseKDBXVersion41())
	}

	db.Content.Meta.Generator = "keepass-go"
	// KeePassXC creates databases with the recycle bin enabled by default
	db.Content.Meta.RecycleBinEnabled = w.NewBoolWrapper(true)
	// gokeepasslib's NewRootData adds sample entries; KeePassXC starts empty
	db.Content.Root.Groups[0].Entries = nil
	if name != "" {
		db.Content.Meta.DatabaseName = name
	}
	if description != "" {
		db.Content.Meta.DatabaseDescription = description
	}
	db.Content.Root.Groups[0].Name = "Root"

	var err error
	db.Credentials, err = buildCredentials(password, keyFile)
	if err != nil {
		return nil, err
	}

	if err := saveToFile(db, path); err != nil {
		return nil, err
	}

	// Reopen so the header/KDF state matches a real file on disk
	return m.Open(path, password, keyFile)
}

func buildCredentials(password, keyFile string) (*g.DBCredentials, error) {
	if password != "" && keyFile != "" {
		return g.NewPasswordAndKeyCredentials(password, keyFile)
	}
	if keyFile != "" {
		return g.NewKeyCredentials(keyFile)
	}
	return g.NewPasswordCredentials(password), nil
}

func saveToFile(db *g.Database, path string) error {
	// Values must be LOCKED before Encode: the Encoder internally runs an
	// Unlock->Lock pass to normalize ordering, which is only idempotent when
	// the in-memory values are locked (see gokeepasslib README).
	if err := db.LockProtectedEntries(); err != nil {
		return fmt.Errorf("cannot lock protected entries: %w", err)
	}
	defer func() { _ = db.UnlockProtectedEntries() }()

	// Write to temp file first, then rename: atomic save like KeePassXC
	tmp := path + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return fmt.Errorf("cannot create file: %w", err)
	}
	if err := g.NewEncoder(f).Encode(db); err != nil {
		f.Close()
		os.Remove(tmp)
		return fmt.Errorf("cannot encode database: %w", err)
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, path)
}

// Save persists a session's database to its own path.
func (s *Session) Save() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return saveToFile(s.DB, s.Path)
}

// SaveAs persists to another path and updates the session.
func (s *Session) SaveAs(path string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := saveToFile(s.DB, path); err != nil {
		return err
	}
	s.Path = path
	return nil
}

// Get returns a session by ID.
func (m *Manager) Get(id string) *Session {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.sessions[id]
}

// Close removes a session.
func (m *Manager) Close(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.sessions[id]; !ok {
		return errors.New("unknown session")
	}
	delete(m.sessions, id)
	for i, x := range m.order {
		if x == id {
			m.order = append(m.order[:i], m.order[i+1:]...)
			break
		}
	}
	return nil
}

// List returns session IDs in tab order.
func (m *Manager) List() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]string(nil), m.order...)
}

// FileName returns the base name of the database file.
func (s *Session) FileName() string {
	return filepath.Base(s.Path)
}

// Version returns the KDBX version as a human string, e.g. "KDBX 4.1".
func (s *Session) Version() string {
	sig := s.DB.Header.Signature
	if sig == nil {
		return "KDBX ?"
	}
	return fmt.Sprintf("KDBX %d.%d", sig.MajorVersion, sig.MinorVersion)
}

// ChangeCredentials updates the master password / key file for next save.
func (s *Session) ChangeCredentials(password, keyFile string) error {
	cred, err := buildCredentials(password, keyFile)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.DB.Credentials = cred
	s.Password = password
	s.KeyFile = keyFile
	// New master seed is generated by the encoder? Actually gokeepasslib
	// reuses header seeds; generate a fresh header for safety on save.
	regenerateHeader(s.DB)
	return nil
}

// regenerateHeader replaces seeds/IVs so the same key does not encrypt
// two different files with identical seeds.
func regenerateHeader(db *g.Database) {
	switch {
	case db.Header == nil:
		return
	}
	// gokeepasslib regenerates seeds on each Encode call internally for
	// KDBX4; for KDBX3 the header object carries the seeds. To be safe we
	// build a new header of the same type.
	if db.Header.Signature != nil && db.Header.Signature.MajorVersion == 3 {
		db.Header = g.NewKDBX3Header()
	} else {
		db.Header = g.NewKDBX4Header()
	}
}
