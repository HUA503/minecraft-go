package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestConduitTextureAndMesh(t *testing.T) {
	texture, ok := Textures[inventory.ItemConduit]
	if !ok || texture == nil {
		t.Fatal("missing bundled conduit texture")
	}
	mesh := &Mesh{}
	addBlockBoxesMesh(mesh, 0, 64, 0, inventory.ItemConduit, inventory.ConduitModelBoxes(), func(int32, int32, int32) int32 { return inventory.ItemAir }, func(state int32) bool { return state != inventory.ItemAir })
	if len(mesh.Vertices) == 0 || len(mesh.Indices) == 0 {
		t.Fatal("conduit model produced no render geometry")
	}
}
