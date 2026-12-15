package main

import (
	"os"
	"strings"
	"testing"
)

func TestClientLaunchPathsIdentifyCurrentBinaryAndDirectory(t *testing.T) {
	diagnostics := clientLaunchPaths()
	executable, err := os.Executable()
	if err != nil {
		t.Fatalf("resolve test executable: %v", err)
	}
	workingDirectory, err := os.Getwd()
	if err != nil {
		t.Fatalf("resolve test working directory: %v", err)
	}
	if !strings.Contains(diagnostics, "CLIENT EXECUTABLE: "+executable) {
		t.Errorf("launch diagnostics do not identify executable %q: %s", executable, diagnostics)
	}
	if !strings.Contains(diagnostics, "CLIENT WORKING DIRECTORY: "+workingDirectory) {
		t.Errorf("launch diagnostics do not identify working directory %q: %s", workingDirectory, diagnostics)
	}
}
