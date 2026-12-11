package main

import (
	"os"
	"path/filepath"
	"runtime/pprof"
	"testing"
	"time"
)

// BenchmarkRenderFramePreparedWorld measures only steady-state rendering after
// terrain streaming and section meshing have completed. Set
// MINECRAFT_GO_RENDER_CPU_PROFILE to write a CPU profile of the render loop.
func BenchmarkRenderFramePreparedWorld(b *testing.B) {
	root := b.TempDir()
	b.Chdir(root)
	b.Setenv("APPDATA", filepath.Join(root, "config"))
	if err := os.MkdirAll(filepath.Join(root, "config"), 0o755); err != nil {
		b.Fatal(err)
	}

	client := NewClient("", "RendererBenchmark", false, 800, 600)
	client.isLocal = true
	client.StartSingleplayerWorld("render_benchmark", true, 12345, "Render Benchmark", 1)
	if client.engine == nil || client.player == nil {
		b.Fatal("benchmark world failed to start")
	}
	sections, triangles, err := client.warmBenchmarkScene(1, 90*time.Second)
	if err != nil {
		b.Fatalf("prepare benchmark terrain: %v", err)
	}
	b.Logf("prepared %d sections / %d triangles", sections, triangles)
	b.Cleanup(func() {
		if client.engine != nil {
			if err := client.SaveAndQuitToTitle(); err != nil {
				b.Errorf("save and close benchmark world: %v", err)
			}
		}
	})

	var profileFile *os.File
	profileStarted := false
	if profilePath := os.Getenv("MINECRAFT_GO_RENDER_CPU_PROFILE"); profilePath != "" {
		if err := os.MkdirAll(filepath.Dir(profilePath), 0o755); err != nil {
			b.Fatalf("create CPU profile directory: %v", err)
		}
		var err error
		profileFile, err = os.Create(profilePath)
		if err != nil {
			b.Fatalf("create CPU profile: %v", err)
		}
		if err := pprof.StartCPUProfile(profileFile); err != nil {
			_ = profileFile.Close()
			b.Fatalf("start CPU profile: %v", err)
		}
		profileStarted = true
		b.Cleanup(func() {
			if profileStarted {
				pprof.StopCPUProfile()
				_ = profileFile.Close()
			}
		})
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		client.RenderFrame()
	}
	b.StopTimer()
	if profileStarted {
		pprof.StopCPUProfile()
		profileStarted = false
		if err := profileFile.Close(); err != nil {
			b.Errorf("close CPU profile: %v", err)
		}
	}
}
