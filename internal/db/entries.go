package db

import (
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	g "github.com/tobischo/gokeepasslib/v3"
	w "github.com/tobischo/gokeepasslib/v3/wrappers"
)

// RecycleBinName is the group name KeePassXC uses for the recycle bin.
const RecycleBinName = "Recycle Bin"

// RecycleBinIconNumber is KeePassXC's trash icon (database icon 43).
const RecycleBinIconNumber = 43

// ---------- tree / listing ----------

// Tree returns the full group tree.
func (s *Session) Tree() *GroupNode {
	rb := ""
	if !s.DB.Content.Meta.RecycleBinUUID.IsZero() {
		rb = uuidString(s.DB.Content.Meta.RecycleBinUUID)
	}
	return buildGroupNode(rootGroup(s), rb)
}

func rootGroup(s *Session) *g.Group {
	return &s.DB.Content.Root.Groups[0]
}

func rootUUID(s *Session) g.UUID {
	return rootGroup(s).UUID
}

// Entries returns the entry rows of a group (non-recursive).
func (s *Session) Entries(groupID string) ([]EntryRow, error) {
	grp, _, ok := s.findGroup(groupID)
	if !ok {
		return nil, fmt.Errorf("group not found: %s", groupID)
	}
	path := s.groupPath(grp)
	rows := make([]EntryRow, 0, len(grp.Entries))
	for i := range grp.Entries {
		row := entryRow(&grp.Entries[i], path)
		row.GroupID = groupID
		rows = append(rows, row)
	}
	return rows, nil
}

// EntryDetail returns the full detail of one entry.
func (s *Session) EntryDetail(entryID string) (*EntryDetail, error) {
	e, grp, err := s.findEntry(entryID)
	if err != nil {
		return nil, err
	}
	detail := &EntryDetail{EntryRow: entryRow(e, s.groupPath(grp))}
	detail.GroupID = uuidString(grp.UUID)
	detail.OverrideURL = e.OverrideURL
	detail.ExcludeFromReports = e.QualityCheck != nil && !e.QualityCheck.Bool

	for _, v := range e.Values {
		if isStandardKey(v.Key) {
			continue
		}
		detail.Attributes = append(detail.Attributes, EntryAttribute{
			Key:       v.Key,
			Value:     v.Value.Content,
			Protected: v.Value.Protected.Bool,
		})
	}
	for _, br := range e.Binaries {
		info := AttachmentInfo{ID: br.Value.ID, Name: br.Name}
		if b := br.Find(s.DB); b != nil {
			if data, err := b.GetContentBytes(); err == nil {
				info.Size = len(data)
			}
		}
		detail.Attachments = append(detail.Attachments, info)
	}
	for _, assoc := range e.AutoType.Associations {
		detail.AutoTypeAssociations = append(detail.AutoTypeAssociations, AutoTypeAssoc{
			Window:   assoc.Window,
			Sequence: assoc.KeystrokeSequence,
		})
	}
	detail.HistoryCount = len(e.Histories)
	return detail, nil
}

func isStandardKey(k string) bool {
	switch k {
	case "Title", "UserName", "Password", "URL", "Notes":
		return true
	}
	return false
}

// History returns the history snapshots of an entry.
func (s *Session) History(entryID string) ([]HistoryItem, error) {
	e, _, err := s.findEntry(entryID)
	if err != nil {
		return nil, err
	}
	var out []HistoryItem
	for hi := range e.Histories {
		for i := range e.Histories[hi].Entries {
			he := &e.Histories[hi].Entries[i]
			out = append(out, HistoryItem{
				Index:    len(out),
				Title:    he.GetTitle(),
				Username: he.GetContent("UserName"),
				Password: he.GetPassword(),
				URL:      he.GetContent("URL"),
				Notes:    he.GetContent("Notes"),
				Modified: timeString(he.Times.LastModificationTime),
			})
		}
	}
	return out, nil
}

// RestoreHistoryItem replaces the entry with an old snapshot, pushing the
// current state to history first (KeePassXC "restore to this version").
func (s *Session) RestoreHistoryItem(entryID string, index int) error {
	e, _, err := s.findEntry(entryID)
	if err != nil {
		return err
	}
	snap, err := s.historySnapshot(e, index)
	if err != nil {
		return err
	}
	s.pushHistory(e)
	// The snapshot carries no nested history; keep the live entry's
	// (just-updated) history and identity when swapping in the old values.
	hist, uuid := e.Histories, e.UUID
	*e = snap
	e.Histories = hist
	e.UUID = uuid
	touchModified(e)
	s.markDirty()
	return nil
}

// DeleteHistoryItem removes one snapshot from the entry's history.
func (s *Session) DeleteHistoryItem(entryID string, index int) error {
	e, _, err := s.findEntry(entryID)
	if err != nil {
		return err
	}
	if index < 0 || index >= s.historyCount(e) {
		return fmt.Errorf("history index out of range: %d", index)
	}
	// Snapshots are flattened in History(); locate (historyIdx, entryIdx).
	n := 0
	for hi := range e.Histories {
		for ei := range e.Histories[hi].Entries {
			if n == index {
				h := &e.Histories[hi]
				h.Entries = append(h.Entries[:ei], h.Entries[ei+1:]...)
				if len(h.Entries) == 0 {
					e.Histories = append(e.Histories[:hi], e.Histories[hi+1:]...)
				}
				s.markDirty()
				return nil
			}
			n++
		}
	}
	return fmt.Errorf("history index not found: %d", index)
}

func (s *Session) historyCount(e *g.Entry) int {
	n := 0
	for hi := range e.Histories {
		n += len(e.Histories[hi].Entries)
	}
	return n
}

// historySnapshot returns a deep copy of the snapshot at flat index.
func (s *Session) historySnapshot(e *g.Entry, index int) (g.Entry, error) {
	if index < 0 || index >= s.historyCount(e) {
		return g.Entry{}, fmt.Errorf("history index out of range: %d", index)
	}
	n := 0
	for hi := range e.Histories {
		for i := range e.Histories[hi].Entries {
			if n == index {
				clone := e.Histories[hi].Entries[i].Clone()
				// The snapshot keeps the live entry's UUID/UUIDs of history;
				// restoring must keep the current UUID and parent references.
				clone.UUID = e.UUID
				return clone, nil
			}
			n++
		}
	}
	return g.Entry{}, fmt.Errorf("history index not found: %d", index)
}

func (s *Session) groupPath(grp *g.Group) string {
	var parts []string
	var walk func(*g.Group)
	// We do not have parent pointers; instead we find the path by searching.
	walk = func(target *g.Group) {}
	_ = walk
	// Search from root
	parts = s.pathTo(grp)
	return "/" + strings.Join(parts, "/")
}

func (s *Session) pathTo(target *g.Group) []string {
	root := rootGroup(s)
	if root == target {
		return nil
	}
	var found []string
	var walk func(grp *g.Group, acc []string) bool
	walk = func(grp *g.Group, acc []string) bool {
		for i := range grp.Groups {
			c := &grp.Groups[i]
			na := append(append([]string(nil), acc...), c.Name)
			if c == target {
				found = na
				return true
			}
			if walk(c, na) {
				return true
			}
		}
		return false
	}
	walk(root, nil)
	if found == nil {
		return []string{target.Name}
	}
	return found
}

func (s *Session) findEntry(id string) (*g.Entry, *g.Group, error) {
	var target *g.Entry
	var tgrp *g.Group
	var walk func(grp *g.Group) bool
	walk = func(grp *g.Group) bool {
		for i := range grp.Entries {
			if uuidString(grp.Entries[i].UUID) == id {
				target, tgrp = &grp.Entries[i], grp
				return true
			}
		}
		for i := range grp.Groups {
			if walk(&grp.Groups[i]) {
				return true
			}
		}
		return false
	}
	if walk(rootGroup(s)) {
		return target, tgrp, nil
	}
	return nil, nil, fmt.Errorf("entry not found: %s", id)
}

// ---------- entry CRUD ----------

// EntryInput carries the editable fields of an entry.
type EntryInput struct {
	Title    string   `json:"title"`
	Username string   `json:"username"`
	Password string   `json:"password"`
	URL      string   `json:"url"`
	Notes    string   `json:"notes"`
	Tags     []string `json:"tags"`
	IconID   int64    `json:"iconId"`
	CustomIconUUID string `json:"customIconUuid"`
	FGColor  string   `json:"fgColor"`
	BGColor  string   `json:"bgColor"`
	Expires  bool     `json:"expires"`
	ExpiryTime string  `json:"expiryTime"`
	AutoTypeEnabled bool `json:"autoTypeEnabled"`
	AutoTypeSequence string `json:"autoTypeSequence"`
	AutoTypeAssociations []AutoTypeAssoc `json:"autoTypeAssociations"`
	Attributes []EntryAttribute `json:"attributes"`
	OverrideURL string `json:"overrideUrl"`
	ExcludeFromReports bool `json:"excludeFromReports"`
}

// CreateEntry adds a new entry to a group.
func (s *Session) CreateEntry(groupID string, in EntryInput) (*EntryDetail, error) {
	grp, _, ok := s.findGroup(groupID)
	if !ok {
		return nil, fmt.Errorf("group not found: %s", groupID)
	}
	e := g.NewEntry()
	applyEntryInput(&e, in)
	grp.Entries = append(grp.Entries, e)
	s.markDirty()
	d, err := s.EntryDetail(uuidString(e.UUID))
	return d, err
}

// UpdateEntry replaces the editable fields of an entry, keeping history.
func (s *Session) UpdateEntry(entryID string, in EntryInput) (*EntryDetail, error) {
	e, _, err := s.findEntry(entryID)
	if err != nil {
		return nil, err
	}
	s.pushHistory(e)
	applyEntryInput(e, in)
	touchModified(e)
	s.markDirty()
	return s.EntryDetail(entryID)
}

// applyEntryInput writes the input onto the entry (title/user/password/url/notes
// are standard ValueData keys; custom attributes replace the extra ones).
func applyEntryInput(e *g.Entry, in EntryInput) {
	setValue(e, "Title", in.Title, false)
	setValue(e, "UserName", in.Username, false)
	setValue(e, "Password", in.Password, true)
	setValue(e, "URL", in.URL, false)
	setValue(e, "Notes", in.Notes, false)
	e.Tags = joinTags(in.Tags)
	if in.IconID != 0 || e.IconID == 0 {
		e.IconID = in.IconID
	}
	e.CustomIconUUID = parseUUID(in.CustomIconUUID)
	e.ForegroundColor = in.FGColor
	e.BackgroundColor = in.BGColor
	e.OverrideURL = in.OverrideURL
	if in.ExcludeFromReports {
		e.QualityCheck = &w.BoolWrapper{Bool: false}
	} else {
		e.QualityCheck = nil
	}
	if in.Expires {
		e.Times.Expires = w.NewBoolWrapper(true)
		if t, err := time.Parse(time.RFC3339, in.ExpiryTime); err == nil {
			tw := w.Now()
			tw.Time = t
			e.Times.ExpiryTime = &tw
		}
	} else {
		e.Times.Expires = w.NewBoolWrapper(false)
	}
	e.AutoType.Enabled = w.NewBoolWrapper(in.AutoTypeEnabled)
	e.AutoType.DefaultSequence = in.AutoTypeSequence
	e.AutoType.Associations = nil
	for _, a := range in.AutoTypeAssociations {
		e.AutoType.Associations = append(e.AutoType.Associations, g.AutoTypeAssociation{
			Window:            a.Window,
			KeystrokeSequence: a.Sequence,
		})
	}
	// custom attributes: keep standard, replace extras
	var vals []g.ValueData
	for _, v := range e.Values {
		if isStandardKey(v.Key) {
			vals = append(vals, v)
		}
	}
	for _, a := range in.Attributes {
		vals = append(vals, g.ValueData{
			Key: a.Key,
			Value: g.V{Content: a.Value, Protected: w.NewBoolWrapper(a.Protected)},
		})
	}
	e.Values = vals
}

func setValue(e *g.Entry, key, value string, protected bool) {
	for i := range e.Values {
		if e.Values[i].Key == key {
			e.Values[i].Value.Content = value
			e.Values[i].Value.Protected = w.NewBoolWrapper(protected)
			return
		}
	}
	e.Values = append(e.Values, g.ValueData{
		Key:   key,
		Value: g.V{Content: value, Protected: w.NewBoolWrapper(protected)},
	})
}

func touchModified(e *g.Entry) {
	now := w.Now()
	e.Times.LastModificationTime = &now
}

// pushHistory clones the current state of the entry into its history,
// applying the metadata limits (HistoryMaxItems / HistoryMaxSize).
func (s *Session) pushHistory(e *g.Entry) {
	clone := e.Clone()
	// keep only one snapshot per edit burst: KeePassXC stores each edit
	e.Histories = append(e.Histories, g.History{Entries: []g.Entry{clone}})
	s.truncateHistory(e)
}

func (s *Session) truncateHistory(e *g.Entry) {
	maxItems := int(s.DB.Content.Meta.HistoryMaxItems)
	maxSize := int(s.DB.Content.Meta.HistoryMaxSize)
	if maxItems > 0 && len(e.Histories) > maxItems {
		e.Histories = e.Histories[len(e.Histories)-maxItems:]
	}
	// size-based truncation (approximate: use history entry count of values)
	if maxSize > 0 {
		size := 0
		for _, h := range e.Histories {
			for _, he := range h.Entries {
				for _, v := range he.Values {
					size += len(v.Value.Content)
				}
			}
		}
		for size > maxSize && len(e.Histories) > 1 {
			h := e.Histories[0]
			for _, he := range h.Entries {
				for _, v := range he.Values {
					size -= len(v.Value.Content)
				}
			}
			e.Histories = e.Histories[1:]
		}
	}
}

// DuplicateEntry clones an entry into the same group: new UUID and fresh
// timestamps, but attachments, custom data (TOTP) and history are copied.
// The copy is inserted right after the original (KeePassXC behavior).
func (s *Session) DuplicateEntry(entryID string) (*EntryDetail, error) {
	e, grp, err := s.findEntry(entryID)
	if err != nil {
		return nil, err
	}
	dup := e.Clone()
	dup.UUID = g.NewUUID()
	now := w.Now()
	dup.Times.CreationTime = &now
	mnow := w.Now()
	dup.Times.LastModificationTime = &mnow
	// Locate by UUID (the pointer may shift if the slice is reallocated)
	// and insert the copy right after the original.
	idx := -1
	for i := range grp.Entries {
		if uuidString(grp.Entries[i].UUID) == entryID {
			idx = i
			break
		}
	}
	if idx < 0 {
		grp.Entries = append(grp.Entries, dup)
	} else {
		grp.Entries = append(grp.Entries, g.Entry{})
		copy(grp.Entries[idx+2:], grp.Entries[idx+1:])
		grp.Entries[idx+1] = dup
	}
	s.markDirty()
	return s.EntryDetail(uuidString(dup.UUID))
}

// DeleteEntry moves an entry to the recycle bin (or deletes permanently
// if the bin is disabled, the entry is already inside the bin, or force=true).
func (s *Session) DeleteEntry(entryID string, force bool) error {
	e, grp, err := s.findEntry(entryID)
	if err != nil {
		return err
	}
	bin := s.recycleBinGroup()
	if !force && s.DB.Content.Meta.RecycleBinEnabled.Bool && bin != nil && !s.isInside(grp, bin) {
		// recycleBinGroup() may have appended to root.Groups and reallocated
		// the slice: re-resolve the source group pointer before moving.
		if grp2, _, ok := s.findGroup(uuidString(grp.UUID)); ok {
			grp = grp2
		}
		if e2, _, err := s.findEntry(entryID); err == nil {
			e = e2
		}
		return s.moveEntryTo(e, grp, bin)
	}
	// permanent delete
	for i := range grp.Entries {
		if &grp.Entries[i] == e {
			grp.Entries = append(grp.Entries[:i], grp.Entries[i+1:]...)
			break
		}
	}
	s.addDeletedObject(e.UUID)
	s.markDirty()
	return nil
}

// RestoreEntry moves an entry from the recycle bin back to its previous
// parent group (falls back to root).
func (s *Session) RestoreEntry(entryID string) error {
	e, grp, err := s.findEntry(entryID)
	if err != nil {
		return err
	}
	bin := s.recycleBinGroup()
	if bin == nil || !s.isInside(grp, bin) {
		return errors.New("entry is not in the recycle bin")
	}
	var dest *g.Group
	if e.PreviousParentGroup != nil && !e.PreviousParentGroup.IsZero() {
		if dg, _, ok := s.findGroup(uuidString(*e.PreviousParentGroup)); ok {
			dest = dg
		}
	}
	if dest == nil && s.prevParents != nil {
		if pid, ok := s.prevParents[entryID]; ok {
			if dg, _, ok2 := s.findGroup(pid); ok2 {
				dest = dg
			}
		}
	}
	if dest == nil {
		dest = rootGroup(s)
	}
	return s.moveEntryTo(e, grp, dest)
}

func (s *Session) moveEntryTo(e *g.Entry, from, to *g.Group) error {
	for i := range from.Entries {
		if &from.Entries[i] == e {
			from.Entries = append(from.Entries[:i], from.Entries[i+1:]...)
			s.rememberParent(uuidString(e.UUID), uuidString(from.UUID))
			// PreviousParentGroup is a KDBX 4.1 feature; skip on older formats
			if s.isKDBX41() {
				e.PreviousParentGroup = fromUUIDPtr(from)
			}
			now := w.Now()
			e.Times.LocationChanged = &now
			to.Entries = append(to.Entries, *e)
			s.markDirty()
			return nil
		}
	}
	return errors.New("entry not found in source group")
}

func (s *Session) isKDBX41() bool {
	sig := s.DB.Header.Signature
	return sig != nil && sig.MajorVersion == 4 && sig.MinorVersion >= 1
}

func fromUUIDPtr(grp *g.Group) *g.UUID {
	u := grp.UUID
	return &u
}

// ---------- recycle bin ----------

// recycleBinGroup returns (creating it if needed) the recycle bin group.
func (s *Session) recycleBinGroup() *g.Group {
	meta := s.DB.Content.Meta
	if !meta.RecycleBinEnabled.Bool {
		return nil
	}
	if !meta.RecycleBinUUID.IsZero() {
		if grp, _, ok := s.findGroup(uuidString(meta.RecycleBinUUID)); ok {
			return grp
		}
	}
	// create it lazily under root, KeePassXC style
	root := rootGroup(s)
	bin := g.NewGroup()
	bin.Name = RecycleBinName
	bin.IconID = RecycleBinIconNumber
	bin.EnableSearching = w.NewNullableBoolWrapper(false)
	bin.EnableAutoType = w.NewNullableBoolWrapper(false)
	root.Groups = append(root.Groups, bin)
	meta.RecycleBinUUID = bin.UUID
	now := w.Now()
	meta.RecycleBinChanged = &now
	return &root.Groups[len(root.Groups)-1]
}

func (s *Session) isInside(grp, ancestor *g.Group) bool {
	if grp == ancestor {
		return true
	}
	// search ancestor subtree for grp
	var found bool
	var walk func(g2 *g.Group)
	walk = func(g2 *g.Group) {
		if found {
			return
		}
		if g2 == grp {
			found = true
			return
		}
		for i := range g2.Groups {
			walk(&g2.Groups[i])
		}
	}
	walk(ancestor)
	return found
}

// EmptyRecycleBin permanently deletes all entries and groups inside the bin.
func (s *Session) EmptyRecycleBin() error {
	bin := s.recycleBinGroup()
	if bin == nil {
		return nil
	}
	for _, e := range bin.Entries {
		s.addDeletedObject(e.UUID)
	}
	bin.Entries = nil
	for _, sub := range bin.Groups {
		s.deleteGroupObject(sub)
	}
	bin.Groups = nil
	s.markDirty()
	return nil
}

func (s *Session) deleteGroupObject(grp g.Group) {
	for _, e := range grp.Entries {
		s.addDeletedObject(e.UUID)
	}
	for _, sub := range grp.Groups {
		s.deleteGroupObject(sub)
	}
}

func (s *Session) addDeletedObject(u g.UUID) {
	now := w.Now()
	s.DB.Content.Root.DeletedObjects = append(s.DB.Content.Root.DeletedObjects, g.DeletedObjectData{
		UUID:         u,
		DeletionTime: &now,
	})
}

func (s *Session) markDirty() { s.Dirty = true }

func parseUUID(s string) g.UUID {
	if s == "" {
		return g.UUID{}
	}
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil || len(b) != 16 {
		return g.UUID{}
	}
	var u g.UUID
	copy(u[:], b)
	return u
}
