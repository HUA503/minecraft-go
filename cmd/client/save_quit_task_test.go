package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSaveAndQuitTaskClearsSavingStateAfterPanic(t *testing.T) {
	configDir := t.TempDir()
	setTestUserConfigDir(t, configDir)

	client := &Client{}
	client.quitSaving.Store(true)
	done := make(chan struct{})
	client.runSaveAndQuitTask(done, func() error {
		panic("simulated save panic")
	})

	select {
	case <-done:
	default:
		t.Fatal("save-and-quit completion channel was not closed")
	}
	if client.quitSaving.Load() {
		t.Fatal("quitSaving remained set after a recovered panic")
	}
	if !client.quitSaveFailed.Load() {
		t.Fatal("panic was not reported as a save failure")
	}

	crashLog, err := os.ReadFile(filepath.Join(configDir, "minecraft-go", "crash.log"))
	if err != nil {
		t.Fatalf("read crash log: %v", err)
	}
	if !strings.Contains(string(crashLog), "CLIENT SAVE-AND-QUIT PANIC: simulated save panic") {
		t.Fatalf("crash log does not contain recovered panic: %s", crashLog)
	}
}

func TestSaveAndQuitTaskClearsSavingStateAfterReturnedError(t *testing.T) {
	client := &Client{}
	client.quitSaving.Store(true)
	done := make(chan struct{})
	client.runSaveAndQuitTask(done, func() error { return os.ErrPermission })

	select {
	case <-done:
	default:
		t.Fatal("save-and-quit completion channel was not closed")
	}
	if client.quitSaving.Load() {
		t.Fatal("quitSaving remained set after a returned save error")
	}
}
