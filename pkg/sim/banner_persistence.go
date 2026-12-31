package sim

import (
	"fmt"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/world"
)

// SetBannerPatterns stores the patterns from an item stack on a placed banner.
// The standard chunk block_entities list persists the pattern data with the
// banner and keeps it independent from transient client state.
func (e *Engine) SetBannerPatterns(pos world.BlockPos, components *nbt.CompoundTag) error {
	return e.SetBannerPatternsInDimension(e.GetDimension(), pos, components)
}

func (e *Engine) SetBannerPatternsInDimension(dimension int, pos world.BlockPos, components *nbt.CompoundTag) error {
	if e == nil || !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
		return fmt.Errorf("invalid banner position %v", pos)
	}
	patterns, valid := inventory.BannerPatterns(components)
	if !valid {
		return fmt.Errorf("invalid banner patterns at %v", pos)
	}
	chunk, err := e.GetChunkInDimensionWithError(dimension, pos.ToChunkPos())
	if err != nil {
		return fmt.Errorf("load banner chunk: %w", err)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if dimension < 0 || dimension >= len(e.DimensionWorlds) || chunk == nil || e.DimensionWorlds[dimension][pos.ToChunkPos()] != chunk {
		return fmt.Errorf("banner chunk %v is not loaded", pos.ToChunkPos())
	}
	if !inventory.IsColoredBannerBlock(chunk.GetBlock(pos.X, pos.Y, pos.Z)) {
		return fmt.Errorf("block at %v is not a banner", pos)
	}
	entities, err := chunk.BlockEntities()
	if err != nil {
		return fmt.Errorf("read banner block entities: %w", err)
	}
	merged := make([]*nbt.CompoundTag, 0, len(entities)+1)
	for _, entity := range entities {
		if blockEntityPosition(entity) == pos {
			id, _ := entity.Get("id").(*nbt.StringTag)
			if id != nil && id.Value == "minecraft:banner" {
				continue
			}
		}
		merged = append(merged, entity)
	}
	if len(patterns) > 0 {
		entity := nbt.NewCompound()
		entity.Put("id", &nbt.StringTag{Value: "minecraft:banner"})
		entity.Put("x", &nbt.IntTag{Value: pos.X})
		entity.Put("y", &nbt.IntTag{Value: pos.Y})
		entity.Put("z", &nbt.IntTag{Value: pos.Z})
		list := &nbt.ListTag{ElementType: nbt.TagCompound, Elements: make([]nbt.Tag, 0, len(patterns))}
		for _, pattern := range patterns {
			entry := nbt.NewCompound()
			entry.Put("Pattern", &nbt.StringTag{Value: "minecraft:" + pattern.Pattern})
			entry.Put("Color", &nbt.IntTag{Value: bannerDyeIndex(pattern.Color)})
			list.Elements = append(list.Elements, entry)
		}
		entity.Put("Patterns", list)
		merged = append(merged, entity)
	}
	if err := chunk.SetBlockEntities(merged); err != nil {
		return fmt.Errorf("write banner block entity: %w", err)
	}
	return nil
}

// BannerPatterns returns a detached view of a loaded banner's pattern layers.
func (e *Engine) BannerPatterns(pos world.BlockPos) ([]inventory.BannerPattern, error) {
	return e.BannerPatternsInDimension(e.GetDimension(), pos)
}

func (e *Engine) bannerItemComponentsAt(pos world.BlockPos, state int32) *nbt.CompoundTag {
	if !inventory.IsColoredBannerBlock(state) {
		return nil
	}
	patterns, err := e.BannerPatterns(pos)
	if err != nil || len(patterns) == 0 {
		return nil
	}
	return inventory.BannerPatternComponents(patterns)
}

func (e *Engine) BannerPatternsInDimension(dimension int, pos world.BlockPos) ([]inventory.BannerPattern, error) {
	if e == nil || !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
		return nil, fmt.Errorf("invalid banner position %v", pos)
	}
	chunk, err := e.GetChunkInDimensionWithError(dimension, pos.ToChunkPos())
	if err != nil {
		return nil, fmt.Errorf("load banner chunk: %w", err)
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	if dimension < 0 || dimension >= len(e.DimensionWorlds) || chunk == nil || e.DimensionWorlds[dimension][pos.ToChunkPos()] != chunk || !inventory.IsColoredBannerBlock(chunk.GetBlock(pos.X, pos.Y, pos.Z)) {
		return nil, fmt.Errorf("block at %v is not a loaded banner", pos)
	}
	entities, err := chunk.BlockEntities()
	if err != nil {
		return nil, fmt.Errorf("read banner block entities: %w", err)
	}
	for _, entity := range entities {
		if blockEntityPosition(entity) != pos {
			continue
		}
		id, _ := entity.Get("id").(*nbt.StringTag)
		if id == nil || id.Value != "minecraft:banner" {
			continue
		}
		list, ok := entity.Get("Patterns").(*nbt.ListTag)
		if !ok || list.ElementType != nbt.TagCompound || len(list.Elements) > inventory.MaxLoomBannerPatterns {
			return nil, fmt.Errorf("malformed banner patterns at %v", pos)
		}
		patterns := make([]inventory.BannerPattern, 0, len(list.Elements))
		for index, raw := range list.Elements {
			entry, ok := raw.(*nbt.CompoundTag)
			if !ok {
				return nil, fmt.Errorf("malformed banner pattern %d at %v", index, pos)
			}
			pattern, patternOK := entry.Get("Pattern").(*nbt.StringTag)
			color, colorOK := entry.Get("Color").(*nbt.IntTag)
			if !patternOK || pattern == nil || !colorOK || color == nil {
				return nil, fmt.Errorf("incomplete banner pattern %d at %v", index, pos)
			}
			colorName, validColor := bannerDyeName(int(color.Value))
			if !validColor {
				return nil, fmt.Errorf("invalid banner color %d at %v", color.Value, pos)
			}
			patterns = append(patterns, inventory.BannerPattern{Pattern: pattern.Value, Color: colorName})
		}
		return patterns, nil
	}
	return nil, nil
}

// BannerCustomNameInDimension reads an optional custom name from a placed
// banner block entity without changing it.
func (e *Engine) BannerCustomNameInDimension(dimension int, pos world.BlockPos) (string, error) {
	if e == nil || !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
		return "", fmt.Errorf("invalid banner position %v", pos)
	}
	chunk, err := e.GetChunkInDimensionWithError(dimension, pos.ToChunkPos())
	if err != nil {
		return "", fmt.Errorf("load banner chunk: %w", err)
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	if dimension < 0 || dimension >= len(e.DimensionWorlds) || chunk == nil || e.DimensionWorlds[dimension][pos.ToChunkPos()] != chunk || !inventory.IsColoredBannerBlock(chunk.GetBlock(pos.X, pos.Y, pos.Z)) {
		return "", fmt.Errorf("block at %v is not a loaded banner", pos)
	}
	entities, err := chunk.BlockEntities()
	if err != nil {
		return "", fmt.Errorf("read banner block entities: %w", err)
	}
	for _, entity := range entities {
		id, _ := entity.Get("id").(*nbt.StringTag)
		if blockEntityPosition(entity) != pos || id == nil || id.Value != "minecraft:banner" {
			continue
		}
		name, _ := entity.Get("CustomName").(*nbt.StringTag)
		if name == nil {
			return "", nil
		}
		return name.Value, nil
	}
	return "", nil
}

func bannerDyeIndex(color string) int32 {
	for index, dye := range []string{"white", "orange", "magenta", "light_blue", "yellow", "lime", "pink", "gray", "light_gray", "cyan", "purple", "blue", "brown", "green", "red", "black"} {
		if color == dye {
			return int32(index)
		}
	}
	return -1
}

func bannerDyeName(index int) (string, bool) {
	colors := [...]string{"white", "orange", "magenta", "light_blue", "yellow", "lime", "pink", "gray", "light_gray", "cyan", "purple", "blue", "brown", "green", "red", "black"}
	if index < 0 || index >= len(colors) {
		return "", false
	}
	return colors[index], true
}

func (e *Engine) removeBannerBlockEntityLocked(chunk *world.Chunk, pos world.BlockPos) {
	if chunk == nil {
		return
	}
	entities, err := chunk.BlockEntities()
	if err != nil {
		return
	}
	filtered := make([]*nbt.CompoundTag, 0, len(entities))
	for _, entity := range entities {
		id, _ := entity.Get("id").(*nbt.StringTag)
		if blockEntityPosition(entity) == pos && id != nil && id.Value == "minecraft:banner" {
			continue
		}
		filtered = append(filtered, entity)
	}
	if len(filtered) != len(entities) {
		_ = chunk.SetBlockEntities(filtered)
	}
}
