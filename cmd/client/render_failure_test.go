package main

import (
	"strings"
	"testing"
)

func TestRenderFailureErrorOnlyFailsAfterConsecutivePanicLimit(t *testing.T) {
	for _, panics := range []int{0, 1, 2} {
		if err := renderFailureError(panics); err != nil {
			t.Errorf("%d consecutive render panics returned error %v", panics, err)
		}
	}

	err := renderFailureError(3)
	if err == nil || !strings.Contains(err.Error(), "3 consecutive frames") {
		t.Fatalf("3 consecutive render panics returned %v, want diagnostic error", err)
	}
}
