package render

import (
	"math"
	"reflect"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestBuildSectionMeshAtOriginPreservesBlockSizeAtWorldBorder(t *testing.T) {
	originX, originY, originZ := int32(world.WorldBorderLimit), int32(64), -int32(world.WorldBorderLimit)
	mesh := BuildSectionMeshAtOrigin(func(x, y, z int32) int32 {
		if x == originX && y == originY && z == originZ {
			return 1
		}
		return 0
	}, originX, originY, originZ)
	if mesh.OriginX != originX || mesh.OriginY != originY || mesh.OriginZ != originZ {
		t.Fatalf("mesh origin=(%d,%d,%d), want (%d,%d,%d)", mesh.OriginX, mesh.OriginY, mesh.OriginZ, originX, originY, originZ)
	}
	if len(mesh.Vertices) != 24 || len(mesh.Indices) != 36 {
		t.Fatalf("single border block mesh=%d vertices/%d indices, want 24/36", len(mesh.Vertices), len(mesh.Indices))
	}
	minX, minY, minZ := math.Inf(1), math.Inf(1), math.Inf(1)
	maxX, maxY, maxZ := math.Inf(-1), math.Inf(-1), math.Inf(-1)
	for _, vertex := range mesh.Vertices {
		x, y, z := mesh.WorldPosition(vertex)
		if x < minX {
			minX = x
		}
		if y < minY {
			minY = y
		}
		if z < minZ {
			minZ = z
		}
		if x > maxX {
			maxX = x
		}
		if y > maxY {
			maxY = y
		}
		if z > maxZ {
			maxZ = z
		}
	}
	if minX != float64(originX) || maxX != float64(originX+1) ||
		minY != float64(originY) || maxY != float64(originY+1) ||
		minZ != float64(originZ) || maxZ != float64(originZ+1) {
		t.Fatalf("border block world bounds=(%v..%v,%v..%v,%v..%v), want unit cube at (%d,%d,%d)",
			minX, maxX, minY, maxY, minZ, maxZ, originX, originY, originZ)
	}
	if float32(originX) != float32(originX+1) {
		t.Fatal("test setup does not reproduce absolute float32 coordinate collapse")
	}
}

func TestBuildSectionMeshAtOriginWithLocalDataMatchesWorldCallbacks(t *testing.T) {
	const originX, originY, originZ = int32(32), int32(64), int32(-48)
	blockAt := func(x, y, z int32) int32 {
		if x == originX && y == originY && z == originZ {
			return 1
		}
		if x == originX+1 && y == originY && z == originZ {
			return 9
		}
		return 0
	}
	biomeAt := func(x, y, z int32) int32 {
		return (x/4 + y/4 + z/4) & 3
	}
	worldMesh := BuildSectionMeshAtOriginWithBiomeAndBannerPatterns(
		blockAt,
		func(int32, int32, int32) []inventory.BannerPattern { return nil },
		biomeAt,
		originX, originY, originZ,
	)
	localMesh := BuildSectionMeshAtOriginWithLocalData(
		func(x, y, z int32) int32 { return blockAt(originX+x, originY+y, originZ+z) },
		func(int32, int32, int32) []inventory.BannerPattern { return nil },
		func(x, y, z int32) int32 { return biomeAt(originX+x, originY+y, originZ+z) },
		originX, originY, originZ,
	)
	if !reflect.DeepEqual(localMesh, worldMesh) {
		t.Fatal("local-coordinate mesh differs from world-coordinate mesh")
	}
}
