package sim

import (
	"fmt"
	"math"
	"sort"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

// MapPlayerMarker is the position and facing of one active player carrying a
// copy of a filled map. Marker queries return detached values.
type MapPlayerMarker struct {
	PlayerID int32
	X        float64
	Z        float64
	Yaw      float64
}

// CreateMap allocates a world-persistent filled map centered at the supplied
// block position in the currently active dimension. Its color raster starts
// blank and is updated separately as the map is explored.
func (e *Engine) CreateMap(centerX, centerZ int32, scale uint8) (world.MapData, error) {
	if e == nil || scale > 4 {
		return world.MapData{}, fmt.Errorf("invalid map scale %d", scale)
	}
	// Map IDs are world-global even when the map is created in another
	// dimension. Serialize the reservation independently from e.mu because
	// reserving an ID may sync the save directory to disk.
	e.mapIDMu.Lock()
	defer e.mapIDMu.Unlock()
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

// UseEmptyMap atomically creates a filled map and applies the matching
// authoritative inventory transfer for the selected empty-map stack.
func (e *Engine) UseEmptyMap(playerID int32) (world.MapData, error) {
	if e == nil {
		return world.MapData{}, fmt.Errorf("missing simulation engine")
	}
	// Keep this lock order consistent with CreateMap. IDs share one world-wide
	// counter across dimensions, while e.mu protects the inventory transaction.
	e.mapIDMu.Lock()
	defer e.mapIDMu.Unlock()
	e.mu.Lock()
	defer e.mu.Unlock()
	player := e.Players[playerID]
	if player == nil || player.Inventory == nil {
		return world.MapData{}, fmt.Errorf("player %d is not active", playerID)
	}
	selectedSlot := player.Inventory.SelectedHotbar
	if selectedSlot < 0 || selectedSlot >= len(player.Inventory.Slots) {
		return world.MapData{}, fmt.Errorf("invalid selected map slot %d", selectedSlot)
	}
	selected := &player.Inventory.Slots[selectedSlot]
	if selected.ItemID != inventory.ItemMap || selected.Count < 1 {
		return world.MapData{}, fmt.Errorf("player %d is not holding an empty map", playerID)
	}
	creative := player.GameMode == 1
	outputSlot := -1
	if creative || selected.Count > 1 {
		for slot, stack := range player.Inventory.Slots {
			if slot != selectedSlot && stack.IsEmpty() {
				outputSlot = slot
				break
			}
		}
		if outputSlot < 0 {
			return world.MapData{}, fmt.Errorf("no inventory space for filled map")
		}
	}
	position := player.Position
	if player.ClientDriven {
		if snapshot, ok := e.clientPlayers[playerID]; ok {
			position = snapshot.Position
		}
	}
	if !finiteVec3(position) {
		return world.MapData{}, fmt.Errorf("player %d has invalid map creation position", playerID)
	}
	dimension := e.CurrentDimension
	if dimension < 0 || dimension >= len(e.DimensionStorage) {
		return world.MapData{}, fmt.Errorf("invalid map dimension %d", dimension)
	}
	storage := e.DimensionStorage[dimension]
	var id int32
	if storage == nil {
		if e.nextMapID < 0 || e.nextMapID == int32(^uint32(0)>>1) {
			return world.MapData{}, fmt.Errorf("map ID space exhausted")
		}
		id = e.nextMapID
		e.nextMapID++
	} else {
		var err error
		id, err = storage.NextMapID()
		if err != nil {
			return world.MapData{}, fmt.Errorf("reserve map ID: %w", err)
		}
	}
	data := world.MapData{ID: id, Dimension: world.MapDimension(dimension), CenterX: mapCenterCoordinate(int32(math.Floor(position.X)), 0), CenterZ: mapCenterCoordinate(int32(math.Floor(position.Z)), 0)}
	if storage != nil {
		if err := storage.SaveMapData(data); err != nil {
			return world.MapData{}, fmt.Errorf("save map %d: %w", id, err)
		}
	}
	filled, ok := inventory.FilledMapStack(id)
	if !ok {
		return world.MapData{}, fmt.Errorf("could not create filled map stack for ID %d", id)
	}
	if e.maps == nil {
		e.maps = make(map[int32]world.MapData)
	}
	e.maps[id] = data
	if creative || selected.Count > 1 {
		if !creative {
			selected.Count--
		}
		player.Inventory.Slots[outputSlot] = filled
	} else {
		player.Inventory.Slots[selectedSlot] = filled
	}
	return cloneMapData(data), nil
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

// ScaleMap creates a blank map at twice the source map's block scale. Java's
// scaled map data starts unexplored; the source map remains unchanged.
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
		return cloneMapData(data), true, nil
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
		copy := cloneMapData(existing)
		data = &copy
	} else {
		copy := cloneMapData(*data)
		e.maps[id] = copy
		data = &copy
	}
	e.mu.Unlock()
	return cloneMapData(*data), true, nil
}

// ApplyMapSnapshot installs a validated full map state received from an
// authoritative multiplayer server and persists it in the local world cache.
func (e *Engine) ApplyMapSnapshot(data world.MapData) error {
	if e == nil {
		return fmt.Errorf("missing simulation engine")
	}
	if err := world.ValidateMapData(data); err != nil {
		return err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.Storage != nil {
		if err := e.Storage.SaveMapData(data); err != nil {
			return fmt.Errorf("save synchronized map %d: %w", data.ID, err)
		}
	}
	if e.maps == nil {
		e.maps = make(map[int32]world.MapData)
	}
	e.maps[data.ID] = cloneMapData(data)
	return nil
}

func cloneMapData(data world.MapData) world.MapData {
	data.Banners = append([]world.MapBannerMarker(nil), data.Banners...)
	return data
}

// MapPlayerMarkers returns active players carrying this exact filled map in
// their inventory or offhand. Java only adds a player's marker to map data
// while that player carries the matching map ID.
func (e *Engine) MapPlayerMarkers(id int32) []MapPlayerMarker {
	if e == nil || id < 0 {
		return nil
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	markers := make([]MapPlayerMarker, 0, len(e.Players))
	for playerID, player := range e.Players {
		if player == nil || player.Inventory == nil || !playerCarriesMap(player.Inventory, id) {
			continue
		}
		position := player.Position
		yaw := player.Yaw
		if player.ClientDriven {
			if snapshot, ok := e.clientPlayers[playerID]; ok {
				position = snapshot.Position
				yaw = snapshot.Yaw
			}
		}
		if !finiteVec3(position) || math.IsNaN(float64(yaw)) || math.IsInf(float64(yaw), 0) {
			continue
		}
		markers = append(markers, MapPlayerMarker{PlayerID: playerID, X: position.X, Z: position.Z, Yaw: float64(yaw)})
	}
	sort.Slice(markers, func(i, j int) bool { return markers[i].PlayerID < markers[j].PlayerID })
	return markers
}

// CarriedMapIDs returns unique filled-map IDs held by active players.
func (e *Engine) CarriedMapIDs() []int32 {
	if e == nil {
		return nil
	}
	e.mu.RLock()
	ids := make(map[int32]struct{})
	for _, player := range e.Players {
		if player == nil || player.Inventory == nil {
			continue
		}
		for _, stack := range player.Inventory.Slots {
			if id, filled := inventory.FilledMapID(stack); filled {
				ids[id] = struct{}{}
			}
		}
		if id, filled := inventory.FilledMapID(player.Inventory.Offhand); filled {
			ids[id] = struct{}{}
		}
	}
	e.mu.RUnlock()
	result := make([]int32, 0, len(ids))
	for id := range ids {
		result = append(result, id)
	}
	sort.Slice(result, func(i, j int) bool { return result[i] < result[j] })
	return result
}

func playerCarriesMap(playerInventory *inventory.PlayerInventory, id int32) bool {
	for _, stack := range playerInventory.Slots {
		if mapID, ok := inventory.FilledMapID(stack); ok && mapID == id {
			return true
		}
	}
	if mapID, ok := inventory.FilledMapID(playerInventory.Offhand); ok && mapID == id {
		return true
	}
	return false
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
	data = cloneMapData(data)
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

// ToggleMapBannerMarker adds or removes the banner at its block position from
// a map and persists the changed map before publishing it.
func (e *Engine) ToggleMapBannerMarker(id int32, marker world.MapBannerMarker) (bool, error) {
	if e == nil || id < 0 {
		return false, fmt.Errorf("invalid map ID %d", id)
	}
	if err := world.ValidateMapData(world.MapData{ID: id, Banners: []world.MapBannerMarker{marker}}); err != nil {
		return false, err
	}
	mapData, exists, err := e.MapSnapshot(id)
	if err != nil {
		return false, err
	}
	if !exists {
		return false, fmt.Errorf("map %d does not exist", id)
	}
	if mapData.Dimension != world.MapDimension(e.GetDimension()) {
		return false, fmt.Errorf("map %d belongs to dimension %d", id, mapData.Dimension)
	}
	e.mu.Lock()
	data, exists := e.maps[id]
	if !exists {
		e.mu.Unlock()
		return false, fmt.Errorf("map %d disappeared during update", id)
	}
	data = cloneMapData(data)
	index := -1
	for i, existing := range data.Banners {
		if existing.X == marker.X && existing.Y == marker.Y && existing.Z == marker.Z {
			index = i
			break
		}
	}
	added := index < 0
	if added {
		data.Banners = append(data.Banners, marker)
	} else if data.Banners[index] != marker {
		// Recoloring or renaming an existing banner keeps its map position and
		// updates the decoration instead of requiring a remove/add double click.
		data.Banners[index] = marker
		added = true
	} else {
		data.Banners = append(data.Banners[:index], data.Banners[index+1:]...)
	}
	storage := e.Storage
	if storage != nil {
		if err := storage.SaveMapData(data); err != nil {
			e.mu.Unlock()
			return false, fmt.Errorf("save map %d banner marker: %w", id, err)
		}
	}
	e.maps[id] = data
	e.mu.Unlock()
	return added, nil
}

// RemoveMapBannerMarker removes a marker by block position without toggling a
// newly added marker back into the map. Missing markers are an idempotent no-op.
func (e *Engine) RemoveMapBannerMarker(id int32, pos world.BlockPos) (bool, error) {
	if e == nil || id < 0 || !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
		return false, fmt.Errorf("invalid map marker removal id=%d position=%v", id, pos)
	}
	if _, exists, err := e.MapSnapshot(id); err != nil {
		return false, err
	} else if !exists {
		return false, fmt.Errorf("map %d does not exist", id)
	}
	e.mu.Lock()
	data, exists := e.maps[id]
	if !exists {
		e.mu.Unlock()
		return false, fmt.Errorf("map %d disappeared during marker removal", id)
	}
	data = cloneMapData(data)
	index := -1
	for i, marker := range data.Banners {
		if marker.X == pos.X && marker.Y == pos.Y && marker.Z == pos.Z {
			index = i
			break
		}
	}
	if index < 0 {
		e.mu.Unlock()
		return false, nil
	}
	data.Banners = append(data.Banners[:index], data.Banners[index+1:]...)
	if e.Storage != nil {
		if err := e.Storage.SaveMapData(data); err != nil {
			e.mu.Unlock()
			return false, fmt.Errorf("save map %d banner marker removal: %w", id, err)
		}
	}
	e.maps[id] = data
	e.mu.Unlock()
	return true, nil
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
	areaSize := int(step)
	e.mu.RLock()
	if e.CurrentDimension != int(data.Dimension) {
		e.mu.RUnlock()
		return fmt.Errorf("map %d belongs to dimension %d", id, data.Dimension)
	}
	carriers := make([]Vec3, 0, len(e.Players))
	for playerID, player := range e.Players {
		if player == nil || player.Inventory == nil || !playerCarriesMap(player.Inventory, id) {
			continue
		}
		position := player.Position
		if player.ClientDriven {
			if snapshot, ok := e.clientPlayers[playerID]; ok {
				position = snapshot.Position
			}
		}
		if finiteVec3(position) {
			carriers = append(carriers, position)
		}
	}
	staleBanners := make([]world.BlockPos, 0)
	for _, marker := range data.Banners {
		pos := world.BlockPos{X: marker.X, Y: marker.Y, Z: marker.Z}
		if chunk := e.World[pos.ToChunkPos()]; chunk != nil && !inventory.IsColoredBannerBlock(chunk.GetBlock(pos.X, pos.Y, pos.Z)) {
			staleBanners = append(staleBanners, pos)
		}
	}
	updateColumn := int(e.TickCount & 15)
	for pixelZ := 0; pixelZ < world.MapDataSide; pixelZ++ {
		z := data.CenterZ + (int32(pixelZ)-world.MapDataSide/2)*step
		for pixelX := 0; pixelX < world.MapDataSide; pixelX++ {
			if len(carriers) > 0 && !mapPixelDueForCarrier(pixelX, pixelZ, carriers, data, updateColumn) {
				continue
			}
			x := data.CenterX + (int32(pixelX)-world.MapDataSide/2)*step
			var base byte
			var height int32
			var waterDepth float64
			if data.Dimension == world.MapDimensionNether {
				if !e.mapAreaLoadedForNetherLocked(x, z, areaSize) {
					continue
				}
				// Vanilla maps use a coordinate-derived stone/dirt pattern in
				// ceiling dimensions instead of exposing the terrain below.
				base = netherMapColorBase(data.CenterX, data.CenterZ, pixelX, pixelZ, step)
				height = 100
			} else {
				var ok bool
				base, height, waterDepth, ok = e.mapSurfaceAreaLocked(x, z, areaSize)
				if !ok {
					continue
				}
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
			parity := (pixelX + pixelZ) & 1
			shade := byte(1)
			if base == 12 {
				brightness := float64(waterDepth)*0.1 + float64(parity)*0.2
				if brightness < 0.5 {
					shade = 2
				} else if brightness > 0.9 {
					shade = 0
				}
			} else if pixelZ > 0 && sampled[index-world.MapDataSide] {
				delta := float64(height-heights[index-world.MapDataSide])*4/float64(areaSize+4) + (float64(parity)-0.5)*0.4
				if delta > 0.6 {
					shade = 2
				} else if delta < -0.6 {
					shade = 0
				}
			}
			colors[index] = base*4 + shade
			heights[index] = height
			sampled[index] = true
		}
	}
	e.mu.RUnlock()
	for _, pos := range staleBanners {
		if _, err := e.RemoveMapBannerMarker(id, pos); err != nil {
			return err
		}
	}
	return e.UpdateMapColors(id, colors[:])
}

func (e *Engine) mapAreaLoadedForNetherLocked(startX, startZ int32, size int) bool {
	startChunk := (world.BlockPos{X: startX, Y: world.MinWorldY, Z: startZ}).ToChunkPos()
	chunk := e.World[startChunk]
	if chunk == nil || !chunk.HasPersistedContent() {
		return false
	}
	for dz := 0; dz < size; dz++ {
		for dx := 0; dx < size; dx++ {
			pos := world.BlockPos{X: startX + int32(dx), Y: world.MinWorldY, Z: startZ + int32(dz)}
			if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
				return false
			}
			if e.World[pos.ToChunkPos()] == nil {
				return false
			}
		}
	}
	return true
}

func netherMapColorBase(centerX, centerZ int32, pixelX, pixelZ int, scale int32) byte {
	// MapItem.update computes the sample origin from center/scale before
	// multiplying back. Preserve Java's integer truncation and int32 overflow.
	x := (centerX/scale + int32(pixelX) - world.MapDataSide/2) * scale
	z := (centerZ/scale + int32(pixelZ) - world.MapDataSide/2) * scale
	noise := x + z*231871
	noise = noise*noise*31287121 + noise*11
	if (noise>>20)&1 == 0 {
		return inventory.MapColorBaseID(inventory.ItemDirt)
	}
	return inventory.MapColorBaseID(inventory.ItemStone)
}

func mapPixelDueForCarrier(pixelX, pixelZ int, carriers []Vec3, data world.MapData, updateColumn int) bool {
	if pixelX&15 != updateColumn {
		return false
	}
	blockScale := int32(1) << data.Scale
	radius := 128 / int(blockScale)
	if data.Dimension == world.MapDimensionNether {
		// The Nether has a ceiling, so vanilla samples a smaller map radius.
		radius /= 2
	}
	radiusSquared := radius * radius
	innerRadius := radius - 2
	innerRadiusSquared := innerRadius * innerRadius
	for _, carrier := range carriers {
		// Vanilla floors the block delta first, then divides by the map scale.
		// Keeping that order matters for negative coordinates and scales > 1.
		mapX := 64 + int(math.Floor(carrier.X-float64(data.CenterX)))/int(blockScale)
		mapZ := 64 + int(math.Floor(carrier.Z-float64(data.CenterZ)))/int(blockScale)
		dx, dz := pixelX-mapX, pixelZ-mapZ
		distanceSquared := dx*dx + dz*dz
		if distanceSquared < radiusSquared && (distanceSquared <= innerRadiusSquared || (pixelX+pixelZ)&1 != 0) {
			return true
		}
	}
	return false
}

// mapSurfaceAreaLocked follows the map sampling granularity: a scale-N pixel
// represents a 2^N by 2^N block area. It returns the most common visible map
// color, the mean surface height, and the mean depth of water columns. The
// whole pixel is deferred when any contributing chunk is not loaded.
func (e *Engine) mapSurfaceAreaLocked(startX, startZ int32, size int) (byte, int32, float64, bool) {
	if size < 1 || size > 16 {
		return 0, 0, 0, false
	}
	var counts [64]uint16
	var firstSeen [64]uint8
	var averageHeight float64
	var waterDepth float64
	var winning byte
	var maxCount uint16
	var ordinal uint8
	for dz := 0; dz < size; dz++ {
		for dx := 0; dx < size; dx++ {
			x, z := startX+int32(dx), startZ+int32(dz)
			base, height, depth, ok := e.mapSurfaceSampleLocked(x, z)
			if !ok {
				return 0, 0, 0, false
			}
			averageHeight += float64(height)
			waterDepth += depth
			if base == 0 {
				continue
			}
			if counts[base] == 0 {
				firstSeen[base] = ordinal
				ordinal++
			}
			counts[base]++
			if counts[base] > maxCount || (counts[base] == maxCount && firstSeen[base] < firstSeen[winning]) {
				winning, maxCount = base, counts[base]
			}
		}
	}
	if winning == 0 {
		return 0, int32(averageHeight / float64(size*size)), 0, true
	}
	return winning, int32(averageHeight / float64(size*size)), waterDepth / float64(size*size), true
}

func (e *Engine) mapSurfaceSampleLocked(x, z int32) (byte, int32, float64, bool) {
	if !world.ValidBlockCoordinates(x, world.MinWorldY, z) {
		return 0, 0, 0, false
	}
	chunk := e.World[world.BlockPos{X: x, Y: world.MinWorldY, Z: z}.ToChunkPos()]
	if chunk == nil {
		return 0, 0, 0, false
	}
	localX, localZ := int(x&15), int(z&15)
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
				waterDepth := 0
				if inventory.IsWaterBlock(state) {
					waterDepth = 1
					for y := sectionBaseY + int32(localY) - 1; y >= world.MinWorldY; y-- {
						if !inventory.IsWaterBlock(mapChunkBlockLocked(chunk, x, y, z)) {
							break
						}
						waterDepth++
					}
				}
				return base, sectionBaseY + int32(localY), float64(waterDepth), true
			}
		}
	}
	return 0, world.MinWorldY, 0, true
}

func mapChunkBlockLocked(chunk *world.Chunk, x, y, z int32) int32 {
	if chunk == nil || !world.ValidBlockCoordinates(x, y, z) || (world.BlockPos{X: x, Y: y, Z: z}).ToChunkPos() != chunk.Pos {
		return 0
	}
	sectionIndex := int(y>>4) - world.MinSectionY
	if sectionIndex < 0 || sectionIndex >= world.NumSections {
		return 0
	}
	section := chunk.Sections[sectionIndex]
	if section == nil {
		return 0
	}
	return section.GetBlock(int(x&15), int(y&15), int(z&15))
}
