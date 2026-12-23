package render

import "testing"

func TestLecternBookGUIHasPageNavigationAndDraws(t *testing.T) {
	fb := NewFramebuffer(640, 480)
	for i := range fb.Color {
		fb.Color[i] = 0xFF101010
	}
	previous, next := LecternBookButtonRects(fb.Width, fb.Height)
	if previous[2] <= 0 || next[2] <= 0 || previous[0] < 0 || next[0]+next[2] > fb.Width {
		t.Fatalf("button rects previous=%v next=%v", previous, next)
	}
	fb.DrawLecternBookGUI([]string{"First page", "中文第二页"}, 0, next[0]+1, next[1]+1)
	if fb.Color[(fb.Height/2)*fb.Width+fb.Width/2] == 0xFF101010 {
		t.Fatal("lectern book screen did not draw over the framebuffer")
	}
	fb.DrawLecternBookGUI(nil, 99, -1, -1)
}
