package main

import "testing"

func TestWorldInputBlockedDuringWorldLifecycleTransitions(t *testing.T) {
	client := &Client{}
	if client.worldInputBlocked() {
		t.Fatal("normal gameplay input was unexpectedly blocked")
	}
	client.worldStarting.Store(true)
	if !client.worldInputBlocked() {
		t.Fatal("input was allowed while the world was being replaced")
	}
	client.worldStarting.Store(false)
	client.quitSaving.Store(true)
	if !client.worldInputBlocked() {
		t.Fatal("input was allowed while saving and leaving a world")
	}
}
