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
