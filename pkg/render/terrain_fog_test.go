package render

import "testing"

func TestTerrainFogRangeTracksChunkStreamRadius(t *testing.T) {
	if start, end := TerrainFogRangeForChunkRadius(0); start != 20 || end != 33 {
		t.Fatalf("zero-radius fallback fog=(%g,%g), want legacy (20,33)", start, end)
	}
	start2, end2 := TerrainFogRangeForChunkRadius(2)
	start3, end3 := TerrainFogRangeForChunkRadius(3)
	if start2 != 20 || end2 != 48 {
		t.Fatalf("radius-2 fog=(%g,%g), want (20,48)", start2, end2)
	}
	if start3 != 32 || end3 != 64 {
		t.Fatalf("radius-3 fog=(%g,%g), want (32,64)", start3, end3)
	}
	if end3 <= end2 {
		t.Fatalf("increasing stream radius did not extend visible terrain: radius2 end=%g radius3 end=%g", end2, end3)
	}
}

func TestSetTerrainFogRangeRejectsInvalidValues(t *testing.T) {
	fb := NewFramebuffer(2, 2)
	fb.SetTerrainFogRange(12, 48)
	fb.SetTerrainFogRange(48, 12)
	fb.SetTerrainFogRange(-1, 48)
	if fb.fogStartDistance != 12 || fb.fogEndDistance != 48 {
		t.Fatalf("invalid fog range changed configured values to (%g,%g)", fb.fogStartDistance, fb.fogEndDistance)
	}
}
