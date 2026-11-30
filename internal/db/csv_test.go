package db

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// setupDupSession: one entry with attachment + TOTP + one history snapshot.
func setupDupSession(t *testing.T) (*Session, string) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "dup.kdbx")
	s, err := NewManager().Create(path, "pw", "", 41, "dup", "")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	rootID := uuidString(rootGroup(s).UUID)
	id := firstEntryID2(t, s, rootID, EntryInput{Title: "orig", Username: "u", Password: "p", URL: "https://x", Notes: "n"})
	if err := s.AddAttachment(id, "file.txt", []byte("hello")); err != nil {
		t.Fatalf("attach: %v", err)
	}
	if err := s.SetTOTP(id, TotpConfig{Secret: "JBSWY3DPEHPK3PXP", Algorithm: "SHA1", Digits: 6, Period: 30}); err != nil {
		t.Fatalf("totp: %v", err)
	}
	e, _, _ := s.findEntry(id)
	s.pushHistory(e)
	return s, id
}

func firstEntryID2(t *testing.T, s *Session, groupID string, in EntryInput) string {
	t.Helper()
	d, err := s.CreateEntry(groupID, in)
	if err != nil {
		t.Fatalf("create entry: %v", err)
	}
	return d.ID
}

func TestDuplicateEntryCopiesEverything(t *testing.T) {
	s, id := setupDupSession(t)

	dup, err := s.DuplicateEntry(id)
	if err != nil {
		t.Fatalf("duplicate: %v", err)
	}
	if dup.ID == id {
		t.Fatalf("duplicate kept the same UUID")
	}
	if dup.Title != "orig" {
		t.Fatalf("copy title changed: %q", dup.Title)
	}
	// attachments
	if len(dup.Attachments) != 1 || dup.Attachments[0].Name != "file.txt" {
		t.Fatalf("attachments not copied: %+v", dup.Attachments)
	}
	data, err := s.GetAttachment(dup.ID, dup.Attachments[0].ID)
	if err != nil || string(data) != "hello" {
		t.Fatalf("attachment content lost: %v %q", err, string(data))
	}
	// TOTP
	code, secs, err := s.GetTOTP(dup.ID)
	if err != nil || len(code) != 6 || secs <= 0 {
		t.Fatalf("TOTP not copied: %q %d %v", code, secs, err)
	}
	// history
	h, _ := s.History(dup.ID)
	if len(h) != 1 {
		t.Fatalf("history not copied: %d snapshots", len(h))
	}
	// two entries now, original untouched
	root := rootGroup(s)
	if len(root.Entries) != 2 {
		t.Fatalf("want 2 entries, got %d", len(root.Entries))
	}
	if root.Entries[0].GetTitle() != "orig" || root.Entries[1].GetTitle() != "orig" {
		t.Fatalf("copy should sit right after the original")
	}
	// timestamps refreshed (creation must be set)
	d0, _ := s.EntryDetail(id)
	d1, _ := s.EntryDetail(dup.ID)
	if d0.Created == "" || d1.Created == "" {
		t.Fatalf("creation time missing: %q %q", d0.Created, d1.Created)
	}
}

func TestDuplicateEntryInSubgroup(t *testing.T) {
	s, _ := setupDupSession(t)
	rootID := uuidString(rootGroup(s).UUID)
	g, err := s.CreateGroup(rootID, GroupInput{Name: "sub"})
	if err != nil {
		t.Fatalf("create group: %v", err)
	}
	d, err := s.CreateEntry(g.ID, EntryInput{Title: "inner"})
	if err != nil {
		t.Fatalf("create entry: %v", err)
	}
	dup, err := s.DuplicateEntry(d.ID)
	if err != nil {
		t.Fatalf("duplicate: %v", err)
	}
	if dup.GroupID != g.ID {
		t.Fatalf("copy moved groups: %q != %q", dup.GroupID, g.ID)
	}
}

func TestMoveGroupRejectsCycles(t *testing.T) {
	s, _ := setupDupSession(t)
	rootID := uuidString(rootGroup(s).UUID)
	a, _ := s.CreateGroup(rootID, GroupInput{Name: "a"})
	b, _ := s.CreateGroup(a.ID, GroupInput{Name: "b"})
	if err := s.MoveGroup(a.ID, b.ID); err == nil {
		t.Fatalf("moving a group into its own child must fail")
	}
	if err := s.MoveGroup(a.ID, a.ID); err == nil {
		t.Fatalf("moving a group into itself must fail")
	}
	if err := s.MoveGroup(b.ID, rootID); err != nil {
		t.Fatalf("moving b to root must work: %v", err)
	}
	if err := s.MoveGroup(b.ID, a.ID); err != nil {
		t.Fatalf("re-parenting b under a must work: %v", err)
	}
}

func TestExportImportCSVRoundtrip(t *testing.T) {
	s, id := setupDupSession(t) // has attachment, TOTP, history
	rootID := uuidString(rootGroup(s).UUID)
	bank, _ := s.CreateGroup(rootID, GroupInput{Name: "Banking"})
	q, _ := s.CreateEntry(bank.ID, EntryInput{
		Title: `quotes "and", commas`, Username: "u,2", Password: "p\nmulti\nline",
		URL:      "https://b",
		Notes:    "notas: áéíóú, \"quoted\"",
		AutoTypeEnabled: true,
	})
	if err := s.SetTOTP(q.ID, TotpConfig{Secret: "JBSWY3DPEHPK3PXP", Algorithm: "SHA1", Digits: 6, Period: 30}); err != nil {
		t.Fatalf("totp: %v", err)
	}
	_ = id

	data, err := s.ExportCSV()
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	dir := t.TempDir()
	csvPath := filepath.Join(dir, "export.csv")
	if err := os.WriteFile(csvPath, data, 0600); err != nil {
		t.Fatalf("write csv: %v", err)
	}

	// import into a fresh database
	s2, err := NewManager().Create(filepath.Join(dir, "imp.kdbx"), "pw2", "", 41, "imp", "")
	if err != nil {
		t.Fatalf("create import db: %v", err)
	}
	header, rows, err := ParseCSVFile(csvPath)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if header[0] != "Group" || header[1] != "Title" {
		t.Fatalf("unexpected header: %v", header)
	}
	m := GuessCSVMapping(header)
	if m.Group != 0 || m.Title != 1 || m.Username != 2 || m.Password != 3 || m.TOTP != 6 {
		t.Fatalf("bad guess: %+v", m)
	}
	res, err := s2.ImportCSV(header, rows, m)
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if res.Created != 2 || res.Skipped != 0 || len(res.Errors) != 0 {
		t.Fatalf("import result: %+v", res)
	}
	// verify the tricky entry made it (nested group + specials)
	var foundTitle, foundNotes bool
	var walk func(n *GroupNode)
	walk = func(n *GroupNode) {
		entries, _ := s2.Entries(n.ID)
		for _, e := range entries {
			if e.Title == `quotes "and", commas` {
				foundTitle = true
				if e.Notes != "notas: áéíóú, \"quoted\"" {
					t.Fatalf("notes corrupted: %q", e.Notes)
				}
				foundNotes = true
			}
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(s2.Tree())
	if !foundTitle || !foundNotes {
		t.Fatalf("special-char entry not imported (title=%v notes=%v)", foundTitle, foundNotes)
	}
	// every imported entry with a TOTP column value must produce codes
	var countTOTP int
	var walk2 func(n *GroupNode)
	walk2 = func(n *GroupNode) {
		entries, _ := s2.Entries(n.ID)
		for _, e := range entries {
			if _, _, err := s2.GetTOTP(e.ID); err == nil {
				countTOTP++
			}
		}
		for _, c := range n.Children {
			walk2(c)
		}
	}
	walk2(s2.Tree())
	if countTOTP != 2 {
		t.Fatalf("want 2 TOTP entries after import, got %d", countTOTP)
	}
}

func TestGuessCSVMappingKeePass1(t *testing.T) {
	m := GuessCSVMapping([]string{"Account", "Login Name", "Password", "Web Site", "Comments"})
	if m.Title != 0 || m.Username != 1 || m.Password != 2 || m.URL != 3 || m.Notes != 4 {
		t.Fatalf("keePass1 guess failed: %+v", m)
	}
	if m.Group != -1 || m.TOTP != -1 {
		t.Fatalf("unmapped columns must be -1: %+v", m)
	}
}

func TestImportSkipsEmptyRowsAndFailsWithoutMapping(t *testing.T) {
	s, _ := setupDupSession(t)
	header := []string{"Group", "Title", "Username", "Password", "URL", "Notes", "TOTP", "Icon", "Last Modified", "Created"}
	rows := [][]string{
		{"/", "", "", "", "", "", "", "0", "", ""},
		{"/", "only title", "", "", "", "", "", "0", "", ""},
	}
	if _, err := s.ImportCSV(header, rows, CSVMapping{Group: -1, Title: -1, Username: -1, Password: -1, URL: -1, Notes: -1, TOTP: -1, Icon: -1}); err == nil {
		t.Fatalf("import with empty mapping must fail")
	}
	m := CSVMapping{Group: 0, Title: 1, Username: 2, Password: 3, URL: 4, Notes: 5, TOTP: 6, Icon: 7}
	res, err := s.ImportCSV(header, rows, m)
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if res.Created != 1 || res.Skipped != 1 {
		t.Fatalf("want 1 created 1 skipped: %+v", res)
	}
	if len(rootGroup(s).Entries) != 2 {
		t.Fatalf("entries in root: %d", len(rootGroup(s).Entries))
	}
}

func TestEffectiveAutoTypeSequence(t *testing.T) {
	s, id := setupDupSession(t)
	seq, err := s.EffectiveAutoTypeSequence(id)
	if err != nil {
		t.Fatalf("seq: %v", err)
	}
	if seq != DefaultSequenceKeePassXC {
		t.Fatalf("default seq: %q", seq)
	}
	// entry override wins
	e, _, _ := s.findEntry(id)
	e.AutoType.DefaultSequence = "{S:custom}"
	if seq2, _ := s.EffectiveAutoTypeSequence(id); seq2 != "{S:custom}" {
		t.Fatalf("override ignored: %q", seq2)
	}
	e.AutoType.DefaultSequence = ""
	// group default on the path wins over root default
	rootID := uuidString(rootGroup(s).UUID)
	g, _ := s.CreateGroup(rootID, GroupInput{Name: "g", DefaultAutoTypeSequence: "{USERNAME}{ENTER}"})
	d, _ := s.CreateEntry(g.ID, EntryInput{Title: "in group"})
	if seq3, _ := s.EffectiveAutoTypeSequence(d.ID); seq3 != "{USERNAME}{ENTER}" {
		t.Fatalf("group default ignored: %q", seq3)
	}
	// entry created with AutoTypeEnabled=false must refuse to build actions
	if _, _, err := s.BuildAutoTypeActions(d.ID); err == nil || !strings.Contains(err.Error(), "disabled") {
		t.Fatalf("disabled entry must error: %v", err)
	}
}

// DefaultSequenceKeePassXC mirrors autotype.DefaultSequence (avoid import here).
const DefaultSequenceKeePassXC = "{USERNAME}{TAB}{PASSWORD}{ENTER}"
