package autotype

import "testing"

func TestParseDefaultSequence(t *testing.T) {
	vars := EntryVars("T", "user", "pw", "https://x", "n")
	acts := Parse(DefaultSequence, vars)
	want := []Action{
		{Type: "text", Text: "user"},
		{Type: "key", Key: "tab"},
		{Type: "text", Text: "pw"},
		{Type: "key", Key: "enter"},
	}
	if len(acts) != len(want) {
		t.Fatalf("got %d actions: %+v", len(acts), acts)
	}
	for i := range want {
		if acts[i] != want[i] {
			t.Fatalf("action %d: got %+v want %+v", i, acts[i], want[i])
		}
	}
}

func TestParseDelayAndLiteral(t *testing.T) {
	acts := Parse("hi{DELAY 50}{F5}", map[string]string{})
	if acts[0] != (Action{Type: "text", Text: "hi"}) {
		t.Fatalf("literal: %+v", acts[0])
	}
	if acts[1] != (Action{Type: "delay", Millis: 50}) {
		t.Fatalf("delay: %+v", acts[1])
	}
	// unknown tokens stay literal like KeePassXC
	if acts[2] != (Action{Type: "text", Text: "{F5}"}) {
		t.Fatalf("unknown: %+v", acts[2])
	}
}

func TestParseModifiers(t *testing.T) {
	acts := Parse("^a~", nil)
	if acts[0].Key != "ctrl" || acts[1].Text != "a" || acts[2].Key != "enter" {
		t.Fatalf("modifiers: %+v", acts)
	}
}
