package render

import (
	"github.com/HUA503/minecraft-go/pkg/inventory"
)

type anvilFaceUV struct {
	face int
	uv   [4]float32 // Minecraft's 0..16 texture-space rectangle
	turn int
}

// Face order follows the vanilla template_anvil element definitions. Keeping
// the explicit face list prevents the missing underside/hidden faces from
// becoming visible when the block is viewed from below.
var anvilElementFaces = [][]anvilFaceUV{
	{
		{face: 3, uv: [4]float32{2, 2, 14, 14}, turn: 180}, {face: 2, uv: [4]float32{2, 2, 14, 14}, turn: 180},
		{face: 5, uv: [4]float32{2, 12, 14, 16}}, {face: 4, uv: [4]float32{2, 12, 14, 16}},
		{face: 1, uv: [4]float32{0, 2, 4, 14}, turn: 90}, {face: 0, uv: [4]float32{4, 2, 0, 14}, turn: 270},
	},
	{
		{face: 2, uv: [4]float32{4, 3, 12, 13}, turn: 180},
		{face: 5, uv: [4]float32{4, 11, 12, 12}}, {face: 4, uv: [4]float32{4, 11, 12, 12}},
		{face: 1, uv: [4]float32{4, 3, 5, 13}, turn: 90}, {face: 0, uv: [4]float32{5, 3, 4, 13}, turn: 270},
	},
	{
		{face: 5, uv: [4]float32{6, 6, 10, 11}}, {face: 4, uv: [4]float32{6, 6, 10, 11}},
		{face: 1, uv: [4]float32{5, 4, 10, 12}, turn: 90}, {face: 0, uv: [4]float32{10, 4, 5, 12}, turn: 270},
	},
	{
		{face: 3, uv: [4]float32{3, 0, 13, 16}, turn: 180}, {face: 2, uv: [4]float32{3, 0, 13, 16}, turn: 180},
		{face: 5, uv: [4]float32{3, 0, 13, 6}}, {face: 4, uv: [4]float32{3, 0, 13, 6}},
		{face: 1, uv: [4]float32{10, 0, 16, 16}, turn: 90}, {face: 0, uv: [4]float32{16, 0, 10, 16}, turn: 270},
	},
}

func addAnvilMesh(mesh *Mesh, x, y, z, state int32, boxes []inventory.BlockBox, getBlock func(int32, int32, int32) int32, isOpaque func(int32) bool) {
	for element, box := range boxes {
		for _, modelFace := range anvilElementFaces[element] {
			offset := NeighborOffsets[modelFace.face]
			if blockBoxTouchesCellBoundary(box, modelFace.face) && isOpaque(getBlock(x+offset[0], y+offset[1], z+offset[2])) {
				continue
			}
			base := len(mesh.Vertices)
			addFaceQuad(mesh, x, y, z, modelFace.face, state, getBlock, isOpaque)
			u0, v0, u1, v1 := modelFace.uv[0]/16, modelFace.uv[1]/16, modelFace.uv[2]/16, modelFace.uv[3]/16
			for i := base; i < len(mesh.Vertices); i++ {
				vertex := &mesh.Vertices[i]
				vertex.X = float32(x) + box.MinX + (vertex.X-float32(x))*(box.MaxX-box.MinX)
				vertex.Y = float32(y) + box.MinY + (vertex.Y-float32(y))*(box.MaxY-box.MinY)
				vertex.Z = float32(z) + box.MinZ + (vertex.Z-float32(z))*(box.MaxZ-box.MinZ)
				vertex.U, vertex.V = rotateModelUV(vertex.U, vertex.V, u0, v0, u1, v1, modelFace.turn)
			}
		}
	}
}

func rotateModelUV(u, v, u0, v0, u1, v1 float32, turn int) (float32, float32) {
	a, b := u, v
	for i := 0; i < turn/90; i++ {
		a, b = 1-b, a
	}
	return u0 + a*(u1-u0), v0 + b*(v1-v0)
}
