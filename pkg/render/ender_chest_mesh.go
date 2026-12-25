package render

import (
	"math"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

const enderChestModelTextureBase int32 = 99000

func enderChestModelTextureID(part, face int) int32 {
	return enderChestModelTextureBase + int32(part*6+face)
}

// initEnderChestModelTextures registers the exact chest-atlas regions used by
// the lid and body. Each model face receives its own 16x16 crop so the mesh
// can rotate without distorting the Java chest UV layout.
func initEnderChestModelTextures() {
	image, ok := GetOfficialImage("entity/chest/ender.png")
	if !ok || image.Width != 64 || image.Height != 64 {
		return
	}
	patches := [2][6][2]int{
		// body: right, left, top, bottom, front, back
		{{28, 33}, {14, 33}, {14, 19}, {28, 19}, {42, 33}, {0, 33}},
		// lid: right, left, top, bottom, front, back
		{{28, 14}, {14, 14}, {28, 0}, {14, 0}, {42, 14}, {0, 14}},
	}
	for part := range patches {
		for face, origin := range patches[part] {
			crop := cropEnderChestTexture(image, origin[0], origin[1], 14, 14)
			id := enderChestModelTextureID(part, face)
			Textures[id] = &BlockFaceTextures{Top: crop, Bottom: crop, Side: crop}
		}
	}
	// The lock is a 2x4 rectangle from the lock face of the Java model.
	lock := cropEnderChestTexture(image, 4, 1, 2, 4)
	Textures[enderChestModelTextureID(2, 0)] = &BlockFaceTextures{Top: lock, Bottom: lock, Side: lock}
}

func cropEnderChestTexture(image *RawImage, x0, y0, width, height int) BlockTexture {
	var out BlockTexture
	for y := range out {
		for x := range out[y] {
			sx := x0 + x*width/len(out[y])
			sy := y0 + y*height/len(out)
			out[y][x] = image.Pixels[sy*image.Width+sx]
		}
	}
	return out
}

func addEnderChestMesh(mesh *Mesh, x, y, z, state int32, getBlock func(int32, int32, int32) int32, isOpaque func(int32) bool) {
	facing, _, ok := inventory.EnderChestStateProperties(state)
	if !ok {
		return
	}
	addChestModelMesh(mesh, x, y, z, state, facing, enderChestModelTextureID, getBlock, isOpaque)
}

func addCopperChestMesh(mesh *Mesh, x, y, z, state int32, getBlock func(int32, int32, int32) int32, isOpaque func(int32) bool) {
	itemID, facing, _, _, _, ok := inventory.CopperChestStateProperties(state)
	if !ok {
		return
	}
	textureID := func(part, face int) int32 { return copperChestModelTextureID(itemID, part, face) }
	addChestModelMesh(mesh, x, y, z, state, facing, textureID, getBlock, isOpaque)
}

func addChestModelMesh(mesh *Mesh, x, y, z, blockID int32, facing int, textureID func(part, face int) int32, getBlock func(int32, int32, int32) int32, isOpaque func(int32) bool) {
	body := inventory.BlockBox{MinX: 1.0 / 16, MinY: 0, MinZ: 1.0 / 16, MaxX: 15.0 / 16, MaxY: 10.0 / 16, MaxZ: 15.0 / 16}
	lid := inventory.BlockBox{MinX: 1.0 / 16, MinY: 10.0 / 16, MinZ: 1.0 / 16, MaxX: 15.0 / 16, MaxY: 14.0 / 16, MaxZ: 15.0 / 16}
	start := len(mesh.Vertices)
	addChestModelBox(mesh, x, y, z, blockID, body, 0, textureID, getBlock, isOpaque)
	addChestModelBox(mesh, x, y, z, blockID, lid, 1, textureID, getBlock, isOpaque)
	// A small lock sits on the south-facing front of the lid/body seam.
	addChestModelLock(mesh, x, y, z, blockID, textureID, getBlock, isOpaque)
	angle := [...]float64{math.Pi, -math.Pi / 2, 0, math.Pi / 2}[facing]
	rotateChestVertices(mesh, start, x, z, angle)
}

func addChestModelBox(mesh *Mesh, x, y, z, blockID int32, box inventory.BlockBox, part int, textureID func(part, face int) int32, getBlock func(int32, int32, int32) int32, isOpaque func(int32) bool) {
	// The body top and lid bottom are internal model faces.
	for face := 0; face < 6; face++ {
		if (part == 0 && face == 2) || (part == 1 && face == 3) {
			continue
		}
		offset := NeighborOffsets[face]
		neighbor := getBlock(x+offset[0], y+offset[1], z+offset[2])
		if blockBoxTouchesCellBoundary(box, face) && isOpaque(neighbor) {
			continue
		}
		base := len(mesh.Vertices)
		addFaceQuad(mesh, x, y, z, face, blockID, getBlock, isOpaque)
		for i := base; i < len(mesh.Vertices); i++ {
			vertex := &mesh.Vertices[i]
			vertex.X = float32(x) + box.MinX + (vertex.X-float32(x))*(box.MaxX-box.MinX)
			vertex.Y = float32(y) + box.MinY + (vertex.Y-float32(y))*(box.MaxY-box.MinY)
			vertex.Z = float32(z) + box.MinZ + (vertex.Z-float32(z))*(box.MaxZ-box.MinZ)
			vertex.BlockID = textureID(part, face)
		}
	}
}

func addChestModelLock(mesh *Mesh, x, y, z, blockID int32, textureID func(part, face int) int32, getBlock func(int32, int32, int32) int32, isOpaque func(int32) bool) {
	base := len(mesh.Vertices)
	addFaceQuad(mesh, x, y, z, 4, blockID, getBlock, isOpaque)
	for i := base; i < len(mesh.Vertices); i++ {
		vertex := &mesh.Vertices[i]
		vertex.X = float32(x) + 7.0/16 + (vertex.X-float32(x))*(2.0/16)
		vertex.Y = float32(y) + 7.0/16 + (vertex.Y-float32(y))*(4.0/16)
		vertex.Z = float32(z) + 1
		vertex.BlockID = textureID(2, 0)
	}
}

func rotateChestVertices(mesh *Mesh, start int, x, z int32, angle float64) {
	if angle == 0 {
		return
	}
	sinYaw, cosYaw := math.Sin(angle), math.Cos(angle)
	for i := start; i < len(mesh.Vertices); i++ {
		vertex := &mesh.Vertices[i]
		dx, dz := float64(vertex.X-float32(x)-.5), float64(vertex.Z-float32(z)-.5)
		vertex.X = float32(x) + .5 + float32(dx*cosYaw-dz*sinYaw)
		vertex.Z = float32(z) + .5 + float32(dx*sinYaw+dz*cosYaw)
		face := int(vertex.FaceIndex)
		var nx, nz float64
		switch face {
		case 0:
			nx = 1
		case 1:
			nx = -1
		case 4:
			nz = 1
		case 5:
			nz = -1
		default:
			continue
		}
		rx, rz := nx*cosYaw-nz*sinYaw, nx*sinYaw+nz*cosYaw
		switch {
		case math.Abs(rx) >= math.Abs(rz) && rx > 0:
			vertex.FaceIndex = 0
		case math.Abs(rx) >= math.Abs(rz):
			vertex.FaceIndex = 1
		case rz > 0:
			vertex.FaceIndex = 4
		default:
			vertex.FaceIndex = 5
		}
	}
}
