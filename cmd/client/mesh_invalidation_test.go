package main

import (
	"testing"
	"time"

	"github.com/HUA503/minecraft-go/pkg/render"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
	"github.com/HUA503/minecraft-go/pkg/world/gen"
)

func TestAffectedMeshSectionsIncludesThreeAxisCornerNeighbors(t *testing.T) {
	keys := affectedMeshSections(world.BlockPos{X: 16, Y: 16, Z: 16})
	got := make(map[[3]int32]bool, len(keys))
	for _, key := range keys {
		got[key] = true
	}
	if len(got) != 8 {
		t.Fatalf("corner block should invalidate 8 sections, got %d: %v", len(got), keys)
	}
	for _, x := range []int32{0, 1} {
		for _, y := range []int32{0, 1} {
			for _, z := range []int32{0, 1} {
				key := [3]int32{x, y, z}
				if !got[key] {
					t.Errorf("corner block did not invalidate section %v", key)
				}
			}
		}
	}
}

func TestAffectedMeshSectionsUsesAbsoluteBoundariesForNegativeCoordinates(t *testing.T) {
	keys := affectedMeshSections(world.BlockPos{X: -16, Y: -2, Z: -32})
	got := make(map[[3]int32]bool, len(keys))
	for _, key := range keys {
		got[key] = true
	}
	// X=-16 and Z=-32 sit on chunk-aligned section boundaries; Y=-2 is
	// inside section -1 and must not spuriously invalidate section -2 or 0.
	for _, key := range [][3]int32{{-1, -1, -2}, {-2, -1, -2}, {-1, -1, -3}, {-2, -1, -3}} {
		if !got[key] {
			t.Errorf("negative boundary did not invalidate section %v; got %v", key, keys)
		}
	}
	if len(got) != 4 {
		t.Fatalf("two-axis boundary should invalidate 4 sections, got %d: %v", len(got), keys)
	}
}

func TestChunkMeshInvalidationIncludesDiagonalColumns(t *testing.T) {
	client := &Client{
		meshCache:     make(map[[3]int32]*render.Mesh),
		meshRevisions: make(map[[3]int32]uint64),
	}
	center := world.ChunkPos{X: 4, Z: -3}
	for dz := int32(-1); dz <= 1; dz++ {
		for dx := int32(-1); dx <= 1; dx++ {
			for sy := int32(world.MinSectionY); sy <= world.MaxSectionY; sy++ {
				key := [3]int32{center.X + dx, sy, center.Z + dz}
				client.meshCache[key] = &render.Mesh{}
			}
		}
	}

	client.meshMu.Lock()
	client.invalidateChunkMeshNeighborhoodLocked(center)
	client.meshMu.Unlock()

	if len(client.meshCache) != 0 {
		t.Fatalf("chunk load/unload left %d stale meshes cached", len(client.meshCache))
	}
	want := 9 * world.NumSections
	if len(client.meshRevisions) != want {
		t.Fatalf("expected %d invalidated section revisions, got %d", want, len(client.meshRevisions))
	}
	corner := [3]int32{center.X + 1, world.MaxSectionY, center.Z - 1}
	if client.meshRevisions[corner] != 1 {
		t.Errorf("diagonal section %v revision = %d, want 1", corner, client.meshRevisions[corner])
	}
}

func TestRebuildAffectedMeshesInitializesZeroValueCacheBeforeWorkerRuns(t *testing.T) {
	client := &Client{engine: sim.NewEngine()}
	client.RebuildAffectedMeshes(world.BlockPos{X: 8, Y: 64, Z: 8})

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		client.meshJobsMu.Lock()
		pending, running := len(client.meshJobsPending), len(client.meshJobsRunning)
		client.meshJobsMu.Unlock()
		if pending == 0 && running == 0 {
			break
		}
		time.Sleep(time.Millisecond)
	}
	client.meshJobsMu.Lock()
	pending, running := len(client.meshJobsPending), len(client.meshJobsRunning)
	client.meshJobsMu.Unlock()
	if pending != 0 || running != 0 {
		t.Fatalf("mesh jobs did not drain: pending=%d running=%d", pending, running)
	}
	client.meshMu.RLock()
	cacheInitialized := client.meshCache != nil
	client.meshMu.RUnlock()
	if !cacheInitialized {
		t.Fatal("background mesh job completed without an initialized cache map")
	}
}

func TestMeshWorkerCachesEmptySectionsWithoutBuildingTerrainGeometry(t *testing.T) {
	engine := sim.NewEngine()
	engine.LoadGeneratedChunkInDimension(0, world.ChunkPos{}, world.NewChunk(world.ChunkPos{}))
	key := [3]int32{0, world.MinSectionY, 0}
	client := &Client{
		engine:        engine,
		meshCache:     make(map[[3]int32]*render.Mesh),
		meshRevisions: make(map[[3]int32]uint64),
	}
	client.processMeshJob(sectionMeshJob{key: key, engine: engine})
	mesh, ok := client.meshCache[key]
	if !ok {
		t.Fatal("empty section was not recorded as a completed mesh")
	}
	if len(mesh.Vertices) != 0 || len(mesh.Indices) != 0 {
		t.Fatalf("empty section mesh contains geometry: vertices=%d indices=%d", len(mesh.Vertices), len(mesh.Indices))
	}
}

func TestSectionMeshBuildPanicReturnsErrorAndEmptyFallback(t *testing.T) {
	mesh, err := buildSectionMeshWithPanicFallback([3]int32{1, 2, 3}, func() *render.Mesh {
		panic("injected mesh builder failure")
	})
	if err == nil {
		t.Fatal("section mesh panic was swallowed without reporting a failure")
	}
	if mesh == nil || len(mesh.Vertices) != 0 || len(mesh.Indices) != 0 {
		t.Fatalf("panic fallback mesh = %#v, want non-nil empty mesh", mesh)
	}
}

func TestChunkStreamingSchedulesOnlyNonEmptySectionsForMeshing(t *testing.T) {
	engine := sim.NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(0, 0, 0, 1)
	engine.LoadGeneratedChunkInDimension(0, world.ChunkPos{}, chunk)
	loaded := make(map[world.ChunkPos]bool)
	for x := int32(-1); x <= 1; x++ {
		for z := int32(-1); z <= 1; z++ {
			loaded[world.ChunkPos{X: x, Z: z}] = true
		}
	}
	client := &Client{
		engine:          engine,
		camera:          render.NewCamera(8, 64, 8),
		genOverworld:    gen.NewGenerator(1, gen.DimensionOverworld),
		meshCache:       make(map[[3]int32]*render.Mesh),
		meshRevisions:   make(map[[3]int32]uint64),
		loadedChunks:    loaded,
		meshJobsPending: make(map[[3]int32]sectionMeshJob),
		meshJobsRunning: make(map[[3]int32]sectionMeshJob),
	}
	client.EnsureChunksAroundPlayer(8, 8, 0)

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		client.meshMu.RLock()
		meshCount := len(client.meshCache)
		client.meshMu.RUnlock()
		client.meshJobsMu.Lock()
		pending, running := len(client.meshJobsPending), len(client.meshJobsRunning)
		client.meshJobsMu.Unlock()
		if meshCount == world.NumSections && pending == 0 && running == 0 {
			break
		}
		time.Sleep(time.Millisecond)
	}
	client.meshMu.RLock()
	defer client.meshMu.RUnlock()
	if len(client.meshCache) != world.NumSections {
		t.Fatalf("completed mesh cache has %d sections, want %d", len(client.meshCache), world.NumSections)
	}
	for index := 0; index < world.NumSections; index++ {
		key := [3]int32{0, int32(index) + world.MinSectionY, 0}
		mesh, ok := client.meshCache[key]
		if !ok {
			t.Fatalf("section %v was not completed", key)
		}
		if index == (0/16)-world.MinSectionY {
			if len(mesh.Indices) == 0 {
				t.Fatal("section containing the stone block has no mesh geometry")
			}
		} else if len(mesh.Indices) != 0 {
			t.Fatalf("air-only section %v unexpectedly has %d indices", key, len(mesh.Indices))
		}
	}
}
