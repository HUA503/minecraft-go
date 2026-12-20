package render

import "github.com/HUA503/minecraft-go/pkg/inventory"

func addCauldronMesh(mesh *Mesh, x, y, z int32, boxes []inventory.BlockBox, getBlock func(int32, int32, int32) int32, isOpaque func(int32) bool) {
	for element, box := range boxes {
		for face, offset := range NeighborOffsets {
			if element == 0 && face == 3 {
				continue
			} // hidden underside
			if blockBoxTouchesCellBoundary(box, face) && isOpaque(getBlock(x+offset[0], y+offset[1], z+offset[2])) {
				continue
			}
			texture := inventory.CauldronOuterTextureID
			if element == 0 {
				texture = inventory.CauldronBottomTextureID
			}
			if element > 0 && (face == 2 || (element == 1 && face == 0) || (element == 2 && face == 1) || (element == 3 && face == 4) || (element == 4 && face == 5)) {
				texture = inventory.CauldronInnerTextureID
			}
			base := len(mesh.Vertices)
			addFaceQuad(mesh, x, y, z, face, texture, getBlock, isOpaque)
			for i := base; i < len(mesh.Vertices); i++ {
				vertex := &mesh.Vertices[i]
				vertex.X = float32(x) + box.MinX + (vertex.X-float32(x))*(box.MaxX-box.MinX)
				vertex.Y = float32(y) + box.MinY + (vertex.Y-float32(y))*(box.MaxY-box.MinY)
				vertex.Z = float32(z) + box.MinZ + (vertex.Z-float32(z))*(box.MaxZ-box.MinZ)
				vertex.BlockID = texture
			}
		}
	}
}
