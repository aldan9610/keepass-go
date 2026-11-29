package db

import (
	"encoding/base64"
	"time"

	g "github.com/tobischo/gokeepasslib/v3"
	w "github.com/tobischo/gokeepasslib/v3/wrappers"
)

// GroupNode is the JSON shape of a group tree node.
type GroupNode struct {
	ID        string      `json:"id"`
	Name      string      `json:"name"`
	Notes     string      `json:"notes"`
	IconID    int64       `json:"iconId"`
	CustomIconUUID string  `json:"customIconUuid,omitempty"`
	Expanded  bool        `json:"expanded"`
	Entries   int         `json:"entries"`     // direct entries count
	AllEntries int        `json:"allEntries"`  // recursive count
	IsRecycleBin bool     `json:"isRecycleBin"`
	Children  []*GroupNode `json:"children,omitempty"`
}

// EntryRow is the JSON shape of one row in the entry table.
type EntryRow struct {
	ID          string   `json:"id"`
	GroupID     string   `json:"groupId"`
	GroupPath   string   `json:"groupPath"`
	Title       string   `json:"title"`
	Username    string   `json:"username"`
	Password    string   `json:"password"` // frontend decides to hide
	URL         string   `json:"url"`
	Notes       string   `json:"notes"`
	Tags        []string `json:"tags"`
	IconID      int64    `json:"iconId"`
	CustomIconUUID string `json:"customIconUuid,omitempty"`
	FGColor     string   `json:"fgColor,omitempty"`
	BGColor     string   `json:"bgColor,omitempty"`
	Expires     bool     `json:"expires"`
	ExpiryTime  string   `json:"expiryTime,omitempty"` // RFC3339
	Expired     bool     `json:"expired"`
	Created     string   `json:"created"`
	Modified    string   `json:"modified"`
	Accessed    string   `json:"accessed"`
	UsageCount  int64    `json:"usageCount"`
	HasAttachments bool  `json:"hasAttachments"`
	HasTOTP     bool     `json:"hasTotp"`
	AutoTypeEnabled bool `json:"autoTypeEnabled"`
	AutoTypeSequence string `json:"autoTypeSequence"`
}

// EntryDetail is the full entry for the edit dialog (adds custom attributes,
// attachments metadata, autotype associations and history count).
type EntryDetail struct {
	EntryRow
	Attributes  []EntryAttribute    `json:"attributes"`
	Attachments []AttachmentInfo    `json:"attachments"`
	AutoTypeAssociations []AutoTypeAssoc `json:"autoTypeAssociations"`
	HistoryCount int                `json:"historyCount"`
	OverrideURL string              `json:"overrideUrl"`
	ExcludeFromReports bool         `json:"excludeFromReports"`
}

type EntryAttribute struct {
	Key      string `json:"key"`
	Value    string `json:"value"`
	Protected bool  `json:"protected"`
}

type AttachmentInfo struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Size int    `json:"size"`
}

type AutoTypeAssoc struct {
	Window   string `json:"window"`
	Sequence string `json:"sequence"`
}

// HistoryItem is one history snapshot shown in the History tab.
type HistoryItem struct {
	Index    int    `json:"index"`
	Title    string `json:"title"`
	Username string `json:"username"`
	Password string `json:"password"`
	URL      string `json:"url"`
	Notes    string `json:"notes"`
	Modified string `json:"modified"`
}

// CustomIcon carries a base64 PNG for custom icons.
type CustomIcon struct {
	UUID string `json:"uuid"`
	Data string `json:"data"` // base64 PNG
	Name string `json:"name,omitempty"`
}

// DBInfo describes an open database (for tabs and the title bar).
type DBInfo struct {
	ID          string `json:"id"`
	FileName    string `json:"fileName"`
	Path        string `json:"path"`
	Version     string `json:"version"`
	Name        string `json:"name"`        // metadata DatabaseName
	Description string `json:"description"`
	Dirty       bool   `json:"dirty"`
	RecycleBinEnabled bool `json:"recycleBinEnabled"`
}

// ---------- helpers ----------

func uuidString(u g.UUID) string {
	if u.IsZero() {
		return ""
	}
	return base64.StdEncoding.EncodeToString(u[:])
}

func timeString(t *w.TimeWrapper) string {
	if t == nil || t.Time.IsZero() {
		return ""
	}
	return t.Time.Format(time.RFC3339)
}

func (s *Session) findGroup(id string) (*g.Group, *g.Group, bool) {
	// returns (group, parent, found); parent nil for root
	var target, parent *g.Group
	root := &s.DB.Content.Root.Groups[0]
	if uuidString(root.UUID) == id {
		return root, nil, true
	}
	var walk func(grp, par *g.Group) bool
	walk = func(grp, par *g.Group) bool {
		for i := range grp.Groups {
			c := &grp.Groups[i]
			if uuidString(c.UUID) == id {
				target, parent = c, grp
				return true
			}
			if walk(c, grp) {
				return true
			}
		}
		return false
	}
	walk(root, nil)
	return target, parent, target != nil
}

func countEntries(grp *g.Group) int {
	n := len(grp.Entries)
	for i := range grp.Groups {
		n += countEntries(&grp.Groups[i])
	}
	return n
}

// buildGroupNode converts a gokeepasslib group to the JSON tree shape.
func buildGroupNode(grp *g.Group, recycleBinUUID string) *GroupNode {
	node := &GroupNode{
		ID:        uuidString(grp.UUID),
		Name:      grp.Name,
		Notes:     grp.Notes,
		IconID:    grp.IconID,
		CustomIconUUID: uuidString(grp.CustomIconUUID),
		Expanded:  grp.IsExpanded.Bool,
		Entries:   len(grp.Entries),
		AllEntries: countEntries(grp),
		IsRecycleBin: uuidString(grp.UUID) == recycleBinUUID && recycleBinUUID != "",
	}
	for i := range grp.Groups {
		node.Children = append(node.Children, buildGroupNode(&grp.Groups[i], recycleBinUUID))
	}
	return node
}

func entryRow(e *g.Entry, groupPath string) EntryRow {
	times := e.Times
	row := EntryRow{
		ID:      uuidString(e.UUID),
		GroupID: "", // filled by caller
		GroupPath: groupPath,
		Title:   e.GetTitle(),
		Username: e.GetContent("UserName"),
		Password: e.GetPassword(),
		URL:     e.GetContent("URL"),
		Notes:   e.GetContent("Notes"),
		IconID:  e.IconID,
		CustomIconUUID: uuidString(e.CustomIconUUID),
		FGColor: e.ForegroundColor,
		BGColor: e.BackgroundColor,
		Expires: times.Expires.Bool,
		ExpiryTime: timeString(times.ExpiryTime),
		Created: timeString(times.CreationTime),
		Modified: timeString(times.LastModificationTime),
		Accessed: timeString(times.LastAccessTime),
		UsageCount: times.UsageCount,
		HasAttachments: len(e.Binaries) > 0,
		HasTOTP: entryHasTOTP(e),
		AutoTypeEnabled: e.AutoType.Enabled.Bool,
		AutoTypeSequence: e.AutoType.DefaultSequence,
	}
	row.Expired = row.Expires && times.ExpiryTime != nil && !times.ExpiryTime.Time.After(time.Now())
	row.Tags = splitTags(e.Tags)
	return row
}

func entryHasTOTP(e *g.Entry) bool {
	if e.GetContent("otp") != "" {
		return true
	}
	if e.GetContent("TOTP Seed") != "" {
		return true
	}
	if e.GetContent("TimeOtp-Secret-Base32") != "" {
		return true
	}
	return false
}

func splitTags(s string) []string {
	if s == "" {
		return nil
	}
	var out []string
	cur := ""
	for _, r := range s {
		if r == ';' || r == ',' {
			if cur != "" {
				out = append(out, cur)
			}
			cur = ""
			continue
		}
		cur += string(r)
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}

func joinTags(tags []string) string {
	out := ""
	for i, t := range tags {
		if i > 0 {
			out += ";"
		}
		out += t
	}
	return out
}
