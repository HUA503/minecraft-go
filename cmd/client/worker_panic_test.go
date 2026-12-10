package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestChunkStreamWorkerPanicIsContainedAndReleasesWaiters(t *testing.T) {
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
}

func TestMeshUpdateWorkerPanicIsContainedAndClearsQueue(t *testing.T) {
	client := &Client{
		meshJobsPending: map[[3]int32]sectionMeshJob{{1, 2, 3}: {}},
		meshJobsRunning: map[[3]int32]sectionMeshJob{{4, 5, 6}: {}},
	}
	client.meshWorkerOnce.Do(func() {}) // Keep the failure test from starting a live worker.

	client.runMeshUpdateWorker(func() { panic("injected mesh dispatch panic") })

	if !client.chunkStreamFailed.Load() {
		t.Fatal("mesh worker panic was not surfaced to gameplay")
	}
	if !client.meshWorkerStopped {
		t.Fatal("mesh worker was not marked stopped after panic")
	}
	if len(client.meshJobsPending) != 0 || len(client.meshJobsRunning) != 0 {
		t.Fatalf("stranded mesh jobs remain after worker panic: pending=%d running=%d", len(client.meshJobsPending), len(client.meshJobsRunning))
	}
	client.enqueueMeshJobs([]sectionMeshJob{{key: [3]int32{7, 8, 9}}})
	if len(client.meshJobsPending) != 0 {
		t.Fatal("jobs were queued for a mesh worker that had stopped")
	}
}
