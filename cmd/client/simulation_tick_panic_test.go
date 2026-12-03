package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/sim"
)

func TestSimulationTickPanicPausesWorldAndRecordsDiagnostic(t *testing.T) {
	configRoot := t.TempDir()
	t.Setenv("APPDATA", configRoot)
	client := &Client{engine: sim.NewEngine()}

	if client.runSimulationTick(func() { panic("injected simulation failure") }) {
		t.Fatal("panicking simulation tick was reported as successful")
	}
	if !client.simulationTickFailed.Load() {
		t.Fatal("simulation failure was not retained by the client")
	}
	if !client.showPauseMenu {
		t.Fatal("client did not open the pause menu after a tick panic")
	}
	if !client.engine.IsPaused {
		t.Fatal("world simulation was not paused after a tick panic")
	}
	called := false
	if client.runSimulationTick(func() { called = true }) || called {
		t.Fatal("client continued simulation after the first tick panic")
	}
	logContents, err := os.ReadFile(filepath.Join(configRoot, "minecraft-go", "crash.log"))
	if err != nil {
		t.Fatalf("read crash log: %v", err)
	}
	for _, want := range []string{"singleplayer simulation tick", "injected simulation failure", "TestSimulationTickPanicPausesWorldAndRecordsDiagnostic"} {
		if !strings.Contains(string(logContents), want) {
			t.Errorf("crash log is missing %q: %s", want, logContents)
		}
	}
}
