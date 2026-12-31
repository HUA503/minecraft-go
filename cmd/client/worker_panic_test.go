package main

import (
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestChunkStreamWorkerPanicIsContainedAndReleasesWaiters(t *testing.T) {
	configRoot := t.TempDir()
	setTestUserConfigDir(t, configRoot)
	client := &Client{
		streamJobsPending: map[chunkStreamKey]chunkStreamJob{{pos: world.ChunkPos{X: 1, Z: 2}}: {}},
		streamJobsRunning: map[chunkStreamKey]chunkStreamJob{{pos: world.ChunkPos{X: 3, Z: 4}}: {}},
		streamJobsIdle:    make(chan struct{}, 1),
		streamJobsActive:  1,
	}
	client.streamWorkerOnce.Do(func() {}) // Keep the failure test from starting a live worker.

	client.runChunkStreamWorker(func() { panic("injected chunk dispatch panic") })

	if !client.chunkStreamFailed.Load() {
		t.Fatal("chunk stream worker panic was not surfaced to gameplay")
	}
	if !client.streamWorkerStopped {
		t.Fatal("chunk stream worker was not marked stopped after panic")
	}
	if client.streamJobsActive != 0 || len(client.streamJobsPending) != 0 || len(client.streamJobsRunning) != 0 {
		t.Fatalf("stranded chunk jobs remain after worker panic: active=%d pending=%d running=%d", client.streamJobsActive, len(client.streamJobsPending), len(client.streamJobsRunning))
	}
	client.enqueueChunkStreamJobs([]chunkStreamJob{{pos: world.ChunkPos{X: 5, Z: 6}}})
	if len(client.streamJobsPending) != 0 {
		t.Fatal("jobs were queued for a chunk stream worker that had stopped")
	}
	client.waitForChunkStreamIdle()
	assertWorkerPanicLogged(t, filepath.Join(configRoot, "minecraft-go", "crash.log"), "injected chunk dispatch panic")
}

func TestChunkStreamWorkerPanicRestartsAndRequeuesCurrentJobs(t *testing.T) {
	configRoot := t.TempDir()
	setTestUserConfigDir(t, configRoot)
	restarted := make(chan struct{})
	var calls atomic.Int32
	engine := sim.NewEngine()
	activeKey := chunkStreamKey{dimension: 0, pos: world.ChunkPos{X: 1, Z: 2}}
	pendingLoadKey := chunkStreamKey{dimension: 0, pos: world.ChunkPos{X: 3, Z: 4}}
	client := &Client{
		meshGeneration: 8,
		streamJobsPending: map[chunkStreamKey]chunkStreamJob{
			activeKey:      {pos: activeKey.pos, dimension: activeKey.dimension, generation: 8, engine: engine, unload: true},
			pendingLoadKey: {pos: pendingLoadKey.pos, dimension: pendingLoadKey.dimension, generation: 8, engine: engine},
		},
		streamJobsRunning: map[chunkStreamKey]chunkStreamJob{
			activeKey: {pos: activeKey.pos, dimension: activeKey.dimension, generation: 8, engine: engine},
		},
		streamJobsWake:   make(chan struct{}, 1),
		streamJobsIdle:   make(chan struct{}, 1),
		streamJobsActive: 2,
	}
	client.runChunkStreamWorker(func() {
		if calls.Add(1) == 1 {
			panic("injected chunk dispatch panic")
		}
		close(restarted)
	})
	select {
	case <-restarted:
	case <-time.After(time.Second):
		t.Fatal("chunk stream worker did not restart after a contained panic")
	}
	client.streamJobsMu.Lock()
	if client.streamWorkerStopped || client.streamWorkerRestartCount != 1 || client.streamJobsActive != 0 ||
		len(client.streamJobsPending) != 2 || len(client.streamJobsRunning) != 0 {
		client.streamJobsMu.Unlock()
		t.Fatalf("chunk worker recovery state: stopped=%v restarts=%d active=%d pending=%d running=%d",
			client.streamWorkerStopped, client.streamWorkerRestartCount, client.streamJobsActive,
			len(client.streamJobsPending), len(client.streamJobsRunning))
	}
	if !client.streamJobsPending[activeKey].unload {
		client.streamJobsMu.Unlock()
		t.Fatal("queued unload reversal was lost during worker recovery")
	}
	client.streamJobsMu.Unlock()
	if got := calls.Load(); got != 2 {
		t.Fatalf("chunk worker callback calls=%d, want original and one restart", got)
	}
	assertWorkerPanicLogged(t, filepath.Join(configRoot, "minecraft-go", "crash.log"), "injected chunk dispatch panic")
}

func TestMeshUpdateWorkerPanicRestartsAndRequeuesJobs(t *testing.T) {
	configRoot := t.TempDir()
	setTestUserConfigDir(t, configRoot)
	restarted := make(chan struct{})
	var calls atomic.Int32
	client := &Client{
		meshJobsPending: map[[3]int32]sectionMeshJob{{1, 2, 3}: {key: [3]int32{1, 2, 3}, generation: 2, revision: 1}},
		meshJobsRunning: map[[3]int32]sectionMeshJob{{4, 5, 6}: {key: [3]int32{4, 5, 6}, generation: 2, revision: 3}},
		meshJobsWake:    make(chan struct{}, 1),
	}
	client.runMeshUpdateWorker(func() {
		if calls.Add(1) == 1 {
			panic("injected mesh dispatch panic")
		}
		close(restarted)
	})

	if !client.chunkStreamFailed.Load() {
		t.Fatal("mesh worker panic was not surfaced to gameplay")
	}
	select {
	case <-restarted:
	case <-time.After(time.Second):
		t.Fatal("mesh worker did not restart after a contained panic")
	}
	client.meshJobsMu.Lock()
	if client.meshWorkerStopped || len(client.meshJobsPending) != 2 || len(client.meshJobsRunning) != 0 {
		client.meshJobsMu.Unlock()
		t.Fatalf("mesh worker recovery state: stopped=%v pending=%d running=%d", client.meshWorkerStopped, len(client.meshJobsPending), len(client.meshJobsRunning))
	}
	client.meshJobsMu.Unlock()
	if got := calls.Load(); got != 2 {
		t.Fatalf("mesh worker callback calls=%d, want original and one restart", got)
	}
	assertWorkerPanicLogged(t, filepath.Join(configRoot, "minecraft-go", "crash.log"), "injected mesh dispatch panic")
}

func TestMeshUpdateWorkerStopsAfterRestartLimitWithoutDroppingJobs(t *testing.T) {
	configRoot := t.TempDir()
	setTestUserConfigDir(t, configRoot)
	key := [3]int32{2, 4, 6}
	client := &Client{
		meshJobsPending:        map[[3]int32]sectionMeshJob{key: {key: key, generation: 5, revision: 7}},
		meshJobsRunning:        make(map[[3]int32]sectionMeshJob),
		meshJobsWake:           make(chan struct{}, 1),
		meshWorkerRestartCount: maxMeshWorkerRestarts,
	}
	client.runMeshUpdateWorker(func() { panic("injected repeated mesh dispatch panic") })
	client.meshJobsMu.Lock()
	defer client.meshJobsMu.Unlock()
	if !client.meshWorkerStopped {
		t.Fatal("mesh worker stayed enabled after exhausting its restart limit")
	}
	if len(client.meshJobsPending) != 1 || client.meshJobsPending[key].revision != 7 || len(client.meshJobsRunning) != 0 {
		t.Fatalf("restart limit lost queued mesh job: pending=%v running=%v", client.meshJobsPending, client.meshJobsRunning)
	}
}

func assertWorkerPanicLogged(t *testing.T, path, message string) {
	t.Helper()
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read isolated worker panic log: %v", err)
	}
	if !strings.Contains(string(contents), message) {
		t.Fatalf("isolated worker panic log does not contain %q: %s", message, contents)
	}
}
