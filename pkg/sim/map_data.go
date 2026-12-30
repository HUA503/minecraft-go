package sim

import (
	"fmt"
	"math"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

// CreateMap allocates a world-persistent filled map centered at the supplied
// block position in the currently active dimension. Its color raster starts
// blank and is updated separately as the map is explored.
func (e *Engine) CreateMap(centerX, centerZ int32, scale uint8) (world.MapData, error) {
	if e == nil || scale > 4 {
		return world.MapData{}, fmt.Errorf("invalid map scale %d", scale)
	}
	e.mu.Lock()
	dimension := e.CurrentDimension
	if dimension < 0 || dimension > 2 {
		e.mu.Unlock()
		return world.MapData{}, fmt.Errorf("invalid map dimension %d", dimension)
	}
	storage := e.DimensionStorage[dimension]
	var id int32
	if storage == nil {
		id = e.nextMapID
		if id < 0 || id == int32(^uint32(0)>>1) {
			e.mu.Unlock()
			return world.MapData{}, fmt.Errorf("map ID space exhausted")
		}
		e.nextMapID++
		e.mu.Unlock()
	} else {
		e.mu.Unlock()
		var err error
		id, err = storage.NextMapID()
		if err != nil {
			return world.MapData{}, fmt.Errorf("reserve map ID: %w", err)
		}
	}
	data := world.MapData{
		ID: id, Dimension: world.MapDimension(dimension),
		CenterX: centerX, CenterZ: centerZ, Scale: scale,
	}
	if storage != nil {
		if err := storage.SaveMapData(data); err != nil {
			return world.MapData{}, fmt.Errorf("save map %d: %w", id, err)
		}
	}
	e.mu.Lock()
	if e.maps == nil {
		e.maps = make(map[int32]world.MapData)
	}
	e.maps[id] = data
	e.mu.Unlock()
	return data, nil
}

// CreateMapForPlayer creates a new map around the player's current block
// position and dimension.
func (e *Engine) CreateMapForPlayer(playerID int32, scale uint8) (world.MapData, error) {
	if e == nil {
		return world.MapData{}, fmt.Errorf("missing simulation engine")
	}
	if scale > 4 {
		return world.MapData{}, fmt.Errorf("invalid map scale %d", scale)
	}
	e.mu.RLock()
	player := e.Players[playerID]
	if player == nil {
		e.mu.RUnlock()
		return world.MapData{}, fmt.Errorf("player %d is not active", playerID)
	}
	x, z := int32(math.Floor(player.Position.X)), int32(math.Floor(player.Position.Z))
	e.mu.RUnlock()
	centerX, centerZ := mapCenterCoordinate(x, scale), mapCenterCoordinate(z, scale)
	return e.CreateMap(centerX, centerZ, scale)
}

func mapCenterCoordinate(position int32, scale uint8) int32 {
	step := int32(1 << scale)
	region := int32(world.MapDataSide) * step
	// Java's map grid is offset by 64 blocks before choosing the region. The
	// stored center is the region midpoint minus that same 64-block offset;
	// at scale 0 this makes map pixel 64 correspond to the player's block.
	area := int32(math.Floor((float64(position) + world.MapDataSide/2) / float64(region)))
	return area*region + region/2 - world.MapDataSide/2
}

// ScaleMap creates a new map at twice the source map's block scale while
// preserving explored colors in the corresponding central quarter. Each new
// pixel covers a 2×2 area of the source raster; subsequent terrain sampling
// fills in the expanded area. The source map remains unchanged.
func (e *Engine) ScaleMap(id int32) (world.MapData, error) {
	source, exists, err := e.MapSnapshot(id)
	if err != nil {
		return world.MapData{}, err
	}
	if !exists {
		return world.MapData{}, fmt.Errorf("map %d does not exist", id)
	}
	if source.Scale >= 4 {
		return world.MapData{}, fmt.Errorf("map %d is already at maximum scale", id)
	}
	scaled, err := e.CreateMap(source.CenterX, source.CenterZ, source.Scale+1)
	if err != nil {
		return world.MapData{}, err
	}
	colors := make([]byte, world.MapDataSide*world.MapDataSide)
	for y := 0; y < world.MapDataSide; y++ {
		for x := 0; x < world.MapDataSide; x++ {
			sourceX := world.MapDataSide/2 + (x-world.MapDataSide/2)*2
			sourceY := world.MapDataSide/2 + (y-world.MapDataSide/2)*2
			for dy := 0; dy < 2 && colors[y*world.MapDataSide+x] == 0; dy++ {
				for dx := 0; dx < 2; dx++ {
					readX, readY := sourceX+dx, sourceY+dy
					if readX >= 0 && readX < world.MapDataSide && readY >= 0 && readY < world.MapDataSide {
						colors[y*world.MapDataSide+x] = source.Colors[readY*world.MapDataSide+readX]
						if colors[y*world.MapDataSide+x] != 0 {
							break
						}
					}
				}
			}
		}
	}
	if err := e.UpdateMapColors(scaled.ID, colors); err != nil {
		return world.MapData{}, err
	}
	scaled.Colors = [world.MapDataSide * world.MapDataSide]byte{}
	copy(scaled.Colors[:], colors)
	return scaled, nil
}

// MapSnapshot returns a detached copy of one map, loading its payload from
// world storage the first time it is requested after a restart.
func (e *Engine) MapSnapshot(id int32) (world.MapData, bool, error) {
	if e == nil || id < 0 {
		return world.MapData{}, false, fmt.Errorf("invalid map ID %d", id)
	}
	e.mu.RLock()
	if data, ok := e.maps[id]; ok {
		e.mu.RUnlock()
		return data, true, nil
	}
	storage := e.Storage
	e.mu.RUnlock()
	if storage == nil {
		return world.MapData{}, false, nil
	}
	data, err := storage.LoadMapData(id)
	if err != nil || data == nil {
		return world.MapData{}, false, err
	}
	e.mu.Lock()
	if e.maps == nil {
		e.maps = make(map[int32]world.MapData)
	}
	if existing, ok := e.maps[id]; ok {
		data = &existing
	} else {
		e.maps[id] = *data
	}
	e.mu.Unlock()
	return *data, true, nil
}

// UpdateMapColors replaces a map's complete 128×128 palette raster and saves
// it before publishing the update to readers.
func (e *Engine) UpdateMapColors(id int32, colors []byte) error {
	if e == nil || id < 0 || len(colors) != world.MapDataSide*world.MapDataSide {
		return fmt.Errorf("invalid map update id=%d color bytes=%d", id, len(colors))
	}
	_, exists, err := e.MapSnapshot(id)
	if err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("map %d does not exist", id)
	}
	e.mu.Lock()
	data, exists := e.maps[id]
	if !exists {
		e.mu.Unlock()
		return fmt.Errorf("map %d disappeared during update", id)
	}
	unchanged := true
	for i, color := range colors {
		if data.Colors[i] != color {
			unchanged = false
			break
		}
	}
	if unchanged {
		e.mu.Unlock()
		return nil
	}
	copy(data.Colors[:], colors)
	storage := e.Storage
	if storage != nil {
		if err := storage.SaveMapData(data); err != nil {
			e.mu.Unlock()
			return fmt.Errorf("save map %d update: %w", id, err)
		}
	}
	e.maps[id] = data
	e.mu.Unlock()
	return nil
}

// UpdateMapFromLoadedWorld samples the loaded surface in the map's current
// dimension and updates only pixels whose source chunks are loaded. This keeps
// map updates bounded and avoids synchronous world generation during rendering.
func (e *Engine) UpdateMapFromLoadedWorld(id int32) error {
	data, exists, err := e.MapSnapshot(id)
	if err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("map %d does not exist", id)
	}
	colors := data.Colors
	step := int32(1 << data.Scale)
	var heights [world.MapDataSide * world.MapDataSide]int32
	var sampled [world.MapDataSide * world.MapDataSide]bool
	e.mu.RLock()
	if e.CurrentDimension != int(data.Dimension) {
		e.mu.RUnlock()
		return fmt.Errorf("map %d belongs to dimension %d", id, data.Dimension)
	}
	for pixelZ := 0; pixelZ < world.MapDataSide; pixelZ++ {
		z := data.CenterZ + (int32(pixelZ)-world.MapDataSide/2)*step
		for pixelX := 0; pixelX < world.MapDataSide; pixelX++ {
			x := data.CenterX + (int32(pixelX)-world.MapDataSide/2)*step
			base, height, ok := e.mapSurfaceColorLocked(x, z)
			if !ok {
				continue
			}
			index := pixelZ*world.MapDataSide + pixelX
			if base == 0 {
				// A loaded column with no map-visible surface is blank. Clear a
				// previously explored pixel instead of confusing it with an
				// unloaded column (which mapSurfaceColorLocked reports as !ok).
				colors[index] = 0
				heights[index] = height
				sampled[index] = false
				continue
			}
			shade := byte(1)
			if pixelZ > 0 && sampled[index-world.MapDataSide] {
				delta := height - heights[index-world.MapDataSide]
				if delta > 0 {
					shade = 2
				} else if delta < 0 {
					shade = 0
				}
			}
			colors[index] = base*4 + shade
			heights[index] = height
			sampled[index] = true
		}
	}
	e.mu.RUnlock()
	return e.UpdateMapColors(id, colors[:])
}

func (e *Engine) mapSurfaceColorLocked(x, z int32) (byte, int32, bool) {
	if !world.ValidBlockCoordinates(x, world.MinWorldY, z) {
		return 0, 0, false
	}
	chunk := e.World[world.BlockPos{X: x, Y: world.MinWorldY, Z: z}.ToChunkPos()]
	if chunk == nil {
		return 0, 0, false
	}
	localX, localZ := int(x&15), int(z&15)
	// Empty sections are common above terrain and in caves. Skip them as a
	// unit instead of asking the block lookup path about every Y coordinate.
	for sectionIndex := world.NumSections - 1; sectionIndex >= 0; sectionIndex-- {
		section := chunk.Sections[sectionIndex]
		if section == nil || section.IsEmpty() {
			continue
		}
		sectionBaseY := int32((sectionIndex + world.MinSectionY) * 16)
		for localY := 15; localY >= 0; localY-- {
			state := section.GetBlock(localX, localY, localZ)
			base := inventory.MapColorBaseID(state)
			if base != 0 {
				return base, sectionBaseY + int32(localY), true
			}
		}
	}
	return 0, world.MinWorldY, true
}
