//go:build windows

package render

import (
	"strings"
	"testing"
)

func TestPresentReportsMissingDeviceContextOnce(t *testing.T) {
	wnd := &Window{Width: 800, Height: 600}
	var calls int
	var gotErr error
	wnd.SetPresentErrorHandler(func(err error) {
		calls++
		gotErr = err
	})
	fb := NewFramebuffer(2, 2)

	wnd.Present(fb)
	wnd.Present(fb)
	if calls != 1 {
		t.Fatalf("present error callback count = %d, want one callback", calls)
	}
	if gotErr == nil || !strings.Contains(gotErr.Error(), "no GDI device context") {
		t.Fatalf("present error = %v, want missing device-context error", gotErr)
	}
}

func TestAdjustCursorVisibilityStopsAtShowCursorThreshold(t *testing.T) {
	tests := []struct {
		name    string
		visible bool
		counts  []int32
		want    int
	}{
		{name: "hide immediately", visible: false, counts: []int32{-1}, want: 1},
		{name: "hide after multiple adjustments", visible: false, counts: []int32{1, 0, -1}, want: 3},
		{name: "show after multiple adjustments", visible: true, counts: []int32{-2, -1, 0}, want: 3},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			ok := adjustCursorVisibility(tc.visible, func(bool) int32 {
				count := tc.counts[calls]
				calls++
				return count
			})
			if !ok {
				t.Fatal("adjustCursorVisibility returned false before reaching threshold")
			}
			if calls != tc.want {
				t.Fatalf("ShowCursor adjustment calls = %d, want %d", calls, tc.want)
			}
		})
	}
}

func TestAdjustCursorVisibilityBoundsUnexpectedCounter(t *testing.T) {
	calls := 0
	ok := adjustCursorVisibility(false, func(bool) int32 {
		calls++
		return 0 // A counter that never reaches the hidden threshold must not hang the window thread.
	})
	if ok {
		t.Fatal("adjustCursorVisibility returned true without reaching threshold")
	}
	if calls != maxCursorVisibilityAdjustments {
		t.Fatalf("ShowCursor adjustment calls = %d, want bounded limit %d", calls, maxCursorVisibilityAdjustments)
	}
}
