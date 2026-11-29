package db

import (
	"fmt"

	g "github.com/tobischo/gokeepasslib/v3"
	w "github.com/tobischo/gokeepasslib/v3/wrappers"
)

// Attachment data ops. KDBX 3.1 stores binaries in Meta.Binaries (XML pool),
// KDBX 4 in Content.InnerHeader.Binaries. gokeepasslib's Binaries.Add handles
// deduplication; references are per entry.

// AddAttachment attaches bytes to an entry under a name.
func (s *Session) AddAttachment(entryID, name string, data []byte) error {
	e, _, err := s.findEntry(entryID)
	if err != nil {
		return err
	}
	binaries := s.binaries()
	b := binaries.Add(data)
	ref := b.CreateReference(name)
	e.Binaries = append(e.Binaries, ref)
	touchModified(e)
	s.markDirty()
	return nil
}

// GetAttachment returns the content of one attachment.
func (s *Session) GetAttachment(entryID string, refID int) ([]byte, error) {
	e, _, err := s.findEntry(entryID)
	if err != nil {
		return nil, err
	}
	for _, br := range e.Binaries {
		if br.Value.ID == refID {
			b := s.DB.FindBinary(refID)
			if b == nil {
				return nil, fmt.Errorf("binary %d not found", refID)
			}
			return b.GetContentBytes()
		}
	}
	return nil, fmt.Errorf("attachment %d not found on entry", refID)
}

// DeleteAttachment removes a reference from an entry.
func (s *Session) DeleteAttachment(entryID string, refID int) error {
	e, _, err := s.findEntry(entryID)
	if err != nil {
		return err
	}
	var out []g.BinaryReference
	for _, br := range e.Binaries {
		if br.Value.ID != refID {
			out = append(out, br)
		}
	}
	e.Binaries = out
	touchModified(e)
	s.markDirty()
	return nil
}

func (s *Session) binaries() *g.Binaries {
	if s.DB.Content.InnerHeader != nil {
		return &s.DB.Content.InnerHeader.Binaries
	}
	return &s.DB.Content.Meta.Binaries
}

// ---------- custom icons ----------

// AddCustomIcon registers a PNG and returns its UUID (base64).
func (s *Session) AddCustomIcon(data []byte, name string) (string, error) {
	// dedupe by content
	encoded := base64Std(data)
	for _, ci := range s.DB.Content.Meta.CustomIcons {
		if ci.Data == encoded {
			return uuidString(ci.UUID), nil
		}
	}
	u := g.NewUUID()
	now := w.Now()
	s.DB.Content.Meta.CustomIcons = append(s.DB.Content.Meta.CustomIcons, g.CustomIcon{
		UUID:   u,
		Data:   encoded,
		Name:   name,
		LastModificationTime: &now,
	})
	s.markDirty()
	return uuidString(u), nil
}

// CustomIcons returns all custom icons (base64 PNG) for the icon picker.
func (s *Session) CustomIcons() []CustomIcon {
	var out []CustomIcon
	for _, ci := range s.DB.Content.Meta.CustomIcons {
		out = append(out, CustomIcon{
			UUID: uuidString(ci.UUID),
			Data: ci.Data,
			Name: ci.Name,
		})
	}
	return out
}
