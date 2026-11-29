package main

import (
	"fmt"
	"os"
	"path/filepath"

	g "github.com/tobischo/gokeepasslib/v3"

	"keepass-go/internal/db"
)

func main() {
	dir, _ := os.MkdirTemp("", "totpdbg")
	path := filepath.Join(dir, "t.kdbx")
	m := db.NewManager()
	s, err := m.Create(path, "pw", "", 41, "T", "")
	if err != nil {
		panic(err)
	}
	rootID := s.Tree().ID
	e, err := s.CreateEntry(rootID, db.EntryInput{Title: "totp-entry"})
	if err != nil {
		panic(err)
	}
	if err := s.SetTOTP(e.ID, db.TotpConfig{Secret: "JBSWY3DPEHPK3PXP", Digits: 6, Period: 30, Algorithm: "SHA1"}); err != nil {
		panic(err)
	}
	if err := s.Save(); err != nil {
		panic(err)
	}

	// Decode manually and dump values
	f, _ := os.Open(path)
	defer f.Close()
	dbg := g.NewDatabase()
	dbg.Credentials = g.NewPasswordCredentials("pw")
	if err := g.NewDecoder(f).Decode(dbg); err != nil {
		panic(err)
	}
	if err := dbg.UnlockProtectedEntries(); err != nil {
		panic(err)
	}
	root := &dbg.Content.Root.Groups[0]
	fmt.Println("entries in root:", len(root.Entries))
	for i := range root.Entries {
		ent := &root.Entries[i]
		fmt.Printf("entry %d title=%q values=%d\n", i, ent.GetTitle(), len(ent.Values))
		for j, v := range ent.Values {
			fmt.Printf("  [%d] key=%q protected=%v contentLen=%d content=%.40q\n",
				j, v.Key, v.Value.Protected.Bool, len(v.Value.Content), v.Value.Content)
		}
	}
}
