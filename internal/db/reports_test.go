package db

import (
	"crypto/sha1"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	g "github.com/tobischo/gokeepasslib/v3"
	w "github.com/tobischo/gokeepasslib/v3/wrappers"
)

// setupReportSession creates a database with a mix of healthy and unhealthy
// passwords for the report tests.
func setupReportSession(t *testing.T) *Session {
	t.Helper()
	dir := t.TempDir()
	s, err := NewManager().Create(filepath.Join(dir, "rep.kdbx"), "pw", "", 41, "rep", "")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	rootID := uuidString(rootGroup(s).UUID)
	cases := []EntryInput{
		{Title: "Strong", Username: "u", Password: "Xk9#mP2$vLq8Zw4R!7", URL: "https://a.example"},
		{Title: "Short", Username: "u", Password: "old"},                          // short + weak
		{Title: "ReusedA", Username: "u", Password: "shared-pass-123"},            // reused
		{Title: "ReusedB", Username: "u", Password: "shared-pass-123"},            // reused
		{Title: "SimilarToTitle", Username: "u", Password: "SimilarToTitle99!"},   // similar
		{Title: "Empty", Username: "u", Password: ""},                             // empty
		{Title: "Expired", Username: "u", Password: "Xk9#mP2$vLq8Zw4R!8", URL: "https://b.example"},
	}
	for _, in := range cases {
		if _, err := s.CreateEntry(rootID, in); err != nil {
			t.Fatalf("create entry %s: %v", in.Title, err)
		}
	}
	// expire the "Expired" entry (yesterday)
	s.walkAll(func(e *g.Entry, _ *g.Group) {
		if e.GetTitle() == "Expired" {
			e.Times.Expires = w.NewBoolWrapper(true)
			y := w.Now()
			y.Time = y.Time.AddDate(0, 0, -1)
			e.Times.ExpiryTime = &y
		}
	})
	return s
}

func TestHealthCheck(t *testing.T) {
	s := setupReportSession(t)
	rep, err := s.HealthCheck()
	if err != nil {
		t.Fatalf("health check: %v", err)
	}
	got := map[string]bool{}
	for _, it := range rep.Items {
		for _, r := range it.Reasons {
			got[it.Title+"/"+r] = true
		}
	}
	for _, want := range []string{
		"Short/short", "Short/weak",
		"ReusedA/reused", "ReusedB/reused",
		"SimilarToTitle/similar",
		"Empty/empty",
	} {
		if !got[want] {
			t.Errorf("missing %s in %v", want, got)
		}
	}
	// the strong entry must not be flagged
	for _, it := range rep.Items {
		if it.Title == "Strong" || it.Title == "Expired" {
			t.Errorf("strong entry %s was flagged: %v", it.Title, it.Reasons)
		}
	}
	// summary counts
	if rep.Empty != 1 || rep.Reused != 2 || rep.Similar != 1 {
		t.Fatalf("unexpected summary: empty=%d reused=%d similar=%d", rep.Empty, rep.Reused, rep.Similar)
	}
}

func TestHealthCheckSortedByEntropy(t *testing.T) {
	s := setupReportSession(t)
	rep, _ := s.HealthCheck()
	for i := 1; i < len(rep.Items); i++ {
		if rep.Items[i-1].Entropy > rep.Items[i].Entropy {
			t.Fatalf("items not sorted by entropy: %d > %d", rep.Items[i-1].Entropy, rep.Items[i].Entropy)
		}
	}
}

func TestParseHIBPSha1List(t *testing.T) {
	data := []byte("0C8A2D7F2D5A7B2F31BD3F9CAB4E0F2B62D4C1AB\n" +
		"7C4A8D09CA3762AF61E59520943DC26494F8941B:5\n" +
		"\n" +
		"BADBEEF")
	m := ParseHIBPSha1List(data)
	if len(m) != 3 {
		t.Fatalf("want 3 hashes, got %d", len(m))
	}
	if m["7c4a8d09ca3762af61e59520943dc26494f8941b"] != 5 {
		t.Fatalf("count not parsed: %v", m)
	}
	if m["badbeef"] != 0 {
		t.Fatalf("hash without count should default to 0")
	}
}

func TestCheckHIBP(t *testing.T) {
	s := setupReportSession(t)
	// build the list from two known passwords: "old" and "shared-pass-123"
	hashes := map[string]int{}
	for _, pw := range []string{"old", "shared-pass-123"} {
		sum := sha1.Sum([]byte(pw))
		hashes[hex.EncodeToString(sum[:])] = 42
	}
	rep, err := s.CheckHIBP(hashes)
	if err != nil {
		t.Fatalf("check hibp: %v", err)
	}
	// 6 entries have passwords, 1 is empty
	if rep.Checked != 6 || rep.Skipped != 1 {
		t.Fatalf("checked=%d skipped=%d, want 6/1", rep.Checked, rep.Skipped)
	}
	titles := map[string]int{}
	for _, it := range rep.Compromised {
		titles[it.Title] = it.Occurrences
	}
	if len(titles) != 3 { // Short("old"), ReusedA, ReusedB (both shared-pass-123)
		t.Fatalf("want 3 compromised entries, got %d: %v", len(titles), titles)
	}
	if titles["ReusedA"] != 42 {
		t.Fatalf("occurrences not carried: %v", titles)
	}
}

func TestStatistics(t *testing.T) {
	s := setupReportSession(t)
	rep, err := s.Statistics()
	if err != nil {
		t.Fatalf("statistics: %v", err)
	}
	if rep.TotalEntries != 7 {
		t.Fatalf("totalEntries = %d, want 7", rep.TotalEntries)
	}
	if rep.WithPassword != 6 {
		t.Fatalf("withPassword = %d, want 6", rep.WithPassword)
	}
	// shared-pass-123 used twice: 6 passwords, 5 unique
	if rep.UniquePasswords != 5 {
		t.Fatalf("uniquePasswords = %d, want 5", rep.UniquePasswords)
	}
	if rep.Expired != 1 {
		t.Fatalf("expired = %d, want 1", rep.Expired)
	}
	if rep.WithURL != 2 {
		t.Fatalf("withURL = %d, want 2", rep.WithURL)
	}
	if rep.Groups != 1 { // a fresh database only has Root
		t.Fatalf("groups = %d, want 1", rep.Groups)
	}
	if rep.MinEntropy > rep.MaxEntropy {
		t.Fatalf("min(%d) > max(%d)", rep.MinEntropy, rep.MaxEntropy)
	}
	if rep.AvgEntropy <= 0 || rep.AvgAgeDays < 0 {
		t.Fatalf("bad aggregates: %+v", rep)
	}
}

func TestHIBPFileRoundtrip(t *testing.T) {
	// simulate the API flow: write a list file, read it, check
	dir := t.TempDir()
	list := filepath.Join(dir, "pwned.txt")
	sum := sha1.Sum([]byte("old"))
	if err := os.WriteFile(list, []byte(hex.EncodeToString(sum[:])+":9\n"), 0600); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(list)
	if err != nil {
		t.Fatal(err)
	}
	hashes := ParseHIBPSha1List(data)
	if len(hashes) != 1 {
		t.Fatalf("list parse: %d", len(hashes))
	}
	s := setupReportSession(t)
	rep, _ := s.CheckHIBP(hashes)
	if len(rep.Compromised) != 1 || rep.Compromised[0].Title != "Short" {
		t.Fatalf("unexpected compromised: %+v", rep.Compromised)
	}
	if rep.Compromised[0].Occurrences != 9 {
		t.Fatalf("occurrences = %d, want 9", rep.Compromised[0].Occurrences)
	}
}
