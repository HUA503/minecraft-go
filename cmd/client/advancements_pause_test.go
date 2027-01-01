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

func TestClosingOptionsOpenedFromPauseReturnsToPausedMenu(t *testing.T) {
	client := &Client{screenState: ScreenOptions, optionsFromPause: true}
	client.closeOptionsScreen()
	if client.screenState != ScreenPlaying || !client.showPauseMenu || client.optionsFromPause {
		t.Fatalf("close from pause options: screen=%v pause=%v origin=%v",
			client.screenState, client.showPauseMenu, client.optionsFromPause)
	}
}

func TestClosingOptionsOpenedFromTitleReturnsToTitle(t *testing.T) {
	client := &Client{screenState: ScreenOptions}
	client.closeOptionsScreen()
	if client.screenState != ScreenTitle || client.showPauseMenu || client.optionsFromPause {
		t.Fatalf("close title options: screen=%v pause=%v origin=%v",
			client.screenState, client.showPauseMenu, client.optionsFromPause)
	}
}
