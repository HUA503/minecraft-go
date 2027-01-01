package sim

import (
	"strings"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/world"
)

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
	biomes  [64]int32
	banners map[world.BlockPos][]inventory.BannerPattern
}

// BannerPatternsAt returns the detached pattern layers captured for a banner
// in this section snapshot.
func (s *SectionBlockSnapshot) BannerPatternsAt(x, y, z int32) []inventory.BannerPattern {
	if s == nil {
		return nil
	}
	return append([]inventory.BannerPattern(nil), s.banners[world.BlockPos{X: x, Y: y, Z: z}]...)
}

// BannerPatternsAtLocal reads banner layers with section-local coordinates.
func (s *SectionBlockSnapshot) BannerPatternsAtLocal(x, y, z int32) []inventory.BannerPattern {
	if s == nil || x < 0 || x >= 16 || y < 0 || y >= 16 || z < 0 || z >= 16 {
		return nil
	}
	return s.BannerPatternsAt(s.originX+x, s.originY+y, s.originZ+z)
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

// GetBlockLocal returns a block using coordinates relative to the captured
// section origin. Mesh workers use local coordinates for every sample, so this
// avoids translating the coordinate to world space and back for each lookup.
func (s *SectionBlockSnapshot) GetBlockLocal(x, y, z int32) int32 {
	if s == nil {
		return 0
	}
	xi, yi, zi := int(x)+sectionSnapshotBorder, int(y)+sectionSnapshotBorder, int(z)+sectionSnapshotBorder
	if xi < 0 || xi >= sectionSnapshotWidth || yi < 0 || yi >= sectionSnapshotWidth || zi < 0 || zi >= sectionSnapshotWidth {
		return 0
	}
	return s.blocks[(yi*sectionSnapshotWidth+zi)*sectionSnapshotWidth+xi]
}

// GetBiome returns the detached 4x4x4 biome sample containing the block
// position. Coordinates outside this snapshot's section use plains (biome 0).
func (s *SectionBlockSnapshot) GetBiome(x, y, z int32) int32 {
	if s == nil || x < s.originX || x >= s.originX+16 || y < s.originY || y >= s.originY+16 || z < s.originZ || z >= s.originZ+16 {
		return 0
	}
	qx := int((x - s.originX) >> 2)
	qy := int((y - s.originY) >> 2)
	qz := int((z - s.originZ) >> 2)
	return s.biomes[(qy*4+qz)*4+qx]
}

// GetBiomeLocal reads the detached biome cell addressed in section-local
// coordinates. Positions outside the section use plains, matching GetBiome.
func (s *SectionBlockSnapshot) GetBiomeLocal(x, y, z int32) int32 {
	if s == nil || x < 0 || x >= 16 || y < 0 || y >= 16 || z < 0 || z >= 16 {
		return 0
	}
	qx, qy, qz := int(x>>2), int(y>>2), int(z>>2)
	return s.biomes[(qy*4+qz)*4+qx]
}

// SnapshotSectionBlocks copies one section and its immediate neighbor blocks
// under a single engine read lock. The returned snapshot remains stable while
// simulation ticks continue mutating the live world.
func (e *Engine) SnapshotSectionBlocks(originX, originY, originZ int32) *SectionBlockSnapshot {
	snapshot := &SectionBlockSnapshot{originX: originX, originY: originY, originZ: originZ}
	e.mu.RLock()
	defer e.mu.RUnlock()
	var xs, zs [sectionSnapshotWidth]int32
	var chunkXs, chunkZs [sectionSnapshotWidth]int32
	for i := 0; i < sectionSnapshotWidth; i++ {
		xs[i] = originX + int32(i-sectionSnapshotBorder)
		zs[i] = originZ + int32(i-sectionSnapshotBorder)
		chunkXs[i] = (world.BlockPos{X: xs[i]}).ToChunkPos().X
		chunkZs[i] = (world.BlockPos{Z: zs[i]}).ToChunkPos().Z
	}
	// An 18-block snapshot can touch at most three chunks on each horizontal
	// axis. Reuse the chunk pointer across the whole plane instead of looking it
	// up in the world map for every copied block.
	var chunks [sectionSnapshotWidth][sectionSnapshotWidth]*world.Chunk
	for zi := 0; zi < sectionSnapshotWidth; zi++ {
		for xi := 0; xi < sectionSnapshotWidth; xi++ {
			switch {
			case zi > 0 && chunkZs[zi] == chunkZs[zi-1]:
				chunks[zi][xi] = chunks[zi-1][xi]
			case xi > 0 && chunkXs[xi] == chunkXs[xi-1]:
				chunks[zi][xi] = chunks[zi][xi-1]
			default:
				chunks[zi][xi] = e.World[world.ChunkPos{X: chunkXs[xi], Z: chunkZs[zi]}]
			}
		}
	}
	for yi := 0; yi < sectionSnapshotWidth; yi++ {
		y := originY + int32(yi-sectionSnapshotBorder)
		if !world.ValidBlockCoordinates(0, y, 0) {
			continue
		}
		sectionIndex := (world.BlockPos{Y: y}).ToSectionY()
		if sectionIndex < 0 || sectionIndex >= world.NumSections {
			continue
		}
		localY := int(y & 15)
		for zi := 0; zi < sectionSnapshotWidth; zi++ {
			z := zs[zi]
			for xi := 0; xi < sectionSnapshotWidth; xi++ {
				x := xs[xi]
				if !world.ValidBlockCoordinates(x, y, z) {
					continue
				}
				if chunk := chunks[zi][xi]; chunk != nil {
					section := chunk.Sections[sectionIndex]
					if section != nil {
						snapshot.blocks[(yi*sectionSnapshotWidth+zi)*sectionSnapshotWidth+xi] = section.GetBlock(int(x&15), localY, int(z&15))
					}
				}
			}
		}
	}
	if chunk := chunks[sectionSnapshotBorder][sectionSnapshotBorder]; chunk != nil {
		for by := int32(0); by < 4; by++ {
			for bz := int32(0); bz < 4; bz++ {
				for bx := int32(0); bx < 4; bx++ {
					index := int((by*4+bz)*4 + bx)
					snapshot.biomes[index] = chunk.GetBiome(originX+bx*4, originY+by*4, originZ+bz*4)
				}
			}
		}
		if entities, err := chunk.BlockEntities(); err == nil {
			for _, entity := range entities {
				id, _ := entity.Get("id").(*nbt.StringTag)
				if id == nil || id.Value != "minecraft:banner" {
					continue
				}
				pos := blockEntityPosition(entity)
				if pos.X < originX || pos.X >= originX+16 || pos.Y < originY || pos.Y >= originY+16 || pos.Z < originZ || pos.Z >= originZ+16 ||
					!inventory.IsColoredBannerBlock(chunk.GetBlock(pos.X, pos.Y, pos.Z)) {
					continue
				}
				list, ok := entity.Get("Patterns").(*nbt.ListTag)
				if !ok || list.ElementType != nbt.TagCompound || len(list.Elements) > inventory.MaxLoomBannerPatterns {
					continue
				}
				patterns := make([]inventory.BannerPattern, 0, len(list.Elements))
				for _, raw := range list.Elements {
					entry, ok := raw.(*nbt.CompoundTag)
					if !ok {
						continue
					}
					name, nameOK := entry.Get("Pattern").(*nbt.StringTag)
					color, colorOK := entry.Get("Color").(*nbt.IntTag)
					if !nameOK || name == nil || !colorOK || color == nil {
						continue
					}
					colorName, valid := bannerDyeName(int(color.Value))
					if valid {
						patterns = append(patterns, inventory.BannerPattern{Pattern: strings.TrimPrefix(name.Value, "minecraft:"), Color: colorName})
					}
				}
				if len(patterns) > 0 {
					if snapshot.banners == nil {
						snapshot.banners = make(map[world.BlockPos][]inventory.BannerPattern)
					}
					snapshot.banners[pos] = patterns
				}
			}
		}
	}
	return snapshot
}
