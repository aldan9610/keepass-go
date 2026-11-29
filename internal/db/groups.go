package db

import (
	"fmt"
	"sort"

	g "github.com/tobischo/gokeepasslib/v3"
	w "github.com/tobischo/gokeepasslib/v3/wrappers"
)

// GroupInput carries the editable fields of a group.
type GroupInput struct {
	Name      string `json:"name"`
	Notes     string `json:"notes"`
	IconID    int64  `json:"iconId"`
	CustomIconUUID string `json:"customIconUuid"`
	Expires   bool   `json:"expires"`
	ExpiryTime string `json:"expiryTime"`
	AutoType  string `json:"autoType"`  // "inherit" | "enable" | "disable"
	Searching string `json:"searching"` // "inherit" | "enable" | "disable"
	DefaultAutoTypeSequence string `json:"defaultAutoTypeSequence"`
}

// CreateGroup adds a subgroup to parentID.
func (s *Session) CreateGroup(parentID string, in GroupInput) (*GroupNode, error) {
	parent, _, ok := s.findGroup(parentID)
	if !ok {
		return nil, fmt.Errorf("group not found: %s", parentID)
	}
	grp := g.NewGroup()
	applyGroupInput(&grp, in)
	parent.Groups = append(parent.Groups, grp)
	s.markDirty()
	rb := uuidString(s.DB.Content.Meta.RecycleBinUUID)
	return buildGroupNode(&parent.Groups[len(parent.Groups)-1], rb), nil
}

// UpdateGroup replaces the editable fields of a group.
func (s *Session) UpdateGroup(groupID string, in GroupInput) (*GroupNode, error) {
	grp, _, ok := s.findGroup(groupID)
	if !ok {
		return nil, fmt.Errorf("group not found: %s", groupID)
	}
	// root group cannot be renamed through the normal dialog in KeePassXC,
	// but we allow it (it edits DatabaseName too)
	applyGroupInput(grp, in)
	now := w.Now()
	grp.Times.LastModificationTime = &now
	s.markDirty()
	rb := uuidString(s.DB.Content.Meta.RecycleBinUUID)
	return buildGroupNode(grp, rb), nil
}

func applyGroupInput(grp *g.Group, in GroupInput) {
	grp.Name = in.Name
	grp.Notes = in.Notes
	grp.IconID = in.IconID
	grp.CustomIconUUID = parseUUID(in.CustomIconUUID)
	switch in.AutoType {
	case "enable":
		grp.EnableAutoType = w.NewNullableBoolWrapper(true)
	case "disable":
		grp.EnableAutoType = w.NewNullableBoolWrapper(false)
	default:
		grp.EnableAutoType = w.NullableBoolWrapper{}
	}
	switch in.Searching {
	case "enable":
		grp.EnableSearching = w.NewNullableBoolWrapper(true)
	case "disable":
		grp.EnableSearching = w.NewNullableBoolWrapper(false)
	default:
		grp.EnableSearching = w.NullableBoolWrapper{}
	}
	grp.DefaultAutoTypeSequence = in.DefaultAutoTypeSequence
	if in.Expires {
		grp.Times.Expires = w.NewBoolWrapper(true)
		setExpiryTime(grp.Times, in.ExpiryTime)
	} else {
		grp.Times.Expires = w.NewBoolWrapper(false)
	}
}

func setExpiryTime(td g.TimeData, rfc3339 string) {
	if t, err := parseTime(rfc3339); err == nil {
		tw := w.Now()
		tw.Time = t
		td.ExpiryTime = &tw
	}
}

// DeleteGroup moves a group to the recycle bin (or deletes it permanently
// when force=true, the bin is disabled, or it is already inside the bin).
func (s *Session) DeleteGroup(groupID string, force bool) error {
	grp, parent, ok := s.findGroup(groupID)
	if !ok {
		return fmt.Errorf("group not found: %s", groupID)
	}
	if parent == nil {
		return fmt.Errorf("cannot delete the root group")
	}
	bin := s.recycleBinGroup()
	if !force && s.DB.Content.Meta.RecycleBinEnabled.Bool && bin != nil && !s.isInside(grp, bin) && grp != bin {
		// move group into bin
		now := w.Now()
		grp.Times.LocationChanged = &now
		s.detachSubgroup(parent, grp)
		bin.Groups = append(bin.Groups, *grp)
		s.markDirty()
		return nil
	}
	// permanent
	s.deleteGroupObject(*grp)
	s.detachSubgroup(parent, grp)
	s.markDirty()
	return nil
}

func (s *Session) detachSubgroup(parent, grp *g.Group) {
	for i := range parent.Groups {
		if &parent.Groups[i] == grp {
			parent.Groups = append(parent.Groups[:i], parent.Groups[i+1:]...)
			return
		}
	}
}

// MoveEntry moves an entry to another group (drag & drop, "Move to" menu).
func (s *Session) MoveEntry(entryID string, destGroupID string) error {
	e, from, err := s.findEntry(entryID)
	if err != nil {
		return err
	}
	dest, _, ok := s.findGroup(destGroupID)
	if !ok {
		return fmt.Errorf("destination group not found")
	}
	if dest == from {
		return nil
	}
	return s.moveEntryTo(e, from, dest)
}

// MoveGroup moves a group under another parent. Prevents cycles.
func (s *Session) MoveGroup(groupID, destGroupID string) error {
	grp, parent, ok := s.findGroup(groupID)
	if !ok {
		return fmt.Errorf("group not found")
	}
	if parent == nil {
		return fmt.Errorf("cannot move the root group")
	}
	dest, _, ok := s.findGroup(destGroupID)
	if !ok {
		return fmt.Errorf("destination group not found")
	}
	if dest == grp || s.isInside(dest, grp) {
		return fmt.Errorf("cannot move a group into itself")
	}
	now := w.Now()
	grp.Times.LocationChanged = &now
	s.detachSubgroup(parent, grp)
	dest.Groups = append(dest.Groups, *grp)
	s.markDirty()
	return nil
}

// SortGroup sorts the direct children entries of a group alphabetically.
func (s *Session) SortGroup(groupID string, descending bool) error {
	grp, _, ok := s.findGroup(groupID)
	if !ok {
		return fmt.Errorf("group not found")
	}
	sort.SliceStable(grp.Entries, func(i, j int) bool {
		a, b := grp.Entries[i].GetTitle(), grp.Entries[j].GetTitle()
		if descending {
			a, b = b, a
		}
		// case-insensitive like KeePassXC
		al, bl := lower(a), lower(b)
		if al == bl {
			return a < b
		}
		return al < bl
	})
	s.markDirty()
	return nil
}

func lower(s string) string {
	out := make([]rune, 0, len(s))
	for _, r := range s {
		if r >= 'A' && r <= 'Z' {
			r += 32
		}
		out = append(out, r)
	}
	return string(out)
}
