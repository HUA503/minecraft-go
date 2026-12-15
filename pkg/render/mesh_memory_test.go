package render

import (
	"testing"
	"unsafe"
)

func TestVertexStaysCompactForLargeChunkMeshes(t *testing.T) {
	if size := unsafe.Sizeof(Vertex{}); size > 32 {
		t.Fatalf("mesh vertex size = %d bytes, want at most 32 bytes", size)
	}
}
