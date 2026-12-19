package main

import (
	"slices"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/render"
)

func TestCompareTranslucentTrianglesPreservesDepthAndTieBreakOrder(t *testing.T) {
	makeTriangle := func(depth float64, blockID int32, face int, y, x, vertexDepth float32, marker int32) translucentTriangle {
		return translucentTriangle{
			depth: depth, blockID: blockID, faceIndex: face,
			v0: render.ScreenVertex{X: x, Y: y, Depth: vertexDepth},
			v1: render.ScreenVertex{X: float32(marker)},
		}
	}
	triangles := []translucentTriangle{
		makeTriangle(2, 2, 0, 0, 0, 1, 1), // far depth wins
		makeTriangle(2, 1, 1, 0, 0, 1, 2), // lower block ID wins equal depth
		makeTriangle(2, 1, 0, 1, 0, 1, 3), // lower face wins before Y
		makeTriangle(2, 1, 0, 0, 1, 1, 4), // lower Y wins before X
		makeTriangle(2, 1, 0, 0, 0, 2, 5), // lower vertex depth wins after X
		makeTriangle(2, 1, 0, 0, 0, 1, 7), // geometry breaks formerly ambiguous ties
		makeTriangle(2, 1, 0, 0, 0, 1, 6),
		makeTriangle(1, 0, 0, 0, 0, 0, 8), // near depth last
	}
	slices.SortStableFunc(triangles, compareTranslucentTriangles)
	want := []int32{6, 7, 5, 4, 3, 2, 1, 8}
	for index, triangle := range triangles {
		if got := int32(triangle.v1.X); got != want[index] {
			t.Fatalf("sorted marker[%d]=%d, want %d", index, got, want[index])
		}
	}
}
