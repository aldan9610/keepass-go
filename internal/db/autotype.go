package db

import (
	"errors"
	"fmt"

	g "github.com/tobischo/gokeepasslib/v3"

	"keepass-go/internal/autotype"
)

// EffectiveAutoTypeSequence resolves the Auto-Type sequence for an entry:
// the entry's own override wins, then the innermost group
// DefaultAutoTypeSequence found on the path from the entry to the root,
// then KeePassXC's global default.
func (s *Session) EffectiveAutoTypeSequence(entryID string) (string, error) {
	e, _, err := s.findEntry(entryID)
	if err != nil {
		return "", err
	}
	if e.AutoType.DefaultSequence != "" {
		return e.AutoType.DefaultSequence, nil
	}
	var seq string
	var found bool
	var rec func(grp *g.Group, inherited string)
	rec = func(grp *g.Group, inherited string) {
		if found {
			return
		}
		cur := inherited
		if grp.DefaultAutoTypeSequence != "" {
			cur = grp.DefaultAutoTypeSequence
		}
		for i := range grp.Entries {
			if uuidString(grp.Entries[i].UUID) == entryID {
				found = true
				seq = cur
				return
			}
		}
		for i := range grp.Groups {
			rec(&grp.Groups[i], cur)
			if found {
				return
			}
		}
	}
	rec(rootGroup(s), "")
	if !found {
		return "", fmt.Errorf("entry not found: %s", entryID)
	}
	if seq == "" {
		seq = autotype.DefaultSequence
	}
	return seq, nil
}

// AutoTypeDisabledErr is returned when the entry explicitly disables Auto-Type.
var AutoTypeDisabledErr = errors.New("auto-type is disabled for this entry")

// AutoTypeAllowed reports whether the entry enables Auto-Type.
func AutoTypeAllowed(e *g.Entry) bool {
	return e.AutoType.Enabled.Bool
}

// BuildAutoTypeActions parses the effective sequence of an entry into
// actions, resolving field placeholders ({USERNAME}, {PASSWORD}, ...).
func (s *Session) BuildAutoTypeActions(entryID string) ([]autotype.Action, string, error) {
	e, _, err := s.findEntry(entryID)
	if err != nil {
		return nil, "", err
	}
	if !AutoTypeAllowed(e) {
		return nil, "", AutoTypeDisabledErr
	}
	seq, err := s.EffectiveAutoTypeSequence(entryID)
	if err != nil {
		return nil, "", err
	}
	vars := autotype.EntryVars(e.GetTitle(), e.GetContent("UserName"), e.GetPassword(),
		e.GetContent("URL"), e.GetContent("Notes"))
	return autotype.Parse(seq, vars), seq, nil
}
