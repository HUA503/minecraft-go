package render

import "testing"

func TestTranslucentQuadDoesNotBlendSharedDiagonalTwice(t *testing.T) {
	const blockID int32 = 2_147_483_001
	previous, hadPrevious := Textures[blockID]
	t.Cleanup(func() {
		if hadPrevious {
			Textures[blockID] = previous
		} else {
			delete(Textures, blockID)
		}
	})

	var texture BlockTexture
	for y := range texture {
		for x := range texture[y] {
			texture[y][x] = 0x80FF0000
		}
	}
	Textures[blockID] = &BlockFaceTextures{Top: texture, Bottom: texture, Side: texture}

	vertex := func(x, y float32) ScreenVertex {
		return NewScreenVertex(ScreenPoint{X: x, Y: y, Depth: 2}, 0.5, 0.5, blockID, 0, 1)
	}
	topLeft, topRight := vertex(1, 1), vertex(5, 1)
	bottomRight, bottomLeft := vertex(5, 5), vertex(1, 5)

	for _, tc := range []struct {
		name      string
		triangles [][3]ScreenVertex
	}{
		{name: "clockwise", triangles: [][3]ScreenVertex{{topLeft, topRight, bottomRight}, {topLeft, bottomRight, bottomLeft}}},
		{name: "counterclockwise", triangles: [][3]ScreenVertex{{bottomRight, topRight, topLeft}, {bottomLeft, bottomRight, topLeft}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fb := NewFramebuffer(7, 7)
			fb.Clear(0xFF000000)
			for _, triangle := range tc.triangles {
				fb.DrawTranslucentVoxelTrianglePerspective(triangle[0], triangle[1], triangle[2])
			}

			// Pixel centers (2.5, 2.5) and (3.5, 3.5) lie exactly on the
			// shared diagonal. They should receive one blend, like either side.
			for _, p := range [][2]int{{2, 2}, {3, 3}, {2, 3}, {3, 2}} {
				got := fb.Color[p[1]*fb.Width+p[0]]
				if got != 0xFF800000 {
					t.Errorf("quad pixel (%d,%d) = %#08x, want one blend %#08x", p[0], p[1], got, uint32(0xFF800000))
				}
			}
		})
	}
}
