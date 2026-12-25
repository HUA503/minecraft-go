package render

import (
	"math"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func initCopperGolemStatueTextures() {
	image, ok := GetOfficialImage("entity/copper_golem/copper_golem.png")
	if !ok || image.Width < 32 || image.Height < 24 {
		return
	}
	for _, definition := range inventory.CopperGolemStatueDefinitions() {
		faces := &BlockFaceTextures{}
		faces.Top = copperGolemUV(image, 8, 0, 8, 8, definition.Oxidation)
		faces.Bottom = copperGolemUV(image, 28, 16, 8, 4, definition.Oxidation)
		faces.Side = copperGolemUV(image, 20, 20, 8, 12, definition.Oxidation)
		Textures[definition.ItemID] = faces
	}
}

func copperGolemUV(image *RawImage, x0, y0, width, height int, oxidation uint8) BlockTexture {
	var out BlockTexture
	for y := range out {
		for x := range out[y] {
			sx := x0 + x*width/16
			sy := y0 + y*height/16
			color := image.Pixels[sy*image.Width+sx]
			out[y][x] = tintCopperStatue(color, oxidation)
		}
	}
	return out
}

func tintCopperStatue(color uint32, oxidation uint8) uint32 {
	tints := [...]uint32{0xFFDC8D55, 0xFFB68A67, 0xFF78A58D, 0xFF3CAFA2}
	amounts := [...]float64{0, .20, .38, .56}
	if oxidation > 3 {
		oxidation = 3
	}
	tint, amount := tints[oxidation], amounts[oxidation]
	blend := func(from, to uint32) uint32 { return uint32(float64(from)*(1-amount) + float64(to)*amount) }
	return color&0xFF000000 | blend((color>>16)&255, (tint>>16)&255)<<16 | blend((color>>8)&255, (tint>>8)&255)<<8 | blend(color&255, tint&255)
}

func addCopperGolemStatueMesh(mesh *Mesh, x, y, z, state int32, getBlock func(int32, int32, int32) int32, isOpaque func(int32) bool) {
	itemID, _, facing, _, ok := inventory.CopperGolemStatueStateProperties(state)
	if !ok {
		return
	}
	boxes, ok := inventory.CopperGolemStatueModelBoxes(state)
	if !ok {
		return
	}
	start := len(mesh.Vertices)
	offsets := [6][3]int32{{1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0}, {0, 0, 1}, {0, 0, -1}}
	for _, box := range boxes {
		for face, offset := range offsets {
			if copperStatueFaceCovered(box, boxes, face) {
				continue
			}
			if blockBoxTouchesCellBoundary(box, face) && isOpaque(getBlock(x+offset[0], y+offset[1], z+offset[2])) {
				continue
			}
			base := len(mesh.Vertices)
			addFaceQuad(mesh, x, y, z, face, itemID, getBlock, isOpaque)
			for i := base; i < len(mesh.Vertices); i++ {
				v := &mesh.Vertices[i]
				v.X = float32(x) + box.MinX + (v.X-float32(x))*(box.MaxX-box.MinX)
				v.Y = float32(y) + box.MinY + (v.Y-float32(y))*(box.MaxY-box.MinY)
				v.Z = float32(z) + box.MinZ + (v.Z-float32(z))*(box.MaxZ-box.MinZ)
				v.BlockID = itemID
			}
		}
	}
	angle := [...]float64{math.Pi, math.Pi / 2, 0, -math.Pi / 2}[facing]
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
		if face == 0 || face == 1 || face == 4 || face == 5 {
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
}

func copperStatueFaceCovered(box inventory.BlockBox, boxes []inventory.BlockBox, face int) bool {
	for _, other := range boxes {
		if other == box {
			continue
		}
		switch face {
		case 0:
			if box.MaxX == other.MinX && covers(box.MinY, box.MaxY, other.MinY, other.MaxY) && covers(box.MinZ, box.MaxZ, other.MinZ, other.MaxZ) {
				return true
			}
		case 1:
			if box.MinX == other.MaxX && covers(box.MinY, box.MaxY, other.MinY, other.MaxY) && covers(box.MinZ, box.MaxZ, other.MinZ, other.MaxZ) {
				return true
			}
		case 2:
			if box.MaxY == other.MinY && covers(box.MinX, box.MaxX, other.MinX, other.MaxX) && covers(box.MinZ, box.MaxZ, other.MinZ, other.MaxZ) {
				return true
			}
		case 3:
			if box.MinY == other.MaxY && covers(box.MinX, box.MaxX, other.MinX, other.MaxX) && covers(box.MinZ, box.MaxZ, other.MinZ, other.MaxZ) {
				return true
			}
		case 4:
			if box.MaxZ == other.MinZ && covers(box.MinX, box.MaxX, other.MinX, other.MaxX) && covers(box.MinY, box.MaxY, other.MinY, other.MaxY) {
				return true
			}
		case 5:
			if box.MinZ == other.MaxZ && covers(box.MinX, box.MaxX, other.MinX, other.MaxX) && covers(box.MinY, box.MaxY, other.MinY, other.MaxY) {
				return true
			}
		}
	}
	return false
}

func covers(face0, face1, other0, other1 float32) bool { return other0 <= face0 && other1 >= face1 }
