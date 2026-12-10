package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestClientRenderingBenchmarkBuildsTerrainAndClosesWorld(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	setTestUserConfigDir(t, filepath.Join(root, "config"))

	client := NewClient("", "BenchmarkTester", false, 640, 480)
	client.isLocal = true
	sections, triangles, elapsed, err := runClientRenderingBenchmark(client, 3)
	if err != nil {
		t.Fatalf("run headless rendering benchmark: %v", err)
	}
	if sections == 0 || triangles == 0 || elapsed <= 0 {
		t.Fatalf("benchmark scene metrics = sections %d, triangles %d, elapsed %s", sections, triangles, elapsed)
	}
	if client.engine != nil || client.saveMgr != nil || client.player != nil {
		t.Fatal("benchmark did not close its world and storage")
	}
	if _, err := os.Stat(filepath.Join(root, "saves", "benchmark_world", "level.dat")); err != nil {
		t.Fatalf("benchmark world was not saved in the isolated directory: %v", err)
	}
}
