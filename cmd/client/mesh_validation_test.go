package main

import (
	"math"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/render"
)

func TestValidateSectionMeshIndicesBeforeRender(t *testing.T) {
	valid := &render.Mesh{
		Vertices:         []render.Vertex{{X: 0}, {X: 1}, {X: 2}, {X: 3}, {X: 4}, {X: 5}},
		Indices:          []uint32{0, 1, 2, 3, 4, 5},
		OpaqueIndexCount: 3,
	}
	if err := validateSectionMesh(valid); err != nil {
		t.Fatalf("valid section mesh rejected: %v", err)
	}
	for name, mesh := range map[string]*render.Mesh{
		"nil":                         nil,
		"partial triangle":            {Vertices: valid.Vertices, Indices: []uint32{0, 1}},
		"opaque boundary":             {Vertices: valid.Vertices, Indices: valid.Indices, OpaqueIndexCount: 4},
		"out of range vertex":         {Vertices: valid.Vertices[:2], Indices: []uint32{0, 1, 2}},
		"negative opaque count":       {Vertices: valid.Vertices, Indices: valid.Indices, OpaqueIndexCount: -3},
		"nan vertex position":         {Vertices: []render.Vertex{{X: float32(math.NaN())}}, Indices: []uint32{0, 0, 0}},
		"infinite texture coordinate": {Vertices: []render.Vertex{{U: float32(math.Inf(1))}}, Indices: []uint32{0, 0, 0}},
		"invalid face index":          {Vertices: []render.Vertex{{FaceIndex: 7}}, Indices: []uint32{0, 0, 0}},
	} {
		t.Run(name, func(t *testing.T) {
			if err := validateSectionMesh(mesh); err == nil {
				t.Fatal("invalid mesh was accepted")
			}
		})
	}
}

func TestBuildSectionMeshWithPanicFallbackRejectsInvalidIndices(t *testing.T) {
	mesh, err := buildSectionMeshWithPanicFallback([3]int32{1, 2, 3}, func() *render.Mesh {
		return &render.Mesh{Vertices: []render.Vertex{{}}, Indices: []uint32{0, 1, 0}, OpaqueIndexCount: 3}
	})
	if err == nil || mesh == nil || len(mesh.Indices) != 0 {
		t.Fatalf("invalid mesh result=%+v err=%v, want empty fallback and error", mesh, err)
	}
}
