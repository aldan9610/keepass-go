//go:build windows

package autotype

import (
	"fmt"
	"syscall"
	"time"
	"unsafe"
)

// sendInputExecutor injects keystrokes through the Win32 SendInput API
// (KEYEVENTF_UNICODE for text); no cgo required.
type sendInputExecutor struct{}

func newPlatformExecutor() Executor { return sendInputExecutor{} }

func (sendInputExecutor) Delay(ms int) {
	if ms > 0 {
		time.Sleep(time.Duration(ms) * time.Millisecond)
	}
}

const (
	inputKeyboard      = 1
	keyEventfUnicode   = 0x0004
	keyEventfKeyUp     = 0x0002
)

var (
	user32        = syscall.NewLazyDLL("user32.dll")
	procSendInput = user32.NewProc("SendInput")
)

type keybdInput struct {
	wVK, wScan uint16
	dwFlags    uint32
	time       uint32
	dwExtra    uintptr
}

// input mirrors the Win32 INPUT struct; the trailing padding keeps the
// stride at 40 bytes on x64 so []input matches the MOUSEINPUT union size.
type input struct {
	typ uint32
	_   uint32
	ki  keybdInput
	_   [8]byte
}

var virtualKeys = map[string]uint16{
	"tab": 0x09, "enter": 0x0D, "escape": 0x1B, "space": 0x20,
	"up": 0x26, "down": 0x28, "left": 0x25, "right": 0x27,
	"home": 0x24, "end": 0x23, "pageup": 0x21, "pagedown": 0x22,
	"insert": 0x2D, "delete": 0x2E, "backspace": 0x08, "capslock": 0x14,
	"shift": 0x10, "ctrl": 0x11, "alt": 0x12, "win": 0x5B,
}

func (sendInputExecutor) Text(s string) error {
	for _, r := range s {
		switch r {
		case '\r', '\n':
			if err := pressKey(0x0D); err != nil {
				return err
			}
			continue
		case '\t':
			if err := pressKey(0x09); err != nil {
				return err
			}
			continue
		}
		if err := sendUnicode(uint16(r)); err != nil {
			return err
		}
	}
	return nil
}

func (sendInputExecutor) Key(name string) error {
	if literals[name] != "" {
		return sendInputExecutor{}.Text(literals[name])
	}
	vk, ok := virtualKeys[name]
	if !ok {
		return fmt.Errorf("unsupported key: %s", name)
	}
	return pressKey(vk)
}

// literal-character tokens ({PLUS}, {AT}, ...) type themselves as text.
var literals = map[string]string{
	"plus": "+", "at": "@", "caret": "^", "percent": "%", "tilde": "~",
	"lbrace": "{", "rbrace": "}", "lparen": "(", "rparen": ")",
}

func sendOne(in input) error {
	ret, _, err := procSendInput.Call(1, uintptr(unsafe.Pointer(&in)), uintptr(unsafe.Sizeof(in)))
	if ret == 0 {
		return fmt.Errorf("SendInput failed: %v", err)
	}
	return nil
}

func sendUnicode(r uint16) error {
	if err := sendOne(input{typ: inputKeyboard, ki: keybdInput{wScan: r, dwFlags: keyEventfUnicode}}); err != nil {
		return err
	}
	return sendOne(input{typ: inputKeyboard, ki: keybdInput{wScan: r, dwFlags: keyEventfUnicode | keyEventfKeyUp}})
}

func pressKey(vk uint16) error {
	if err := sendOne(input{typ: inputKeyboard, ki: keybdInput{wVK: vk}}); err != nil {
		return err
	}
	return sendOne(input{typ: inputKeyboard, ki: keybdInput{wVK: vk, dwFlags: keyEventfKeyUp}})
}
