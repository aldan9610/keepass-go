// Package autotype implements KeePassXC-compatible Auto-Type sequence parsing.
// Execution requires OS keyboard injection, available only on some platforms;
// Parse works everywhere and is unit-testable.
package autotype

import (
	"fmt"
	"strings"
	"time"
)

// Action is one parsed step of an Auto-Type sequence.
type Action struct {
	Type   string // "text", "key", "delay"
	Text   string // literal text for Type=="text"
	Key    string // normalized key name for Type=="key"
	Millis int    // delay duration for Type=="delay"
}

// DefaultSequence is KeePassXC's default: username TAB password ENTER.
const DefaultSequence = "{USERNAME}{TAB}{PASSWORD}{ENTER}"

var keyAliases = map[string]string{
	"TAB": "tab", "ENTER": "enter", "RETURN": "enter", "ESCAPE": "escape",
	"ESC": "escape", "SPACE": "space", "UP": "up", "DOWN": "down",
	"LEFT": "left", "RIGHT": "right", "HOME": "home", "END": "end",
	"PGUP": "pageup", "PGDN": "pagedown", "INSERT": "insert",
	"INS": "insert", "DELETE": "delete", "DEL": "delete",
	"BACKSPACE": "backspace", "BS": "backspace", "BKSP": "backspace",
	"CAPSLOCK": "capslock", "PLUS": "plus", "AT": "at", "CARET": "caret",
	"PERCENT": "percent", "TILDE": "tilde", "LEFTBRACE": "lbrace",
	"RIGHTBRACE": "rbrace", "LEFTPAREN": "lparen", "RIGHTPAREN": "rparen",
}

// ParseToken expands one {TOKEN}. Placeholders resolve from vars;
// unknown tokens become literal text (KeePassXC behavior).
func ParseToken(token string, vars map[string]string) []Action {
	name := strings.ToUpper(token)
	if strings.HasPrefix(name, "DELAY ") {
		var ms int
		if _, err := fmt.Sscanf(token[6:], "%d", &ms); err == nil {
			return []Action{{Type: "delay", Millis: ms}}
		}
	}
	if strings.HasPrefix(name, "S:") {
		return []Action{{Type: "text", Text: strings.TrimPrefix(token, "S:")}}
	}
	if v, ok := vars[name]; ok {
		return []Action{{Type: "text", Text: v}}
	}
	if k, ok := keyAliases[name]; ok {
		return []Action{{Type: "key", Key: k}}
	}
	return []Action{{Type: "text", Text: "{" + token + "}"}}
}

// Parse converts a full sequence into actions, resolving placeholders.
func Parse(sequence string, vars map[string]string) []Action {
	var out []Action
	i := 0
	for i < len(sequence) {
		c := sequence[i]
		if c == '{' {
			if end := strings.IndexByte(sequence[i:], '}'); end >= 0 {
				out = append(out, ParseToken(sequence[i+1:i+end], vars)...)
				i += end + 1
				continue
			}
		}
		switch c {
		case '+':
			out = append(out, Action{Type: "key", Key: "shift"})
			i++
			continue
		case '^':
			out = append(out, Action{Type: "key", Key: "ctrl"})
			i++
			continue
		case '%':
			out = append(out, Action{Type: "key", Key: "alt"})
			i++
			continue
		case '~':
			out = append(out, Action{Type: "key", Key: "enter"})
			i++
			continue
		}
		j := i
		for j < len(sequence) && strings.IndexByte("{+^%~", sequence[j]) < 0 {
			j++
		}
		out = append(out, Action{Type: "text", Text: sequence[i:j]})
		i = j
	}
	return out
}

// Executor receives parsed actions; platform backends implement it.
type Executor interface {
	Text(s string) error
	Key(name string) error
	Delay(ms int)
}

// Execute runs parsed actions against an executor.
func Execute(actions []Action, ex Executor) error {
	for _, a := range actions {
		switch a.Type {
		case "text":
			if err := ex.Text(a.Text); err != nil {
				return err
			}
		case "key":
			if err := ex.Key(a.Key); err != nil {
				return err
			}
		case "delay":
			ex.Delay(a.Millis)
		}
	}
	return nil
}

type noopExecutor struct{}

func (noopExecutor) Text(string) error { return nil }
func (noopExecutor) Key(string) error  { return nil }
func (noopExecutor) Delay(ms int) {
	time.Sleep(time.Duration(ms) * time.Millisecond)
}

// NewExecutor returns the platform executor (noop where injection is unsupported).
func NewExecutor() Executor { return noopExecutor{} }

// EntryVars builds the placeholder map from entry fields.
func EntryVars(title, username, password, url, notes string) map[string]string {
	return map[string]string{
		"TITLE": title, "USERNAME": username, "PASSWORD": password,
		"URL": url, "NOTES": notes,
	}
}
