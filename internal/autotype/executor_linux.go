//go:build linux

package autotype

import (
	"fmt"
	"os/exec"
	"time"
)

// xdotoolExecutor injects keystrokes through xdotool (X11; on Wayland it
// works through XWayland for windows that accept synthetic events).
type xdotoolExecutor struct{}

func newPlatformExecutor() Executor { return xdotoolExecutor{} }

func (xdotoolExecutor) Delay(ms int) {
	if ms > 0 {
		time.Sleep(time.Duration(ms) * time.Millisecond)
	}
}

var xdotoolKeys = map[string]string{
	"tab": "Tab", "enter": "Return", "escape": "Escape", "space": "space",
	"up": "Up", "down": "Down", "left": "Left", "right": "Right",
	"home": "Home", "end": "End", "pageup": "Page_Up", "pagedown": "Page_Down",
	"insert": "Insert", "delete": "Delete", "backspace": "BackSpace",
	"capslock": "Caps_Lock", "shift": "shift", "ctrl": "ctrl", "alt": "alt",
	"win": "super",
}

func (xdotoolExecutor) Text(s string) error {
	if err := checkXdotool(); err != nil {
		return err
	}
	out, err := exec.Command("xdotool", "type", "--clearmodifiers", "--", s).CombinedOutput()
	if err != nil {
		return fmt.Errorf("xdotool type: %v: %s", err, out)
	}
	return nil
}

func (xdotoolExecutor) Key(name string) error {
	if err := checkXdotool(); err != nil {
		return err
	}
	// KeePassXC's {PLUS}/{AT}/... tokens produce literal characters.
	switch name {
	case "plus", "at", "caret", "percent", "tilde", "lbrace", "rbrace", "lparen", "rparen":
		literals := map[string]string{
			"plus": "+", "at": "@", "caret": "^", "percent": "%", "tilde": "~",
			"lbrace": "{", "rbrace": "}", "lparen": "(", "rparen": ")",
		}
		return xdotoolExecutor{}.Text(literals[name])
	}
	key, ok := xdotoolKeys[name]
	if !ok {
		return fmt.Errorf("unsupported key: %s", name)
	}
	out, err := exec.Command("xdotool", "key", "--clearmodifiers", key).CombinedOutput()
	if err != nil {
		return fmt.Errorf("xdotool key %s: %v: %s", key, err, out)
	}
	return nil
}

func checkXdotool() error {
	if _, err := exec.LookPath("xdotool"); err != nil {
		return fmt.Errorf("xdotool not found: install xdotool to use Auto-Type (X11 or XWayland)")
	}
	return nil
}
