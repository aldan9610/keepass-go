package db

import (
	"os"
	"path/filepath"
	"testing"
)

// helper: create a session with one entry and two history snapshots
func setupHistorySession(t *testing.T) (*Session, string) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "hist.kdbx")
	s, err := NewManager().Create(path, "pw", "", 41, "hist", "")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	rootID := uuidString(rootGroup(s).UUID)
	in := EntryInput{Title: "v1", Username: "u1", Password: "p1", URL: "", Notes: "n1"}
	if _, err := s.CreateEntry(rootID, in); err != nil {
		t.Fatalf("create entry: %v", err)
	}
	// two updates push two snapshots
	for _, up := range []EntryInput{
		{Title: "v2", Username: "u2", Password: "p2", URL: "", Notes: "n2"},
		{Title: "v3", Username: "u3", Password: "p3", URL: "", Notes: "n3"},
	} {
		e, _, err := s.findEntry(firstEntryID(s))
		if err != nil {
			t.Fatalf("find: %v", err)
		}
		s.pushHistory(e)
		applyEntryInput(e, up)
		touchModified(e)
	}
	id := firstEntryID(s)
	return s, id
}

func firstEntryID(s *Session) string {
	root := rootGroup(s)
	return uuidString(root.Entries[0].UUID)
}

func TestHistoryIndexes(t *testing.T) {
	s, id := setupHistorySession(t)
	h, err := s.History(id)
	if err != nil {
		t.Fatalf("history: %v", err)
	}
	if len(h) != 2 {
		t.Fatalf("want 2 snapshots, got %d", len(h))
	}
	// flat indices must be 0..n-1 and ordered
	for i, item := range h {
		if item.Index != i {
			t.Fatalf("snapshot %d has index %d", i, item.Index)
		}
	}
	if h[0].Title != "v1" || h[1].Title != "v2" {
		t.Fatalf("unexpected snapshot titles: %s, %s", h[0].Title, h[1].Title)
	}
}

func TestRestoreHistoryItem(t *testing.T) {
	s, id := setupHistorySession(t)
	if err := s.RestoreHistoryItem(id, 0); err != nil {
		t.Fatalf("restore: %v", err)
	}
	d, err := s.EntryDetail(id)
	if err != nil {
		t.Fatalf("detail: %v", err)
	}
	if d.Title != "v1" || d.Username != "u1" {
		t.Fatalf("restore did not apply snapshot: %+v", d)
	}
	// restoring pushes the previous state to history
	h, _ := s.History(id)
	if len(h) != 3 {
		t.Fatalf("want 3 snapshots after restore, got %d", len(h))
	}
}

func TestRestoreHistoryOutOfRange(t *testing.T) {
	s, id := setupHistorySession(t)
	if err := s.RestoreHistoryItem(id, 99); err == nil {
		t.Fatal("expected out-of-range error")
	}
}

func TestDeleteHistoryItem(t *testing.T) {
	s, id := setupHistorySession(t)
	if err := s.DeleteHistoryItem(id, 0); err != nil {
		t.Fatalf("delete: %v", err)
	}
	h, _ := s.History(id)
	if len(h) != 1 {
		t.Fatalf("want 1 snapshot after delete, got %d", len(h))
	}
	if h[0].Title != "v2" {
		t.Fatalf("wrong snapshot left: %s", h[0].Title)
	}
	// delete the remaining one
	if err := s.DeleteHistoryItem(id, 0); err != nil {
		t.Fatalf("delete last: %v", err)
	}
	h, _ = s.History(id)
	if len(h) != 0 {
		t.Fatalf("want 0 snapshots, got %d", len(h))
	}
}

func TestUpdateDatabaseSettings(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "set.kdbx")
	s, err := NewManager().Create(path, "pw", "", 41, "orig", "orig desc")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	err = s.UpdateDatabaseSettings(DatabaseSettingsInput{
		Name: "new name", Description: "new desc",
		RecycleBinEnabled: false, HistoryMaxItems: 5, HistoryMaxSize: 1048576,
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if s.DB.Content.Meta.DatabaseName != "new name" || s.DB.Content.Meta.DatabaseDescription != "new desc" {
		t.Fatal("metadata not applied")
	}
	if s.DB.Content.Meta.RecycleBinEnabled.Bool {
		t.Fatal("recycle bin should be disabled")
	}
	if s.DB.Content.Meta.HistoryMaxItems != 5 {
		t.Fatalf("HistoryMaxItems = %d, want 5", s.DB.Content.Meta.HistoryMaxItems)
	}
	// round-trip through the file
	if err := s.Save(); err != nil {
		t.Fatalf("save: %v", err)
	}
	s2, err := NewManager().Open(path, "pw", "")
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	if s2.DB.Content.Meta.DatabaseName != "new name" {
		t.Fatal("settings did not survive save/reopen")
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal("file missing")
	}
}

func TestKdfInfoAndSetKdf(t *testing.T) {
	dir := t.TempDir()
	s, err := NewManager().Create(filepath.Join(dir, "kdf.kdbx"), "pw", "", 41, "", "")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	info := s.GetKdfInfo()
	if info.Algorithm != "Argon2d" {
		t.Fatalf("algorithm = %s, want Argon2d", info.Algorithm)
	}
	if info.MemoryKB == 0 || info.Parallelism == 0 {
		t.Fatalf("unexpected KdfInfo: %+v", info)
	}
	if err := s.SetKdf(21, 32768, 2); err != nil {
		t.Fatalf("SetKdf: %v", err)
	}
	info = s.GetKdfInfo()
	if info.Iterations != 21 || info.MemoryKB != 32768 || info.Parallelism != 2 {
		t.Fatalf("KDF not applied: %+v", info)
	}
	// invalid values rejected
	if err := s.SetKdf(0, 32768, 2); err == nil {
		t.Fatal("expected error for zero iterations")
	}
}

func TestCalibrateArgon2(t *testing.T) {
	iters := CalibrateArgon2(100, 1, 1) // 1 MiB so it's fast
	if iters < 1 {
		t.Fatalf("calibration returned %d", iters)
	}
	// a longer target must not yield fewer iterations (monotonic, same memory)
	iters2 := CalibrateArgon2(400, 1, 1)
	if iters2 < iters {
		t.Fatalf("calibration not monotonic: %d < %d", iters2, iters)
	}
}
