package main

import (
	"os"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/render"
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
	if loadClientOperatorItemsTab() {
		t.Fatal("operator items tab should default to disabled")
	}
	if err := saveClientOperatorItemsTab(true); err != nil {
		t.Fatalf("save operator tab preference: %v", err)
	}
	if !loadClientOperatorItemsTab() {
		t.Fatal("operator tab preference did not persist")
	}
	if err := saveClientGUIScaleChoice(3); err != nil {
		t.Fatalf("update GUI scale preference: %v", err)
	}
	if !loadClientOperatorItemsTab() {
		t.Fatal("saving GUI scale discarded the operator tab preference")
	}
	path, err := clientOptionsPath()
	if err != nil {
		t.Fatalf("resolve options path: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("saved options file is missing: %v", err)
	}
}

func TestCreativeOperatorTabRequiresLocalCreativePlayerAndPreference(t *testing.T) {
	client := &Client{operatorItemsTab: true, allowCommands: true, isLocal: true, isCreative: true, screenState: ScreenPlaying}
	client.syncCreativeOperatorTabVisibility()
	if !render.CreativeOperatorTabEnabled() {
		t.Fatal("local creative player with preference enabled cannot see operator tab")
	}
	client.allowCommands = false
	client.syncCreativeOperatorTabVisibility()
	if render.CreativeOperatorTabEnabled() {
		t.Fatal("operator tab is visible when commands are disabled for the world")
	}
	client.allowCommands = true
	client.isLocal = false
	client.syncCreativeOperatorTabVisibility()
	if render.CreativeOperatorTabEnabled() {
		t.Fatal("remote player can see operator tab without server permission data")
	}
	client.isLocal, client.isCreative = true, false
	client.syncCreativeOperatorTabVisibility()
	if render.CreativeOperatorTabEnabled() {
		t.Fatal("non-creative player can see operator tab")
	}
	client.isCreative, client.operatorItemsTab = true, false
	client.syncCreativeOperatorTabVisibility()
	if render.CreativeOperatorTabEnabled() {
		t.Fatal("disabled operator tab preference was ignored")
	}
	render.SetCreativeOperatorTabEnabled(false)
}
