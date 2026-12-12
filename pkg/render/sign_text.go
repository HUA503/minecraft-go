package render

import (
	"math"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

const signTextTextureWidth = 96
const signTextTextureHeight = 48

var signTextColors = map[string]uint32{
	"black": 0xFF000000, "dark_blue": 0xFF0000AA, "dark_green": 0xFF00AA00, "dark_aqua": 0xFF00AAAA,
	"dark_red": 0xFFAA0000, "dark_purple": 0xFFAA00AA, "gold": 0xFFFFAA00, "gray": 0xFFAAAAAA,
	"dark_gray": 0xFF555555, "blue": 0xFF5555FF, "green": 0xFF55FF55, "aqua": 0xFF55FFFF,
	"red": 0xFFFF5555, "light_purple": 0xFFFF55FF, "yellow": 0xFFFFFF55, "white": 0xFFFFFFFF,
}

// SignTextNormal returns the face normal used by a sign board for the selected
// side. Front points outward from the board's stored facing; back points the
// opposite direction.
func SignTextNormal(state int32, front bool) ([3]float64, bool) {
	normal := [3]float64{}
	if _, facing, _, ok := inventory.WallHangingSignStateProperties(state); ok {
		normal = signFacingVector(facing)
	} else if _, rotation, _, _, ok := inventory.HangingSignStateProperties(state); ok {
		angle := float64(rotation) * 2 * math.Pi / 16
		normal = [3]float64{math.Sin(angle), 0, math.Cos(angle)}
	} else {
		_, rotation, facing, wall, _, ok := inventory.SignStateProperties(state)
		if !ok {
			return normal, false
		}
		if wall {
			normal = signFacingVector(facing)
		} else {
			angle := float64(rotation) * 2 * math.Pi / 16
			normal = [3]float64{math.Sin(angle), 0, math.Cos(angle)}
		}
	}
	if !front {
		normal[0], normal[2] = -normal[0], -normal[2]
	}
	return normal, true
}

func signFacingVector(facing inventory.SignFacing) [3]float64 {
	switch facing {
	case inventory.SignFacingNorth:
		return [3]float64{0, 0, -1}
	case inventory.SignFacingSouth:
		return [3]float64{0, 0, 1}
	case inventory.SignFacingWest:
		return [3]float64{-1, 0, 0}
	default:
		return [3]float64{1, 0, 0}
	}
}

// DrawWorldSignText draws plain-text sign messages onto the matching physical
// sign plane. Alpha-zero texture pixels preserve the board texture beneath.
func (fb *Framebuffer) DrawWorldSignText(transform CameraTransform, pos world.BlockPos, state int32, lines [4]string, front bool, colorName string, glowing bool) {
	if fb == nil || fb.Width <= 0 || fb.Height <= 0 || len(fb.Color) < fb.Width*fb.Height || len(fb.Depth) < fb.Width*fb.Height {
		return
	}
	normal, ok := SignTextNormal(state, front)
	if !ok {
		return
	}
	texture := signTextTexture(lines, colorName, glowing)
	if texture == nil {
		return
	}
	_, _, _, minY, maxY := signBoardPlacement(state)
	center := [3]float64{float64(pos.X) + .5, float64(pos.Y) + (minY+maxY)/2, float64(pos.Z) + .5}
	right := [3]float64{-normal[2], 0, normal[0]}
	const halfWidth = .34
	const halfHeight = .19
	const surfaceOffset = .02
	point := func(horizontal, vertical float64) [3]float64 {
		return [3]float64{
			center[0] + right[0]*horizontal + normal[0]*surfaceOffset,
			center[1] + vertical,
			center[2] + right[2]*horizontal + normal[2]*surfaceOffset,
		}
	}
	bottomLeft := point(-halfWidth, -halfHeight)
	topLeft := point(-halfWidth, halfHeight)
	topRight := point(halfWidth, halfHeight)
	bottomRight := point(halfWidth, -halfHeight)
	drawTexturedWorldTriangle(fb, transform, [3][3]float64{bottomLeft, topLeft, topRight}, [3][2]float32{{0, 1}, {0, 0}, {1, 0}}, texture)
	drawTexturedWorldTriangle(fb, transform, [3][3]float64{bottomLeft, topRight, bottomRight}, [3][2]float32{{0, 1}, {1, 0}, {1, 1}}, texture)
}

func signBoardPlacement(state int32) (itemID int32, rotation int, attached bool, minY, maxY float64) {
	if itemID, _, _, ok := inventory.WallHangingSignStateProperties(state); ok {
		return itemID, 0, false, .2, .7
	}
	if itemID, rotation, attached, _, ok := inventory.HangingSignStateProperties(state); ok {
		return itemID, rotation, attached, .15, .65
	}
	itemID, rotation, _, wall, _, ok := inventory.SignStateProperties(state)
	if !ok || wall {
		return itemID, rotation, false, .25, .75
	}
	return itemID, rotation, false, .25, .75
}

func signTextTexture(lines [4]string, colorName string, glowing bool) *RawImage {
	buffer := &Framebuffer{
		Width:  signTextTextureWidth,
		Height: signTextTextureHeight,
		Color:  make([]uint32, signTextTextureWidth*signTextTextureHeight),
	}
	ink := signTextColor(colorName)
	if glowing {
		ink = brightenSignInk(ink)
	}
	for index, line := range lines {
		x := 2
		for _, character := range line {
			if x >= signTextTextureWidth-2 {
				break
			}
			x += buffer.DrawChar5x7(x, 1+index*11, character, ink, 1)
		}
	}
	return &RawImage{Width: buffer.Width, Height: buffer.Height, Pixels: buffer.Color}
}

func signTextColor(name string) uint32 {
	if color, ok := signTextColors[name]; ok {
		return color
	}
	return signTextColors["black"]
}

func brightenSignInk(color uint32) uint32 {
	brighten := func(channel uint32) uint32 { return min(255, channel+32) }
	return 0xFF000000 | brighten((color>>16)&0xFF)<<16 | brighten((color>>8)&0xFF)<<8 | brighten(color&0xFF)
}

func drawTexturedWorldTriangle(fb *Framebuffer, transform CameraTransform, points [3][3]float64, uvs [3][2]float32, texture *RawImage) {
	var view [3]ViewVertex
	for index, point := range points {
		x, y, z := transform.ToViewSpace(point[0], point[1], point[2])
		view[index] = ViewVertex{X: x, Y: y, Z: z, U: uvs[index][0], V: uvs[index][1]}
	}
	clipped, count := ClipTriangleNear(view[0], view[1], view[2], .10)
	for index := 0; index < count; index++ {
		tri := clipped[index]
		p0 := transform.ProjectViewToScreen(tri.V0.X, tri.V0.Y, tri.V0.Z)
		p1 := transform.ProjectViewToScreen(tri.V1.X, tri.V1.Y, tri.V1.Z)
		p2 := transform.ProjectViewToScreen(tri.V2.X, tri.V2.Y, tri.V2.Z)
		fb.DrawTexturedTriangle(p0, p1, p2,
			tri.V0.U, tri.V0.V, tri.V1.U, tri.V1.V, tri.V2.U, tri.V2.V,
			texture, 0)
	}
}
