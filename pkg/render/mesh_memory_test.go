package render

import (
	"testing"
	"unsafe"
)

func TestVertexStaysCompactForLargeChunkMeshes(t *testing.T) {
	if size := unsafe.Sizeof(Vertex{}); size > 44 {
		t.Fatalf("mesh vertex size = %d bytes, want at most 44 bytes", size)
	}
}
