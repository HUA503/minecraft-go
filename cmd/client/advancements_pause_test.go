package main

import "testing"

func TestClosingAdvancementsOpenedFromPauseReturnsToPausedMenu(t *testing.T) {
	client := &Client{showAdvancementsGUI: true, advancementsFromPause: true}
	client.closeAdvancementsGUI()
	if client.showAdvancementsGUI || !client.showPauseMenu || client.advancementsFromPause {
		t.Fatalf("close from pause state: advancement=%v pause=%v origin=%v",
			client.showAdvancementsGUI, client.showPauseMenu, client.advancementsFromPause)
	}
}

func TestClosingAdvancementsOpenedInGameDoesNotPauseWorld(t *testing.T) {
	client := &Client{showAdvancementsGUI: true}
	client.closeAdvancementsGUI()
	if client.showAdvancementsGUI || client.showPauseMenu || client.advancementsFromPause {
		t.Fatalf("close in-game state: advancement=%v pause=%v origin=%v",
			client.showAdvancementsGUI, client.showPauseMenu, client.advancementsFromPause)
	}
}
