package main

import (
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
)

func TestRunSectionMeshBatchUsesBoundedParallelWorkers(t *testing.T) {
	const jobs = 12
	const workers = 3
	batch := make([]sectionMeshJob, jobs)
	for i := range batch {
		batch[i].key = [3]int32{int32(i), 0, 0}
	}

	var active, started, peak atomic.Int32
	var completed [jobs]atomic.Int32
	release := make(chan struct{})
	var releaseOnce sync.Once
	runSectionMeshBatch(batch, workers, func(job sectionMeshJob) {
		current := active.Add(1)
		defer active.Add(-1)
		for observed := peak.Load(); current > observed; observed = peak.Load() {
			if peak.CompareAndSwap(observed, current) {
				break
			}
		}
		if started.Add(1) == workers {
			releaseOnce.Do(func() { close(release) })
		}
		<-release
		completed[job.key[0]].Add(1)
	})

	if got := peak.Load(); got != workers {
		t.Fatalf("peak concurrent section jobs = %d, want %d", got, workers)
	}
	for index := range completed {
		if got := completed[index].Load(); got != 1 {
			t.Errorf("section job %d processed %d times, want once", index, got)
		}
	}
}

func TestMeshBuildWorkerCountIsBoundedAndKeepsCapacityForMainThread(t *testing.T) {
	got := meshBuildWorkerCount()
	if got < 1 || got > maxConcurrentMeshBuilds {
		t.Fatalf("mesh worker count = %d, want 1..%d", got, maxConcurrentMeshBuilds)
	}
	if processors := runtime.GOMAXPROCS(0); processors > 1 && got >= processors {
		t.Fatalf("mesh worker count = %d consumes all %d logical processors", got, processors)
	}
}

func BenchmarkBuildTerrainMeshBatch(b *testing.B) {
	engine := benchmarkTerrainSectionEngine()
	var batch []sectionMeshJob
	for chunkZ := int32(-1); chunkZ <= 1; chunkZ++ {
		for chunkX := int32(-1); chunkX <= 1; chunkX++ {
			for sectionY := int32(3); sectionY <= 6; sectionY++ {
				batch = append(batch, sectionMeshJob{key: [3]int32{chunkX, sectionY, chunkZ}})
			}
		}
	}
	for _, test := range []struct {
		name    string
		workers int
	}{
		{name: "serial", workers: 1},
		{name: "bounded_parallel", workers: meshBuildWorkerCount()},
	} {
		b.Run(test.name, func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				runSectionMeshBatch(batch, test.workers, func(job sectionMeshJob) {
					buildSectionMeshSafely(engine, job.key)
				})
			}
		})
	}
}
