package main

import (
	"testing"
	"time"
)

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
