package render

import "testing"

func TestMultiplayerScreensRenderAndExposeHitRegions(t *testing.T) {
	for _, size := range [][2]int{{320, 240}, {640, 480}, {1200, 700}} {
		fb := NewFramebuffer(size[0], size[1])
		buttons := fb.DrawMultiplayerScreen([]ServerListEntry{{Name: "Test server", Address: "localhost:25565"}}, 0, "", 0, 0)
		for name, rect := range map[string][4]int{
			"join": buttons.Join, "direct": buttons.Direct, "add": buttons.Add,
			"edit": buttons.Edit, "delete": buttons.Delete, "done": buttons.Done,
		} {
			if rect[2] <= 0 || rect[3] <= 0 {
				t.Fatalf("size %v: %s hit region is empty: %v", size, name, rect)
			}
		}
		if len(buttons.Rows) != 1 || buttons.Rows[0][2] <= 0 {
			t.Fatalf("size %v: expected a server row hit region, got %v", size, buttons.Rows)
		}
		name, address, primary, cancel := fb.DrawServerEntryScreen("添加服务器", "Local", "localhost:25565", "", 0, 0, 0)
		if name[2] <= 0 || address[2] <= 0 || primary[2] <= 0 || cancel[2] <= 0 {
			t.Fatalf("size %v: form hit regions missing: %v %v %v %v", size, name, address, primary, cancel)
		}
	}
}
