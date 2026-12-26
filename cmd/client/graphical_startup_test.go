package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/HUA503/minecraft-go/pkg/render"
)

func TestGraphicalWindowCreationFailureDoesNotFallBackToCLI(t *testing.T) {
	configRoot := t.TempDir()
	setTestUserConfigDir(t, configRoot)

	client := &Client{username: "Test", isLocal: true}
	wantErr := errors.New("native window unavailable")
	gotErr := runGraphicalWindowWithFactory(client, 800, 600, func(string, int, int) (*render.Window, error) {
		return nil, wantErr
	})
	if !errors.Is(gotErr, wantErr) {
		t.Fatalf("runGraphicalWindowWithFactory() error = %v, want wrapped %v", gotErr, wantErr)
	}
	if client.engine != nil {
		t.Fatal("graphical startup failure unexpectedly started a singleplayer CLI world")
	}
	contents, err := os.ReadFile(filepath.Join(configRoot, "minecraft-go", "crash.log"))
	if err != nil {
		t.Fatalf("read crash log: %v", err)
	}
	if !strings.Contains(string(contents), "GRAPHICAL WINDOW INITIALIZATION FAILED: open native graphical window: native window unavailable") {
		t.Fatalf("crash log missing actionable graphical startup error: %s", contents)
	}
}

func TestWindowShutdownSaveFailureIsReturnedToMain(t *testing.T) {
	wantSaveErr := errors.New("disk is full")
	called := false
	gotErr := finishWindowWorldShutdown(nil, func() error {
		called = true
		return wantSaveErr
	})
	if !called {
		t.Fatal("window cleanup did not attempt the final world save")
	}
	if !errors.Is(gotErr, wantSaveErr) || !strings.Contains(gotErr.Error(), "save world during window shutdown") {
		t.Fatalf("window cleanup error = %v, want wrapped final save error", gotErr)
	}
}

func TestNativeWindowCreationStallCapturesPhaseAndStacks(t *testing.T) {
	configRoot := t.TempDir()
	setTestUserConfigDir(t, configRoot)

	client := &Client{username: "Test"}
	gotErr := runGraphicalWindowWithFactory(client, 800, 600, func(string, int, int) (*render.Window, error) {
		time.Sleep(2300 * time.Millisecond)
		return nil, errors.New("simulated delayed native window")
	})
	if gotErr == nil || !strings.Contains(gotErr.Error(), "simulated delayed native window") {
		t.Fatalf("delayed native window error = %v", gotErr)
	}
	contents, err := os.ReadFile(filepath.Join(configRoot, "minecraft-go", "crash.log"))
	if err != nil {
		t.Fatalf("read crash log: %v", err)
	}
	for _, want := range []string{"CLIENT UI STALL: phase=native window creation", "Goroutine stacks:", "GRAPHICAL WINDOW INITIALIZATION FAILED"} {
		if !strings.Contains(string(contents), want) {
			t.Errorf("crash log missing %q: %s", want, contents)
		}
	}
}
