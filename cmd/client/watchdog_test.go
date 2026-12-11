package main

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestCaptureGoroutineStacksExpandsUntilDumpFits(t *testing.T) {
	fullDump := bytes.Repeat([]byte("goroutine stack\n"), 256)
	var sizes []int
	got := captureGoroutineStacks(func(buffer []byte, all bool) int {
		if !all {
			t.Fatal("stack capture did not request all goroutines")
		}
		sizes = append(sizes, len(buffer))
		return copy(buffer, fullDump)
	}, 8, 8192)
	if !bytes.Equal(got, fullDump) {
		t.Fatalf("captured dump length=%d, want complete length=%d", len(got), len(fullDump))
	}
	if len(sizes) < 2 || sizes[0] != 8 || sizes[len(sizes)-1] < len(fullDump) {
		t.Fatalf("capture buffer sizes=%v did not grow to fit dump", sizes)
	}
}

func TestCaptureGoroutineStacksMarksSizeLimit(t *testing.T) {
	got := captureGoroutineStacks(func(buffer []byte, _ bool) int {
		for i := range buffer {
			buffer[i] = 'x'
		}
		return len(buffer)
	}, 8, 16)
	if !strings.Contains(string(got), "output may be truncated") {
		t.Fatalf("size-limited stack dump has no truncation marker: %q", got[len(got)-80:])
	}
}

func TestStopClientStallWatchdogWaitsForMonitor(t *testing.T) {
	done := make(chan struct{})
	stopped := make(chan struct{})
	finished := make(chan struct{})
	go func() {
		<-done
		time.Sleep(10 * time.Millisecond)
		close(stopped)
	}()
	go func() {
		stopClientStallWatchdog(done, stopped)
		close(finished)
	}()

	select {
	case <-finished:
	case <-time.After(time.Second):
		t.Fatal("shutdown did not wait for the watchdog goroutine")
	}
}
