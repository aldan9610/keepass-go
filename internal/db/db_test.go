package db

import (
	"os"
	"path/filepath"
	"testing"
)

// Roundtrip: create KDBX 3.1 and 4.1 files, reopen, modify, reopen again.
func TestRoundtripAllVersions(t *testing.T) {
	dir := t.TempDir()
	m := NewManager()

	for _, tc := range []struct {
		name    string
		version int
	}{
		{"kdbx31", 31}, {"kdbx41", 41},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(dir, tc.name+".kdbx")

			// create
			s, err := m.Create(path, "masterpw123", "", tc.version, "Test DB", "desc")
			if err != nil {
				t.Fatalf("create: %v", err)
			}
			rootID := s.Tree().ID

			// add group + entry
			grp, err := s.CreateGroup(rootID, GroupInput{Name: "Email", IconID: 12})
			if err != nil {
				t.Fatalf("create group: %v", err)
			}
			_, err = s.CreateEntry(grp.ID, EntryInput{
				Title: "Gmail", Username: "user@gmail.com", Password: "s3cret!",
				URL: "https://mail.google.com", Notes: "nota", Tags: []string{"web", "email"},
			})
			if err != nil {
				t.Fatalf("create entry: %v", err)
			}
			if err := s.Save(); err != nil {
				t.Fatalf("save: %v", err)
			}
			m.Close(s.ID)

			// reopen
			s2, err := m.Open(path, "masterpw123", "")
			if err != nil {
				t.Fatalf("reopen: %v", err)
			}
			tree := s2.Tree()
			if len(tree.Children) != 1 || tree.Children[0].Name != "Email" {
				t.Fatalf("group lost after reopen: %+v", tree)
			}
			rows, err := s2.Entries(tree.Children[0].ID)
			if err != nil || len(rows) != 1 {
				t.Fatalf("entries after reopen: %v %d", err, len(rows))
			}
			if rows[0].Password != "s3cret!" || rows[0].Title != "Gmail" {
				t.Fatalf("entry data wrong: %+v", rows[0])
			}

			// modify entry (history + update)
			detail, err := s2.EntryDetail(rows[0].ID)
			if err != nil {
				t.Fatalf("detail: %v", err)
			}
			_, err = s2.UpdateEntry(rows[0].ID, EntryInput{
				Title: "Gmail2", Username: "user@gmail.com", Password: "n3wpass",
				URL: "https://mail.google.com", Notes: "nota2",
			})
			if err != nil {
				t.Fatalf("update: %v", err)
			}
			// recycle bin: delete -> moved to bin
			if err := s2.DeleteEntry(rows[0].ID, false); err != nil {
				t.Fatalf("delete: %v", err)
			}
			bin := s2.recycleBinGroup()
			if bin == nil || len(bin.Entries) != 1 {
				t.Fatalf("recycle bin did not receive entry: %+v", bin)
			}
			// restore
			if err := s2.RestoreEntry(rows[0].ID); err != nil {
				t.Fatalf("restore: %v", err)
			}
			if len(bin.Entries) != 0 {
				t.Fatalf("recycle bin not emptied after restore")
			}
			if err := s2.Save(); err != nil {
				t.Fatalf("save2: %v", err)
			}
			_ = detail

			// reopen again and verify final state + history
			s3, err := m.Open(path, "masterpw123", "")
			if err != nil {
				t.Fatalf("reopen2: %v", err)
			}
			rows2, _ := s3.Entries(tree.Children[0].ID)
			if len(rows2) != 1 || rows2[0].Title != "Gmail2" {
				t.Fatalf("final state wrong: %+v", rows2)
			}
			hist, err := s3.History(rows2[0].ID)
			if err != nil || len(hist) == 0 {
				t.Fatalf("history lost: %v %d", err, len(hist))
			}
		})
	}
}

// TOTP roundtrip: set, compute, reopen, compute again.
func TestTOTP(t *testing.T) {
	dir := t.TempDir()
	m := NewManager()
	path := filepath.Join(dir, "totp.kdbx")
	s, err := m.Create(path, "pw", "", 41, "T", "")
	if err != nil {
		t.Fatal(err)
	}
	rootID := s.Tree().ID
	e, _ := s.CreateEntry(rootID, EntryInput{Title: "totp-entry"})
	if err := s.SetTOTP(e.ID, TotpConfig{
		Secret: "JBSWY3DPEHPK3PXP", Digits: 6, Period: 30, Algorithm: "SHA1",
	}); err != nil {
		t.Fatal(err)
	}
	code1, _, err := s.GetTOTP(e.ID)
	if err != nil || len(code1) != 6 {
		t.Fatalf("totp: %q %v", code1, err)
	}
	s.Save()
	m.Close(s.ID)

	s2, _ := m.Open(path, "pw", "")
	rows, _ := s2.Entries(rootID)
	var totpID string
	for _, r := range rows {
		if r.Title == "totp-entry" {
			totpID = r.ID
		}
	}
	if totpID == "" {
		t.Fatalf("totp entry not found after reopen: %+v", rows)
	}
	code2, _, err := s2.GetTOTP(totpID)
	if err != nil || len(code2) != 6 {
		t.Fatalf("totp after reopen: %q %v", code2, err)
	}
}

// Search syntax.
func TestSearch(t *testing.T) {
	dir := t.TempDir()
	m := NewManager()
	s, _ := m.Create(filepath.Join(dir, "s.kdbx"), "pw", "", 41, "S", "")
	rootID := s.Tree().ID
	s.CreateEntry(rootID, EntryInput{Title: "GitHub", Username: "octocat", URL: "github.com", Tags: []string{"dev"}})
	s.CreateEntry(rootID, EntryInput{Title: "Bank", Username: "bob", Expires: true,
		ExpiryTime: "2020-01-01T00:00:00Z"})

	cases := []struct{ q, wantTitle string }{
		{"github", "GitHub"},
		{"user:octocat", "GitHub"},
		{"tag:dev", "GitHub"},
		{"-github", "Bank"},
		{"is:expired", "Bank"},
	}
	for _, c := range cases {
		res, err := s.Search(c.q, "")
		if err != nil {
			t.Fatalf("search %q: %v", c.q, err)
		}
		found := false
		for _, r := range res {
			if r.Title == c.wantTitle {
				found = true
			}
		}
		if !found {
			t.Fatalf("search %q did not find %q (got %d results)", c.q, c.wantTitle, len(res))
		}
	}
}

// Generator: length, classes, passphrase, entropy.
func TestGenerator(t *testing.T) {
	cfg := DefaultGeneratorConfig()
	pw, err := Generate(cfg)
	if err != nil || len(pw) != 32 {
		t.Fatalf("generate: %q %v", pw, err)
	}
	cfg.Mode = "passphrase"
	pp, err := Generate(cfg)
	if err != nil {
		t.Fatal(err)
	}
	// 7 words, space separated
	words := 0
	for _, r := range pp {
		if r == ' ' {
			words++
		}
	}
	if words != 6 {
		t.Fatalf("passphrase words: %q", pp)
	}
	bits := Entropy(cfg)
	if bits < 80 { // log2(7776)*7 ≈ 90.3
		t.Fatalf("entropy too low: %d", bits)
	}
}

// Key file roundtrip (raw 32-byte binary key file).
func TestKeyFile(t *testing.T) {
	dir := t.TempDir()
	keyPath := filepath.Join(dir, "keyfile.key")
	keyData := make([]byte, 32)
	for i := range keyData {
		keyData[i] = byte(i * 7)
	}
	os.WriteFile(keyPath, keyData, 0600)

	m := NewManager()
	path := filepath.Join(dir, "kf.kdbx")
	if _, err := m.Create(path, "pw", keyPath, 41, "K", ""); err != nil {
		t.Fatalf("create with keyfile: %v", err)
	}
	m.Close("db-1")
	if _, err := m.Open(path, "pw", keyPath); err != nil {
		t.Fatalf("reopen with keyfile: %v", err)
	}
	// wrong key file must fail
	if _, err := m.Open(path, "pw", ""); err == nil {
		t.Fatalf("open without key file should fail")
	}
}
