package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/render"
)

func TestPrioritizedMeshQueueKeepsNearSectionsWhenFull(t *testing.T) {
	pending := make(map[[3]int32]sectionMeshJob, maxPendingSectionMeshJobs)
	for i := 0; i < maxPendingSectionMeshJobs; i++ {
		key := [3]int32{int32(i), 0, 0}
		if !queuePrioritizedSectionMeshJob(pending, sectionMeshJob{key: key, priority: int64(i + 1)}, maxPendingSectionMeshJobs) {
			t.Fatalf("initial job %d was rejected", i)
		}
	}

	near := sectionMeshJob{key: [3]int32{-1, 0, 0}, priority: 0}
	if !queuePrioritizedSectionMeshJob(pending, near, maxPendingSectionMeshJobs) {
		t.Fatal("near section was rejected while queue was full")
	}
	if len(pending) != maxPendingSectionMeshJobs {
		t.Fatalf("pending count = %d, want fixed limit %d", len(pending), maxPendingSectionMeshJobs)
	}
	if _, exists := pending[near.key]; !exists {
		t.Fatal("near section was not retained")
	}
	if _, exists := pending[[3]int32{maxPendingSectionMeshJobs - 1, 0, 0}]; exists {
		t.Fatal("farthest queued section was not evicted")
	}
	if _, exists := pending[[3]int32{0, 0, 0}]; !exists {
		t.Fatal("closer queued work was evicted")
	}
}

func TestPrioritizedMeshQueueRefreshesExistingKey(t *testing.T) {
	key := [3]int32{2, 3, 4}
	pending := map[[3]int32]sectionMeshJob{
		key: {key: key, priority: 9, revision: 1},
	}
	updated := sectionMeshJob{key: key, priority: 1, revision: 2}
	if !queuePrioritizedSectionMeshJob(pending, updated, 1) {
		t.Fatal("updated job was rejected")
	}
	if got := pending[key]; got.revision != 2 || got.priority != 1 {
		t.Fatalf("queued job = %+v, want refreshed job %+v", got, updated)
	}
}

func TestPrioritizedMeshQueueDoesNotReplaceNewerRevisionWithLateOldJob(t *testing.T) {
	key := [3]int32{2, 3, 4}
	pending := map[[3]int32]sectionMeshJob{
		key: {key: key, generation: 9, revision: 12, priority: 8},
	}
	if !queuePrioritizedSectionMeshJob(pending, sectionMeshJob{key: key, generation: 9, revision: 11, priority: 0}, 1) {
		t.Fatal("late old job should be coalesced with the already queued newer revision")
	}
	if got := pending[key]; got.generation != 9 || got.revision != 12 || got.priority != 8 {
		t.Fatalf("late old job replaced the current queued mesh: %+v", got)
	}
	newer := sectionMeshJob{key: key, generation: 9, revision: 13, priority: 9}
	if !queuePrioritizedSectionMeshJob(pending, newer, 1) || pending[key] != newer {
		t.Fatalf("new revision was not retained: got %+v, want %+v", pending[key], newer)
	}
}

func TestPrioritizedMeshQueuePrefersNewGenerationOverHigherOldRevision(t *testing.T) {
	key := [3]int32{2, 3, 4}
	pending := map[[3]int32]sectionMeshJob{
		key: {key: key, generation: 8, revision: 900, priority: 1},
	}
	newWorld := sectionMeshJob{key: key, generation: 9, revision: 1, priority: 10}
	queuePrioritizedSectionMeshJob(pending, newWorld, 1)
	if got := pending[key]; got != newWorld {
		t.Fatalf("new world generation was not retained: got %+v, want %+v", got, newWorld)
	}
}

func TestDroppedMeshRebuildRemainsEligibleAfterCacheRevisionChanges(t *testing.T) {
	queued := [3]int32{1, 0, 1}
	key := [3]int32{8, 0, 8}
	pending := map[[3]int32]sectionMeshJob{
		queued: {key: queued, priority: 1},
	}
	if queuePrioritizedSectionMeshJob(pending, sectionMeshJob{key: key, priority: 20}, 1) {
		t.Fatal("distant rebuild unexpectedly displaced the nearer queued section")
	}
	if !sectionMeshNeedsRebuild(&render.Mesh{}, 4, 5) {
		t.Fatal("rejected rebuild was treated as current because an older mesh remains cached")
	}
	if sectionMeshNeedsRebuild(&render.Mesh{}, 5, 5) {
		t.Fatal("mesh with a current revision was marked stale")
	}
}
