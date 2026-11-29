package db

// Health Check, HIBP and Statistics reports (KeePassXC "Reports" menu):
//   - Health Check: weak, poor entropy, reused, old, similar and empty
//     passwords, plus entries with short passwords
//   - HIBP: offline check against a SHA-1 ordered list of leaked password
//     hashes (HIBP "Pwned Passwords" .txt format), k-anonymity not needed
//   - Statistics: database health figures (total entries, reuse rate, average
//     entropy, age distribution)

import (
	"crypto/sha1"
	"encoding/hex"
	"sort"
	"strings"
	"time"

	g "github.com/tobischo/gokeepasslib/v3"
	w "github.com/tobischo/gokeepasslib/v3/wrappers"
)

// ---------- health check ----------

// HealthItem is one entry flagged by the Health Check report.
type HealthItem struct {
	EntryID   string `json:"entryId"`
	Title     string `json:"title"`
	Username  string `json:"username"`
	GroupPath string `json:"groupPath"`
	Password  string `json:"password"` // frontend decides to hide it
	Entropy   int    `json:"entropy"`
	Reasons   []string `json:"reasons"` // weak | short | reused | old | similar | empty
	Age       int    `json:"age"`       // days since last modification
}

// HealthReport is the full Health Check result.
type HealthReport struct {
	Items []HealthItem `json:"items"`
	// summary counts
	Weak   int `json:"weak"`
	Short  int `json:"short"`
	Reused int `json:"reused"`
	Old    int `json:"old"`
	Similar int `json:"similar"`
	Empty  int `json:"empty"`
}

// Health Check thresholds (KeePassXC defaults where applicable):
//   - weak: entropy < 65 bits (same as is:weak in search)
//   - short: fewer than 12 characters (KeePassXC "password length" flags < 12)
//   - old: password unchanged for over 730 days (2 years)
//   - reused: the same password appears on 2+ entries
//   - similar: password is a permutation/leet variant of another entry's
//     title or username (easy-to-guess patterns)
const (
	healthWeakBits    = 65
	healthShortChars  = 12
	healthOldDays     = 730
	healthMinPassword = 1
)

// HealthCheck analyses every entry's password and returns the flagged ones.
func (s *Session) HealthCheck() (*HealthReport, error) {
	rep := &HealthReport{Items: []HealthItem{}}
	type usage struct {
		count int
	}
	passwords := map[string]*usage{}
	// pass 1: collect every entry + reuse counts
	type row struct {
		item   HealthItem
		pass   string
		mod    time.Time
	}
	var rows []row
	s.walkAll(func(e *g.Entry, grp *g.Group) {
		pw := e.GetPassword()
		if pw != "" {
			u := passwords[pw]
			if u == nil {
				u = &usage{}
				passwords[pw] = u
			}
			u.count++
		}
		rows = append(rows, row{
			item: HealthItem{
				EntryID:   uuidString(e.UUID),
				Title:     e.GetTitle(),
				Username:  e.GetContent("UserName"),
				GroupPath: s.groupPath(grp),
				Password:  pw,
				Entropy:   EstimateEntropyBits(pw),
			},
			pass: pw,
			mod:  timeFromWrapper(e.Times.LastModificationTime),
		})
	})

	now := time.Now()
	for _, r := range rows {
		var reasons []string
		if r.pass == "" {
			reasons = append(reasons, "empty")
		} else {
			if len(r.pass) < healthShortChars {
				reasons = append(reasons, "short")
			}
			if r.item.Entropy < healthWeakBits {
				reasons = append(reasons, "weak")
			}
			if passwords[r.pass].count > 1 {
				reasons = append(reasons, "reused")
			}
			age := int(now.Sub(r.mod).Hours() / 24)
			if age > healthOldDays {
				reasons = append(reasons, "old")
			}
			r.item.Age = age
			if s.isSimilarToKnownSecret(r.pass, r.item.Title, r.item.Username) {
				reasons = append(reasons, "similar")
			}
		}
		if len(reasons) > 0 {
			r.item.Reasons = reasons
			rep.Items = append(rep.Items, r.item)
			for _, why := range reasons {
				switch why {
				case "weak":
					rep.Weak++
				case "short":
					rep.Short++
				case "reused":
					rep.Reused++
				case "old":
					rep.Old++
				case "similar":
					rep.Similar++
				case "empty":
					rep.Empty++
				}
			}
		}
	}
	// newest problems first (KeePassXC sorts by severity then age)
	sort.SliceStable(rep.Items, func(i, j int) bool {
		return rep.Items[i].Entropy < rep.Items[j].Entropy
	})
	return rep, nil
}

// isSimilarToKnownSecret reports whether the password embeds the entry title
// or username (KeePassXC calls this "password and title/username similarity").
func (s *Session) isSimilarToKnownSecret(pw, title, username string) bool {
	pwN := normalizeForSimilarity(pw)
	for _, known := range []string{title, username} {
		kN := normalizeForSimilarity(known)
		if len(kN) >= 4 && strings.Contains(pwN, kN) {
			return true
		}
	}
	return false
}

// normalizeForSimilarity lowercases and strips the separators people add to
// passwords (l33t variants are handled by the digit swap below).
func normalizeForSimilarity(v string) string {
	v = strings.ToLower(v)
	v = strings.NewReplacer("4", "a", "3", "e", "1", "l", "0", "o", "@", "a", "$", "s", "!", "i").Replace(v)
	var b strings.Builder
	for _, r := range v {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// ---------- HIBP (offline SHA-1 list) ----------

// HIBPItem is one entry whose password appears in the leaked-hashes list.
type HIBPItem struct {
	EntryID   string `json:"entryId"`
	Title     string `json:"title"`
	Username  string `json:"username"`
	GroupPath string `json:"groupPath"`
	Password  string `json:"password"`
	Occurrences int `json:"occurrences"` // times seen in breaches
}

// HIBPReport is the result of checking the database against a SHA-1 list.
type HIBPReport struct {
	Compromised []HIBPItem `json:"compromised"`
	Checked     int        `json:"checked"` // entries with a password
	Skipped     int        `json:"skipped"` // entries without one
}

// ParseHIBPSha1List parses the HIBP "Pwned Passwords" ordered .txt format:
// one hex SHA-1 per line, optionally "HASH:COUNT" in v7+ ordered lists.
func ParseHIBPSha1List(data []byte) map[string]int {
	out := map[string]int{}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		count := 0
		if i := strings.IndexByte(line, ':'); i >= 0 {
			if n, ok := parseIntSafe(line[i+1:]); ok {
				count = n
			}
			line = line[:i]
		}
		out[strings.ToLower(line)] = count
	}
	return out
}

func parseIntSafe(v string) (int, bool) {
	if v == "" {
		return 0, false
	}
	n := 0
	for _, r := range v {
		if r < '0' || r > '9' {
			return 0, false
		}
		n = n*10 + int(r-'0')
		if n > 1<<30 {
			return 0, false
		}
	}
	return n, true
}

// CheckHIBP checks every entry password against a parsed SHA-1 set.
// The check is fully offline: only the SHA-1 digests travel, never the
// passwords (the k-anonymity property of the file format).
func (s *Session) CheckHIBP(hashes map[string]int) (*HIBPReport, error) {
	rep := &HIBPReport{Compromised: []HIBPItem{}}
	s.walkAll(func(e *g.Entry, grp *g.Group) {
		pw := e.GetPassword()
		if pw == "" {
			rep.Skipped++
			return
		}
		rep.Checked++
		sum := sha1Hex(pw)
		if occ, found := hashes[sum]; found {
			rep.Compromised = append(rep.Compromised, HIBPItem{
				EntryID:      uuidString(e.UUID),
				Title:        e.GetTitle(),
				Username:     e.GetContent("UserName"),
				GroupPath:    s.groupPath(grp),
				Password:     pw,
				Occurrences:  occ,
			})
		}
	})
	return rep, nil
}

// ---------- statistics ----------

// StatsReport aggregates database health statistics (KeePassXC Statistics).
type StatsReport struct {
	TotalEntries   int     `json:"totalEntries"`
	WithPassword   int     `json:"withPassword"`
	WithTotp       int     `json:"withTotp"`
	WithAttachments int    `json:"withAttachments"`
	WithURL        int     `json:"withURL"`
	Expired        int     `json:"expired"`
	ExpiringSoon   int     `json:"expiringSoon"` // within 30 days
	UniquePasswords int    `json:"uniquePasswords"`
	AvgEntropy     float64 `json:"avgEntropy"`
	MaxEntropy     int     `json:"maxEntropy"`
	MinEntropy     int     `json:"minEntropy"`
	AvgAgeDays     float64 `json:"avgAgeDays"`
	Groups         int     `json:"groups"`
	RecycleBin     int     `json:"recycleBin"`
}

// Statistics computes database-wide statistics.
func (s *Session) Statistics() (*StatsReport, error) {
	rep := &StatsReport{MinEntropy: 0}
	unique := map[string]bool{}
	var entropies []int
	var ages []float64
	now := time.Now()

	var countGroups func(grp *g.Group)
	countGroups = func(grp *g.Group) {
		rep.Groups++
		for i := range grp.Groups {
			countGroups(&grp.Groups[i])
		}
	}
	countGroups(rootGroup(s))
	rep.RecycleBin = s.recycleBinCount()

	s.walkAll(func(e *g.Entry, grp *g.Group) {
		rep.TotalEntries++
		pw := e.GetPassword()
		if pw != "" {
			rep.WithPassword++
			unique[pw] = true
			bits := EstimateEntropyBits(pw)
			entropies = append(entropies, bits)
		}
		if e.Times.Expires.Bool && e.Times.ExpiryTime != nil {
			exp := e.Times.ExpiryTime.Time
			if exp.Before(now) {
				rep.Expired++
			} else if exp.Before(now.AddDate(0, 0, 30)) {
				rep.ExpiringSoon++
			}
		}
		if e.GetContent("URL") != "" {
			rep.WithURL++
		}
		if entryHasTOTP(e) {
			rep.WithTotp++
		}
		if len(e.Binaries) > 0 {
			rep.WithAttachments++
		}
		mod := timeFromWrapper(e.Times.LastModificationTime)
		if !mod.IsZero() {
			ages = append(ages, now.Sub(mod).Hours()/24)
		}
	})

	rep.UniquePasswords = len(unique)
	if len(entropies) > 0 {
		sum := 0
		min, max := entropies[0], entropies[0]
		for _, v := range entropies {
			sum += v
			if v < min {
				min = v
			}
			if v > max {
				max = v
			}
		}
		rep.AvgEntropy = float64(sum) / float64(len(entropies))
		rep.MinEntropy = min
		rep.MaxEntropy = max
	}
	if len(ages) > 0 {
		sum := 0.0
		for _, v := range ages {
			sum += v
		}
		rep.AvgAgeDays = sum / float64(len(ages))
	}
	return rep, nil
}

// ---------- helpers ----------

// sha1Hex returns the lowercase hex SHA-1 of v (HIBP list format).
func sha1Hex(v string) string {
	sum := sha1.Sum([]byte(v))
	return hex.EncodeToString(sum[:])
}

// timeFromWrapper extracts the time of a gokeepasslib TimeWrapper safely.
func timeFromWrapper(t *w.TimeWrapper) time.Time {
	if t == nil || t.Time.IsZero() {
		return time.Time{}
	}
	return t.Time
}

// recycleBinCount counts the entries currently sitting in the recycle bin.
func (s *Session) recycleBinCount() int {
	rb := uuidString(s.DB.Content.Meta.RecycleBinUUID)
	if rb == "" {
		return 0
	}
	grp, _, ok := s.findGroup(rb)
	if !ok {
		return 0
	}
	return len(grp.Entries)
}
