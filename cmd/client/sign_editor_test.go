package main

import "testing"

func TestSignEditorRuneInputSupportsUnicodeAndBackspace(t *testing.T) {
	client := &Client{isSignEditorOpen: true}
	if !client.handleSignEditorRune('你') || !client.handleSignEditorRune('好') {
		t.Fatal("sign editor did not consume character input")
	}
	if got := client.signEditorLines[0]; got != "你好" {
		t.Fatalf("unicode sign text = %q", got)
	}
	client.handleSignEditorRune('\b')
	if got := client.signEditorLines[0]; got != "你" {
		t.Fatalf("backspace left %q", got)
	}
}

func TestSignEditorRuneInputBoundsLinesAndIgnoresControlCharacters(t *testing.T) {
	client := &Client{isSignEditorOpen: true}
	for index := 0; index < 384; index++ {
		client.handleSignEditorRune('x')
	}
	client.handleSignEditorRune('y')
	client.handleSignEditorRune('\n')
	if got := len([]rune(client.signEditorLines[0])); got != 384 {
		t.Fatalf("line length = %d, want 384", got)
	}
	if client.signEditorLines[1] != "" {
		t.Fatalf("newline unexpectedly modified another line: %q", client.signEditorLines[1])
	}
}
