package main

import "testing"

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
