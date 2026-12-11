package render

import "testing"

func TestProcessWindowMessageBatchBoundsContinuousQueue(t *testing.T) {
	processed := 0
	continuePolling := processWindowMessageBatch(3,
		func() (bool, bool) { return true, false },
		func() { processed++ },
		func() bool { return false },
	)
	if !continuePolling {
		t.Fatal("continuous ordinary messages should return control to the main loop")
	}
	if processed != 3 {
		t.Fatalf("processed %d messages, want bounded batch of 3", processed)
	}
}

func TestProcessWindowMessageBatchPrioritizesQuitAfterLimit(t *testing.T) {
	processed := 0
	continuePolling := processWindowMessageBatch(3,
		func() (bool, bool) { return true, false },
		func() { processed++ },
		func() bool { return true },
	)
	if continuePolling {
		t.Fatal("pending quit message must stop polling even when ordinary messages flood the queue")
	}
	if processed != 3 {
		t.Fatalf("processed %d messages before checking quit, want exactly 3", processed)
	}
}

func TestProcessWindowMessageBatchStopsAtQueuedQuit(t *testing.T) {
	queued := 0
	processed := 0
	continuePolling := processWindowMessageBatch(10,
		func() (bool, bool) {
			queued++
			return true, queued == 3
		},
		func() { processed++ },
		func() bool { return false },
	)
	if continuePolling {
		t.Fatal("queued quit message should stop polling")
	}
	if processed != 2 {
		t.Fatalf("processed %d messages before quit, want 2", processed)
	}
}
