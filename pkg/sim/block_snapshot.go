package sim

import "github.com/HUA503/minecraft-go/pkg/world"

const (
	sectionSnapshotBorder = 1
	sectionSnapshotWidth  = 16 + sectionSnapshotBorder*2
)

// SectionBlockSnapshot is an immutable, lock-free block view of a 16x16x16
// section plus one block of neighbors on every side. Mesh generation only
// samples that immediate neighborhood, so one snapshot replaces thousands of
// separately locked Engine.GetBlockIfLoaded calls.
type SectionBlockSnapshot struct {
	originX int32
	originY int32
	originZ int32
	blocks  [sectionSnapshotWidth * sectionSnapshotWidth * sectionSnapshotWidth]int32
}

// SectionIsEmpty reports whether the loaded section at the aligned world-space
// origin contains only air. Empty sections cannot contribute mesh geometry, so
// callers can skip allocating and copying a block snapshot altogether.
func (e *Engine) SectionIsEmpty(originX, originY, originZ int32) bool {
	if e == nil || originX&15 != 0 || originY&15 != 0 || originZ&15 != 0 ||
		originY < world.MinWorldY || originY+15 > world.MaxWorldY {
		return true
	}
	sectionIndex := (world.BlockPos{Y: originY}).ToSectionY()
	if sectionIndex < 0 || sectionIndex >= world.NumSections {
		return true
	}
	chunkPos := (world.BlockPos{X: originX, Z: originZ}).ToChunkPos()
	e.mu.RLock()
	defer e.mu.RUnlock()
	chunk := e.World[chunkPos]
	if chunk == nil {
		return true
	}
	section := chunk.Sections[sectionIndex]
	return section == nil || section.IsEmpty()
}

// GetBlock returns a block from the captured section and its neighbor border.
// Coordinates outside the snapshot are treated as air.
func (s *SectionBlockSnapshot) GetBlock(x, y, z int32) int32 {
	if s == nil {
		return 0
	}
	xi := int(int64(x) - int64(s.originX) + sectionSnapshotBorder)
	yi := int(int64(y) - int64(s.originY) + sectionSnapshotBorder)
	zi := int(int64(z) - int64(s.originZ) + sectionSnapshotBorder)
	if xi < 0 || xi >= sectionSnapshotWidth || yi < 0 || yi >= sectionSnapshotWidth || zi < 0 || zi >= sectionSnapshotWidth {
		return 0
	}
	return s.blocks[(yi*sectionSnapshotWidth+zi)*sectionSnapshotWidth+xi]
}

// SnapshotSectionBlocks copies one section and its immediate neighbor blocks
// under a single engine read lock. The returned snapshot remains stable while
// simulation ticks continue mutating the live world.
func (e *Engine) SnapshotSectionBlocks(originX, originY, originZ int32) *SectionBlockSnapshot {
	snapshot := &SectionBlockSnapshot{originX: originX, originY: originY, originZ: originZ}
	e.mu.RLock()
	defer e.mu.RUnlock()
	for yi := 0; yi < sectionSnapshotWidth; yi++ {
		y := originY + int32(yi-sectionSnapshotBorder)
		for zi := 0; zi < sectionSnapshotWidth; zi++ {
			z := originZ + int32(zi-sectionSnapshotBorder)
			for xi := 0; xi < sectionSnapshotWidth; xi++ {
				x := originX + int32(xi-sectionSnapshotBorder)
				if !world.ValidBlockCoordinates(x, y, z) {
					continue
				}
				chunk := e.World[(world.BlockPos{X: x, Y: y, Z: z}).ToChunkPos()]
				if chunk != nil {
					snapshot.blocks[(yi*sectionSnapshotWidth+zi)*sectionSnapshotWidth+xi] = chunk.GetBlock(x, y, z)
				}
			}
		}
	}
	return snapshot
}
