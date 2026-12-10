package main

import (
	"os"
	"testing"
)

func TestClientGUIScaleChoicePersists(t *testing.T) {
	configRoot := t.TempDir()
	setTestUserConfigDir(t, configRoot)
	want := 2
	if err := saveClientGUIScaleChoice(want); err != nil {
		t.Fatalf("save GUI scale preference: %v", err)
	}
	if got := loadClientGUIScaleChoice(); got != want {
		t.Fatalf("loaded GUI scale = %d, want %d", got, want)
	}
	path, err := clientOptionsPath()
	if err != nil {
		t.Fatalf("resolve options path: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("saved options file is missing: %v", err)
	}
}
