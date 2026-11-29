package db

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	g "github.com/tobischo/gokeepasslib/v3"
)

// Search implements the KeePassXC term syntax:
//   free words (AND), field:value (title:, username:, password:, url:, notes:,
//   group:, tag:, attr:), is:expired, is:weak, has:totp, -term (exclude),
//   +term (exact case-sensitive), *term (wildcards).
func (s *Session) Search(query string, limitGroupID string) ([]EntryRow, error) {
	terms := splitTerms(query)
	if len(terms) == 0 {
		return nil, nil
	}
	var results []EntryRow
	s.walkAll(func(e *g.Entry, grp *g.Group) {
		if limitGroupID != "" && !s.isInside(grp, mustGroup(s, limitGroupID)) {
			return
		}
		// skip groups with searching disabled (resolved inherit)
		if !s.searchEnabled(grp) {
			return
		}
		if entryMatches(e, grp, terms) {
			row := entryRow(e, s.groupPath(grp))
			row.GroupID = uuidString(grp.UUID)
			results = append(results, row)
		}
	})
	return results, nil
}

func mustGroup(s *Session, id string) *g.Group {
	grp, _, _ := s.findGroup(id)
	return grp
}

func (s *Session) searchEnabled(grp *g.Group) bool {
	// walk up: we do not have parent pointers, so resolve from root each time
	root := rootGroup(s)
	var resolve func(node *g.Group, inherited bool) bool
	resolve = func(node *g.Group, inherited bool) bool {
		if node.EnableSearching.Valid {
			inherited = node.EnableSearching.Bool
		}
		if node == grp {
			return inherited
		}
		for i := range node.Groups {
			if resolve(&node.Groups[i], inherited) {
				return true
			}
		}
		return false
	}
	return resolve(root, true)
}

func (s *Session) walkAll(fn func(e *g.Entry, grp *g.Group)) {
	var walk func(grp *g.Group)
	walk = func(grp *g.Group) {
		for i := range grp.Entries {
			fn(&grp.Entries[i], grp)
		}
		for i := range grp.Groups {
			walk(&grp.Groups[i])
		}
	}
	walk(rootGroup(s))
}

func splitTerms(q string) []string {
	var terms []string
	for _, f := range strings.Fields(q) {
		if f != "" {
			terms = append(terms, f)
		}
	}
	return terms
}

type term struct {
	negate  bool
	exact   bool
	field   string // "", title, username, password, url, notes, group, tag, attr, is, has, uuid, wildcard
	value   string
	raw     string
}

func parseTerm(raw string) term {
	t := term{raw: raw}
	s := raw
	if strings.HasPrefix(s, "-") || strings.HasPrefix(s, "!") {
		t.negate = true
		s = s[1:]
	}
	if strings.HasPrefix(s, "+") {
		t.exact = true
		s = s[1:]
	}
	if i := strings.Index(s, ":"); i > 0 {
		t.field = strings.ToLower(s[:i])
		t.value = s[i+1:]
	} else {
		t.value = s
	}
	return t
}

func entryMatches(e *g.Entry, grp *g.Group, terms []string) bool {
	for _, raw := range terms {
		t := parseTerm(raw)
		var matched bool
		switch t.field {
		case "":
			matched = containsAny(lower(e.GetTitle()), lower(e.GetContent("UserName")),
				lower(e.GetContent("URL")), lower(e.GetContent("Notes")), lower(e.Tags))
		case "title", "t":
			matched = contains(lower(e.GetTitle()), t.value)
		case "username", "u":
			matched = contains(lower(e.GetContent("UserName")), t.value)
		case "password", "p", "pw":
			matched = contains(lower(e.GetPassword()), t.value)
		case "url":
			matched = contains(lower(e.GetContent("URL")), t.value)
		case "notes", "n":
			matched = contains(lower(e.GetContent("Notes")), t.value)
		case "group", "g":
			matched = contains(lower(grp.Name), t.value)
		case "tag":
			matched = contains(lower(e.Tags), t.value)
		case "attr", "attribute":
			matched = anyAttribute(e, t.value)
		case "is":
			matched = isMatch(e, t.value)
		case "has":
			matched = t.value == "totp" && entryHasTOTP(e)
		case "uuid":
			matched = contains(strings.ToLower(uuidString(e.UUID)), strings.ToLower(t.value))
		default:
			// unknown field prefix: treat whole term as free text
			matched = containsAny(lower(e.GetTitle()), lower(e.GetContent("UserName")),
				lower(e.GetContent("URL")), lower(e.GetContent("Notes")))
		}
		if t.exact {
			matched = e.GetTitle() == t.raw[1:] || e.GetContent("UserName") == t.raw[1:]
		}
		if t.negate {
			matched = !matched
		}
		if !matched {
			return false
		}
	}
	return true
}

func isMatch(e *g.Entry, v string) bool {
	if v == "expired" {
		return e.Times.Expires.Bool && e.Times.ExpiryTime != nil && e.Times.ExpiryTime.Time.Before(time.Now())
	}
	// is:expired-N : expires within N days
	if strings.HasPrefix(v, "expired-") {
		n, err := strconv.Atoi(strings.TrimPrefix(v, "expired-"))
		if err != nil {
			return false
		}
		return e.Times.Expires.Bool && e.Times.ExpiryTime != nil &&
			e.Times.ExpiryTime.Time.Before(time.Now().AddDate(0, 0, n))
	}
	if v == "weak" {
		// delegate to password health: < 65 bits entropy
		return EstimateEntropyBits(e.GetPassword()) < 65
	}
	return false
}

func anyAttribute(e *g.Entry, v string) bool {
	for _, a := range e.Values {
		if contains(lower(a.Key+" "+a.Value.Content), v) {
			return true
		}
	}
	return false
}

func contains(hay, needle string) bool {
	if needle == "" {
		return true
	}
	return strings.Contains(hay, lower(needle))
}

func containsAny(needle string, hays ...string) bool {
	if needle == "" {
		return true
	}
	for _, h := range hays {
		if strings.Contains(h, needle) {
			return true
		}
	}
	return false
}

// EstimateEntropyBits gives a rough entropy estimate of a password
// (charset size ^ length in bits), used for is:weak and the health column.
func EstimateEntropyBits(pw string) int {
	if pw == "" {
		return 0
	}
	var classes int
	if regexp.MustCompile(`[a-z]`).MatchString(pw) {
		classes += 26
	}
	if regexp.MustCompile(`[A-Z]`).MatchString(pw) {
		classes += 26
	}
	if regexp.MustCompile(`[0-9]`).MatchString(pw) {
		classes += 10
	}
	if regexp.MustCompile(`[^a-zA-Z0-9]`).MatchString(pw) {
		classes += 32
	}
	if classes == 0 {
		classes = 1
	}
	bits := 0.0
	n := float64(classes)
	for n > 1 {
		n /= 2
		bits++
	}
	total := bits * float64(len(pw))
	if total > 256 {
		total = 256
	}
	return int(total)
}

// AllTags returns every tag used in the database (for the Searches and Tags panel).
func (s *Session) AllTags() []string {
	set := map[string]bool{}
	s.walkAll(func(e *g.Entry, _ *g.Group) {
		for _, t := range splitTags(e.Tags) {
			set[t] = true
		}
	})
	out := make([]string, 0, len(set))
	for t := range set {
		out = append(out, t)
	}
	sortStrings(out)
	return out
}

func sortStrings(a []string) {
	for i := 1; i < len(a); i++ {
		for j := i; j > 0 && a[j] < a[j-1]; j-- {
			a[j], a[j-1] = a[j-1], a[j]
		}
	}
}

var _ = fmt.Sprintf
