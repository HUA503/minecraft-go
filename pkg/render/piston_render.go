package render

import (
	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func addPistonBlockMesh(mesh *Mesh, x, y, z, state int32, getBlock func(int32, int32, int32) int32, isOpaque func(int32) bool) {
	itemID, facing, _, ok := inventory.PistonStatePropertiesExtended(state)
	if !ok {
		return
	}
	base := len(mesh.Vertices)
	addBlockBoxesMesh(mesh, x, y, z, state, []inventory.BlockBox{{MinX: 0, MinY: 0, MinZ: 0, MaxX: 1, MaxY: 1, MaxZ: 1}}, getBlock, isOpaque)
	for index := base; index < len(mesh.Vertices); index++ {
		mesh.Vertices[index].BlockID = inventory.PistonBlockState(itemID, facing)
	}
}

func addPistonHeadMesh(mesh *Mesh, x, y, z, state int32, getBlock func(int32, int32, int32) int32, isOpaque func(int32) bool) {
	boxes, ok := inventory.PistonHeadModelBoxes(state)
	if !ok {
		return
	}
	base := len(mesh.Vertices)
	addBlockBoxesMesh(mesh, x, y, z, state, boxes, getBlock, isOpaque)
	for index := base; index < len(mesh.Vertices); index++ {
		mesh.Vertices[index].BlockID = state
	}
}
