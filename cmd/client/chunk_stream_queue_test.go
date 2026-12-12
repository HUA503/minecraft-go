package main

import (
	"testing"
	"time"

	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func newChunkStreamQueueTestClient(generation uint64) *Client {
	client := &Client{
		meshGeneration:    generation,
		streamJobsPending: make(map[chunkStreamKey]chunkStreamJob),
		streamJobsRunning: make(map[chunkStreamKey]chunkStreamJob),
		streamJobsFailed:  make(map[chunkStreamFailureKey]chunkStreamFailure),
		streamJobsWake:    make(chan struct{}, 1),
		streamJobsIdle:    make(chan struct{}, 1),
	}
	client.streamWorkerOnce.Do(func() {}) // Keep enqueueing deterministic and headless.
	return client
}

func TestEnqueueChunkStreamJobsDeduplicatesRunningAndKeepsReverseRequest(t *testing.T) {
	pos := world.ChunkPos{X: 4, Z: -2}
	engine := sim.NewEngine()

	t.Run("same operation already in active batch", func(t *testing.T) {
		client := newChunkStreamQueueTestClient(3)
		key := chunkStreamKey{dimension: 0, pos: pos}
		client.streamJobsRunning[key] = chunkStreamJob{pos: pos, dimension: 0, generation: 3, engine: engine, unload: true}

		client.enqueueChunkStreamJobs([]chunkStreamJob{{pos: pos, dimension: 0, generation: 3, engine: engine, unload: true}})

		if len(client.streamJobsPending) != 0 {
			t.Fatalf("queued duplicate unload while same job was running: %d pending", len(client.streamJobsPending))
		}
	})

	t.Run("reverse request follows the running operation", func(t *testing.T) {
		client := newChunkStreamQueueTestClient(3)
		key := chunkStreamKey{dimension: 0, pos: pos}
		client.streamJobsRunning[key] = chunkStreamJob{pos: pos, dimension: 0, generation: 3, engine: engine, unload: true}

		load := chunkStreamJob{pos: pos, dimension: 0, generation: 3, engine: engine}
		client.enqueueChunkStreamJobs([]chunkStreamJob{load})
		if pending, ok := client.streamJobsPending[key]; !ok || pending.unload {
			t.Fatalf("reverse load was not retained behind running unload: %#v, exists=%v", pending, ok)
		}

		// A newer request matching the in-flight unload cancels the obsolete
		// pending load without creating a second copy of the unload.
		unload := load
		unload.unload = true
		client.enqueueChunkStreamJobs([]chunkStreamJob{unload})
		if len(client.streamJobsPending) != 0 {
			t.Fatalf("obsolete reverse request remained queued: %#v", client.streamJobsPending)
		}
	})

	t.Run("unload follows running load", func(t *testing.T) {
		client := newChunkStreamQueueTestClient(3)
		key := chunkStreamKey{dimension: 0, pos: pos}
		client.streamJobsRunning[key] = chunkStreamJob{pos: pos, dimension: 0, generation: 3, engine: engine}
		unload := chunkStreamJob{pos: pos, dimension: 0, generation: 3, engine: engine, unload: true}

		client.enqueueChunkStreamJobs([]chunkStreamJob{unload})

		if pending, ok := client.streamJobsPending[key]; !ok || !pending.unload {
			t.Fatalf("reverse unload was not retained behind running load: %#v, exists=%v", pending, ok)
		}
	})
}

func TestEnqueueChunkStreamJobsDropsStaleGenerationAndReplacesStalePending(t *testing.T) {
	client := newChunkStreamQueueTestClient(8)
	engine := sim.NewEngine()
	pos := world.ChunkPos{X: 1, Z: 1}
	key := chunkStreamKey{dimension: 0, pos: pos}
	client.streamJobsRunning[key] = chunkStreamJob{pos: pos, dimension: 0, generation: 7, engine: engine}
	client.streamJobsPending[key] = chunkStreamJob{pos: pos, dimension: 0, generation: 7, engine: engine, unload: true}

	client.enqueueChunkStreamJobs([]chunkStreamJob{
		{pos: pos, dimension: 0, generation: 7, engine: engine}, // stale input
		{pos: pos, dimension: 0, generation: 8, engine: engine},
		{pos: pos, dimension: 0, generation: 8}, // invalid current-generation input
	})

	if len(client.streamJobsPending) != 1 {
		t.Fatalf("pending queue size = %d, want one current-generation load", len(client.streamJobsPending))
	}
	if pending := client.streamJobsPending[key]; pending.generation != 8 || pending.unload {
		t.Fatalf("pending request = %#v, want generation 8 load", pending)
	}
}

func TestChunkStreamFailureBackoffIsDirectional(t *testing.T) {
	client := newChunkStreamQueueTestClient(5)
	engine := sim.NewEngine()
	pos := world.ChunkPos{X: -3, Z: 6}
	unload := chunkStreamJob{pos: pos, dimension: 0, generation: 5, engine: engine, unload: true}
	load := unload
	load.unload = false
	key := chunkStreamKey{dimension: 0, pos: pos}

	client.suppressChunkStreamRetry(unload)
	client.enqueueChunkStreamJobs([]chunkStreamJob{unload})
	if len(client.streamJobsPending) != 0 {
		t.Fatal("failed unload was retried before its backoff expired")
	}
	if client.chunkStreamPending(pos, 0, 5) {
		t.Fatal("unload failure made the normal load scheduler treat the chunk as pending")
	}

	client.enqueueChunkStreamJobs([]chunkStreamJob{load})
	if pending, ok := client.streamJobsPending[key]; !ok || pending.unload {
		t.Fatalf("unload failure blocked a load request: %#v, exists=%v", pending, ok)
	}
	client.enqueueChunkStreamJobs([]chunkStreamJob{unload})
	if pending, ok := client.streamJobsPending[key]; !ok || pending.unload {
		t.Fatalf("backoff retry replaced the useful load request: %#v, exists=%v", pending, ok)
	}

	client.streamJobsPending = make(map[chunkStreamKey]chunkStreamJob)
	client.streamJobsFailed[chunkStreamFailureKey{dimension: 0, pos: pos, unload: true}] = chunkStreamFailure{generation: 5, retryAfter: time.Now().Add(-time.Second)}
	client.enqueueChunkStreamJobs([]chunkStreamJob{unload})
	if pending, ok := client.streamJobsPending[key]; !ok || !pending.unload {
		t.Fatalf("expired unload failure did not permit retry: %#v, exists=%v", pending, ok)
	}

	client.streamJobsPending = make(map[chunkStreamKey]chunkStreamJob)
	client.suppressChunkStreamRetry(load)
	client.enqueueChunkStreamJobs([]chunkStreamJob{unload})
	if pending, ok := client.streamJobsPending[key]; !ok || !pending.unload {
		t.Fatalf("load failure blocked an unload request: %#v, exists=%v", pending, ok)
	}
}

func TestChunkStreamUnloadSaveFailureBacksOffWithoutBlockingLoads(t *testing.T) {
	engine := sim.NewEngine()
	defer engine.CloseStorage()
	storage, err := world.NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatalf("create test storage: %v", err)
	}
	if err := engine.SetStorage(storage); err != nil {
		t.Fatalf("attach test storage: %v", err)
	}
	pos := world.ChunkPos{X: 12, Z: -10}
	chunk := world.NewChunk(pos)
	chunk.IsDirty = true
	engine.LoadGeneratedChunkInDimension(0, pos, chunk)
	if err := storage.Close(); err != nil {
		t.Fatalf("close test storage to force save failure: %v", err)
	}

	client := newChunkStreamQueueTestClient(5)
	client.engine = engine
	client.loadedChunks = map[world.ChunkPos]bool{pos: true}
	unload := chunkStreamJob{pos: pos, dimension: 0, generation: 5, engine: engine, unload: true}
	client.processChunkStreamJob(unload)

	if got := engine.GetChunkInDimension(0, pos); got == nil {
		t.Fatal("failed unload removed the unsaved chunk from memory")
	}
	key := chunkStreamKey{dimension: 0, pos: pos}
	if failure, ok := client.streamJobsFailed[chunkStreamFailureKey{dimension: 0, pos: pos, unload: true}]; !ok || !time.Now().Before(failure.retryAfter) {
		t.Fatalf("failed unload did not record a live retry backoff: %#v, exists=%v", failure, ok)
	}

	client.enqueueChunkStreamJobs([]chunkStreamJob{unload})
	if _, queued := client.streamJobsPending[key]; queued {
		t.Fatal("failed unload was queued again during its backoff")
	}
	load := unload
	load.unload = false
	client.enqueueChunkStreamJobs([]chunkStreamJob{load})
	if pending, queued := client.streamJobsPending[key]; !queued || pending.unload {
		t.Fatalf("unload backoff blocked a load request: %#v, queued=%v", pending, queued)
	}
}
