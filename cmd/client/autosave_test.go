package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestRuntimeFatalCrashOutputIsPersisted(t *testing.T) {
	if os.Getenv("MINECRAFT_GO_CRASH_OUTPUT_PROBE") == "1" {
		if err := configureRuntimeCrashOutput(); err != nil {
			t.Fatalf("configure runtime crash output: %v", err)
		}
		panic("runtime crash output probe")
	}

	configRoot := t.TempDir()
	t.Setenv("APPDATA", configRoot)
	t.Setenv("MINECRAFT_GO_CRASH_OUTPUT_PROBE", "1")
	command := exec.Command(os.Args[0], "-test.run=^TestRuntimeFatalCrashOutputIsPersisted$")
	output, runErr := command.CombinedOutput()
	if runErr == nil {
		t.Fatal("runtime panic probe subprocess unexpectedly succeeded")
	}
	logPath := filepath.Join(configRoot, "minecraft-go", "crash.log")
	contents, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("read persisted runtime crash output: %v; child output: %s", err, output)
	}
	for _, want := range []string{"CLIENT STARTUP", "Process: pid=", "Build: go=", "revision=", "modified=", "runtime crash output probe"} {
		if !strings.Contains(string(contents), want) {
			t.Fatalf("crash log missing %q: %s; child output: %s", want, contents, output)
		}
	}
}

func TestAutosaveFailureIsVisibleAndRecorded(t *testing.T) {
	configRoot := t.TempDir()
	t.Setenv("APPDATA", configRoot)
	client := &Client{}
	client.recordAutosaveResult([]error{errors.New("disk full")})
	if !client.autosaveFailed.Load() {
		t.Fatal("autosave failure was not retained for the UI warning")
	}
	logPath := filepath.Join(configRoot, "minecraft-go", "crash.log")
	contents, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("read crash log: %v", err)
	}
	if !strings.Contains(string(contents), "PERIODIC AUTOSAVE FAILED: disk full") {
		t.Fatalf("crash log missing autosave failure: %s", contents)
	}
	client.recordAutosaveResult(nil)
	if client.autosaveFailed.Load() {
		t.Fatal("successful autosave did not clear the warning")
	}
}

func TestAutosavePanicIsVisibleAndRecorded(t *testing.T) {
	configRoot := t.TempDir()
	t.Setenv("APPDATA", configRoot)
	client := &Client{}
	client.recordAutosavePanic("simulated panic")
	if !client.autosaveFailed.Load() {
		t.Fatal("autosave panic was not retained for the UI warning")
	}
	contents, err := os.ReadFile(filepath.Join(configRoot, "minecraft-go", "crash.log"))
	if err != nil {
		t.Fatalf("read crash log: %v", err)
	}
	if !strings.Contains(string(contents), "PERIODIC AUTOSAVE PANIC: simulated panic") {
		t.Fatalf("crash log missing autosave panic: %s", contents)
	}
}

func TestNormalClientExitWritesCrashLogMarker(t *testing.T) {
	configRoot := t.TempDir()
	t.Setenv("APPDATA", configRoot)

	recordClientNormalExit()

	contents, err := os.ReadFile(filepath.Join(configRoot, "minecraft-go", "crash.log"))
	if err != nil {
		t.Fatalf("read crash log: %v", err)
	}
	if !strings.Contains(string(contents), "CLIENT SHUTDOWN (normal)") {
		t.Fatalf("crash log missing normal shutdown marker: %s", contents)
	}
	if !strings.Contains(string(contents), "Process: pid=") {
		t.Fatalf("crash log entry is missing process identity: %s", contents)
	}
}

func TestClientModeDescriptionCoversStartupPaths(t *testing.T) {
	tests := []struct {
		name                         string
		singleplayer, cli, benchmark bool
		want                         string
	}{
		{name: "singleplayer gui", singleplayer: true, want: "graphical singleplayer"},
		{name: "multiplayer gui", want: "graphical multiplayer"},
		{name: "singleplayer cli", singleplayer: true, cli: true, want: "cli singleplayer"},
		{name: "multiplayer cli", cli: true, want: "cli multiplayer"},
		{name: "benchmark", singleplayer: true, benchmark: true, want: "benchmark"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := clientModeDescription(test.singleplayer, test.cli, test.benchmark); got != test.want {
				t.Fatalf("clientModeDescription() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestBackgroundTaskPanicIsRecordedAndReturned(t *testing.T) {
	configRoot := t.TempDir()
	t.Setenv("APPDATA", configRoot)

	err := runClientTaskWithPanicLog("test task", func() {
		panic("simulated background panic")
	})
	if err == nil || !strings.Contains(err.Error(), "simulated background panic") {
		t.Fatalf("panic was not returned as an error: %v", err)
	}
	contents, readErr := os.ReadFile(filepath.Join(configRoot, "minecraft-go", "crash.log"))
	if readErr != nil {
		t.Fatalf("read crash log: %v", readErr)
	}
	for _, want := range []string{"CLIENT BACKGROUND TASK PANIC (test task)", "simulated background panic", "TestBackgroundTaskPanicIsRecordedAndReturned"} {
		if !strings.Contains(string(contents), want) {
			t.Errorf("crash log missing %q: %s", want, contents)
		}
	}
}
