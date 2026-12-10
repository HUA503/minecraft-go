package render

import "testing"

func TestRequestCloseStopsEventPollingWithoutCreatingNativeWindow(t *testing.T) {
	wnd := &Window{}
	wnd.RequestClose()
	if !wnd.Closed {
		t.Fatal("RequestClose did not mark the window closed")
	}
	if wnd.PollEvents() {
		t.Fatal("PollEvents continued after a close request")
	}
}
