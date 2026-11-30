package db

import (
	"bytes"
	"encoding/base32"
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	g "github.com/tobischo/gokeepasslib/v3"
	w "github.com/tobischo/gokeepasslib/v3/wrappers"
)

// KeePassXC-compatible CSV export/import of every entry in the database.
// Columns follow KeePassXC's export order; timestamps are RFC 3339 and the
// TOTP column carries the otpauth:// URI (re-importable both ways).

var csvColumns = []string{"Group", "Title", "Username", "Password", "URL", "Notes", "TOTP", "Icon", "Last Modified", "Created"}

// ---------- export ----------

// ExportCSV renders every entry of the database (recursively, recycle bin
// included) as RFC 4180 CSV.
func (s *Session) ExportCSV() ([]byte, error) {
	var rows [][]string
	var walk func(grp *g.Group, path string)
	walk = func(grp *g.Group, path string) {
		for i := range grp.Entries {
			rows = append(rows, s.csvRow(&grp.Entries[i], path))
		}
		for i := range grp.Groups {
			child := &grp.Groups[i]
			walk(child, path+"/"+child.Name)
		}
	}
	walk(rootGroup(s), "/")

	var buf bytes.Buffer
	cw := csv.NewWriter(&buf)
	if err := cw.Write(csvColumns); err != nil {
		return nil, err
	}
	if err := cw.WriteAll(rows); err != nil {
		return nil, err
	}
	cw.Flush()
	if err := cw.Error(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (s *Session) csvRow(e *g.Entry, path string) []string {
	totp := ""
	if c := GetTOTPConfig(e); c != nil {
		totp = BuildOtpAuthURI(c, e.GetContent("UserName"))
	}
	return []string{
		path,
		e.GetTitle(),
		e.GetContent("UserName"),
		e.GetPassword(),
		e.GetContent("URL"),
		e.GetContent("Notes"),
		totp,
		strconv.FormatInt(e.IconID, 10),
		formatCSVTime(e.Times.LastModificationTime),
		formatCSVTime(e.Times.CreationTime),
	}
}

func formatCSVTime(t *w.TimeWrapper) string {
	if t == nil {
		return ""
	}
	return t.Time.Format(time.RFC3339)
}

// ---------- import ----------

// CSVMapping holds the column index of each target field (-1 = unmapped).
type CSVMapping struct {
	Group    int `json:"group"`
	Title    int `json:"title"`
	Username int `json:"username"`
	Password int `json:"password"`
	URL      int `json:"url"`
	Notes    int `json:"notes"`
	TOTP     int `json:"totp"`
	Icon     int `json:"icon"`
}

// ImportResult summarizes an import run.
type ImportResult struct {
	Created int      `json:"created"`
	Skipped int      `json:"skipped"`
	Errors  []string `json:"errors,omitempty"`
}

// ParseCSVFile reads a CSV file (BOM-tolerant, variable column count) and
// returns its header and rows (rows are padded to the header length).
func ParseCSVFile(path string) ([]string, [][]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, fmt.Errorf("cannot read file: %w", err)
	}
	text := strings.TrimPrefix(string(data), "\uFEFF")
	cr := csv.NewReader(strings.NewReader(text))
	cr.FieldsPerRecord = -1
	records, err := cr.ReadAll()
	if err != nil {
		return nil, nil, fmt.Errorf("invalid CSV: %w", err)
	}
	if len(records) == 0 {
		return nil, nil, fmt.Errorf("CSV file is empty")
	}
	header := records[0]
	rows := make([][]string, 0, len(records)-1)
	for _, r := range records[1:] {
		if len(r) < len(header) {
			padded := make([]string, len(header))
			copy(padded, r)
			r = padded
		}
		rows = append(rows, r)
	}
	return header, rows, nil
}

// GuessCSVMapping maps common KeePassXC/KeePass1 column headers to fields
// (first match wins, case-insensitive, -1 when absent).
func GuessCSVMapping(header []string) CSVMapping {
	m := CSVMapping{Group: -1, Title: -1, Username: -1, Password: -1,
		URL: -1, Notes: -1, TOTP: -1, Icon: -1}
	assign := map[string]*int{
		"group": &m.Group, "title": &m.Title, "username": &m.Username,
		"password": &m.Password, "url": &m.URL, "notes": &m.Notes,
		"totp": &m.TOTP, "icon": &m.Icon,
	}
	patterns := map[string][]string{
		"group":    {"group", "path", "folder"},
		"title":    {"title", "account", "entry"},
		"username": {"username", "user name", "login name", "login", "user"},
		"password": {"password"},
		"url":      {"url", "website", "web site"},
		"notes":    {"notes", "comment", "comments"},
		"totp":     {"totp", "otp", "2fa"},
		"icon":     {"icon"},
	}
	done := map[string]bool{}
	for i, col := range header {
		low := strings.ToLower(strings.TrimSpace(col))
		for key, names := range patterns {
			if done[key] {
				continue
			}
			for _, n := range names {
				if low == n {
					*assign[key] = i
					done[key] = true
					break
				}
			}
		}
	}
	return m
}

// ImportCSVFile parses a CSV file and imports its entries into the session.
func (s *Session) ImportCSVFile(path string, m CSVMapping) (*ImportResult, error) {
	header, rows, err := ParseCSVFile(path)
	if err != nil {
		return nil, err
	}
	return s.ImportCSV(header, rows, m)
}

// ImportCSV creates the groups referenced by the Group column and imports
// every mapped row as an entry.
func (s *Session) ImportCSV(header []string, rows [][]string, m CSVMapping) (*ImportResult, error) {
	if m.Title < 0 && m.Username < 0 && m.Password < 0 {
		return nil, fmt.Errorf("mapping must select at least title, username or password")
	}
	_ = header // rows are padded to the header length by ParseCSVFile
	res := &ImportResult{}
	seen := map[string]string{} // group path -> group id

	getGroup := func(path string) (string, error) {
		if id, ok := seen[path]; ok {
			return id, nil
		}
		cur := uuidString(rootGroup(s).UUID)
		for _, seg := range strings.Split(path, "/") {
			seg = strings.TrimSpace(seg)
			if seg == "" {
				continue // leading slash, empty segments
			}
			cur = s.findOrCreateGroup(cur, seg)
		}
		seen[path] = cur
		return cur, nil
	}

	for ri, row := range rows {
		if len(row) <= m.Title && len(row) <= m.Username && len(row) <= m.Password {
			res.Skipped++
			continue
		}
		cell := func(idx int) string {
			if idx < 0 || idx >= len(row) {
				return ""
			}
			return strings.TrimSpace(row[idx])
		}
		title, username, password := cell(m.Title), cell(m.Username), cell(m.Password)
		if title == "" && username == "" && password == "" {
			res.Skipped++
			continue
		}
		icon := int64(0)
		if v := cell(m.Icon); v != "" {
			if n, err := strconv.ParseInt(v, 10, 64); err == nil {
				icon = n
			}
		}
		in := EntryInput{
			Title:    title,
			Username: username,
			Password: password,
			URL:      cell(m.URL),
			Notes:    cell(m.Notes),
			IconID:   icon,
			Tags:     []string{},
			AutoTypeEnabled: true,
		}
		groupID := uuidString(rootGroup(s).UUID)
		if m.Group >= 0 {
			path := cell(m.Group)
			if path != "" && path != "/" {
				gid, err := getGroup(path)
				if err != nil {
					res.Errors = append(res.Errors, fmt.Sprintf("row %d: %v", ri+2, err))
					continue
				}
				groupID = gid
			}
		}
		d, err := s.CreateEntry(groupID, in)
		if err != nil {
			res.Errors = append(res.Errors, fmt.Sprintf("row %d: %v", ri+2, err))
			continue
		}
		if m.TOTP >= 0 {
			if raw := cell(m.TOTP); raw != "" {
				if c := parseCSVTotp(raw); c != nil {
					if err := s.SetTOTP(d.ID, *c); err != nil {
						res.Errors = append(res.Errors, fmt.Sprintf("row %d: totp: %v", ri+2, err))
					}
				} else {
					res.Errors = append(res.Errors, fmt.Sprintf("row %d: unrecognized TOTP value", ri+2))
				}
			}
		}
		res.Created++
	}
	s.markDirty()
	return res, nil
}

// parseCSVTotp accepts an otpauth:// URI, a KeeOtp key=... string or a raw
// base32 secret.
func parseCSVTotp(raw string) *TotpConfig {
	if strings.HasPrefix(strings.ToLower(raw), "otpauth://") {
		return parseOtpAuthURI(raw)
	}
	if strings.Contains(raw, "key=") {
		return parseKeeOtp(raw)
	}
	secret := strings.ToUpper(strings.ReplaceAll(raw, " ", ""))
	if _, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(
		strings.TrimRight(secret, "=")); err != nil || secret == "" {
		return nil
	}
	return &TotpConfig{Secret: secret, Algorithm: "SHA1", Digits: 6, Period: 30}
}

// findOrCreateGroup returns the child of parent named name (case-insensitive),
// creating it when missing.
func (s *Session) findOrCreateGroup(parentID, name string) string {
	parent, _, ok := s.findGroup(parentID)
	if !ok {
		return parentID
	}
	for i := range parent.Groups {
		if strings.EqualFold(parent.Groups[i].Name, name) {
			return uuidString(parent.Groups[i].UUID)
		}
	}
	node, err := s.CreateGroup(parentID, GroupInput{Name: name})
	if err != nil {
		return parentID
	}
	return node.ID
}
