package world

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"unicode/utf8"

	"github.com/HUA503/minecraft-go/pkg/nbt"
)

const (
	// MapDataSide is the width and height of a vanilla map's color raster.
	MapDataSide       = 128
	mapDataColorCount = MapDataSide * MapDataSide
)

// MapDimension identifies the three vanilla dimensions supported by map data.
// The numeric values match this project's world dimension IDs.
type MapDimension int

const (
	MapDimensionOverworld MapDimension = iota
	MapDimensionNether
	MapDimensionEnd
)

// MapData contains the persistent state of one filled map. Colors uses vanilla
// map palette bytes in row-major order, with north at the top of the raster.
type MapData struct {
	ID        int32
	Dimension MapDimension
	CenterX   int32
	CenterZ   int32
	Scale     uint8
	Colors    [mapDataColorCount]byte
	Banners   []MapBannerMarker
}

// MapBannerMarker records a banner shown as a persistent marker on a map.
// Color uses the vanilla dye color name; Name is an optional custom banner name.
type MapBannerMarker struct {
	X, Y, Z int32
	Color   string
	Name    string
}

var mapBannerColors = map[string]struct{}{
	"white": {}, "orange": {}, "magenta": {}, "light_blue": {}, "yellow": {},
	"lime": {}, "pink": {}, "gray": {}, "light_gray": {}, "cyan": {},
	"purple": {}, "blue": {}, "brown": {}, "green": {}, "red": {}, "black": {},
}

// ValidateMapData checks fields that are needed to address and decode a
// vanilla map file. The fixed-size Colors array guarantees an exact raster.
func ValidateMapData(data MapData) error {
	if data.ID < 0 {
		return fmt.Errorf("invalid map ID %d", data.ID)
	}
	if data.Dimension < MapDimensionOverworld || data.Dimension > MapDimensionEnd {
		return fmt.Errorf("invalid map dimension %d", data.Dimension)
	}
	if data.Scale > 4 {
		return fmt.Errorf("invalid map scale %d", data.Scale)
	}
	if len(data.Banners) > 4096 {
		return fmt.Errorf("too many map banner markers: %d", len(data.Banners))
	}
	seen := make(map[[3]int32]struct{}, len(data.Banners))
	for _, marker := range data.Banners {
		if _, ok := mapBannerColors[marker.Color]; !ok {
			return fmt.Errorf("invalid map banner color %q", marker.Color)
		}
		if !utf8.ValidString(marker.Name) || len(marker.Name) > 32767 {
			return fmt.Errorf("invalid map banner name")
		}
		key := [3]int32{marker.X, marker.Y, marker.Z}
		if _, ok := seen[key]; ok {
			return fmt.Errorf("duplicate map banner marker at %d,%d,%d", marker.X, marker.Y, marker.Z)
		}
		seen[key] = struct{}{}
	}
	return nil
}

// SaveMapData atomically stores one vanilla-compatible gzip-NBT map file at
// data/minecraft/maps/<id>.dat. An existing invalid file is preserved rather
// than silently overwritten, matching SaveLevel's fail-closed behavior.
func (sm *SaveManager) SaveMapData(data MapData) error {
	if sm == nil {
		return fmt.Errorf("missing save manager")
	}
	if err := ValidateMapData(data); err != nil {
		return err
	}

	sm.mu.Lock()
	defer sm.mu.Unlock()
	if sm.closed {
		return os.ErrClosed
	}

	mapDir, err := sm.mapDataDirectoryLocked()
	if err != nil {
		return err
	}

	path := mapDataPath(mapDir, data.ID)
	if _, err := os.Stat(path); err == nil {
		if _, err := readMapData(path, data.ID); err != nil {
			return fmt.Errorf("refuse to replace invalid map file %s: %w", filepath.Base(path), err)
		}
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("inspect map file: %w", err)
	}

	return writeGzippedNBTAtomically(path, mapDataNBT(data))
}

// NextMapID reserves and persists a vanilla map ID in data/minecraft/maps/
// last_id.dat. The reservation is synced before the ID is returned, so
// reopening the world cannot reuse it even if the map payload is saved later.
// Older worlds using data/idcounts.dat remain readable.
func (sm *SaveManager) NextMapID() (int32, error) {
	if sm == nil {
		return 0, fmt.Errorf("missing save manager")
	}
	sm.mu.Lock()
	defer sm.mu.Unlock()
	if sm.closed {
		return 0, os.ErrClosed
	}

	mapDir, err := sm.mapDataDirectoryLocked()
	if err != nil {
		return 0, err
	}
	path := filepath.Join(mapDir, "last_id.dat")
	root := nbt.NewCompound()
	nextID := int32(0)
	if file, openErr := os.Open(path); openErr == nil {
		_, existing, readErr := nbt.ReadGzipped(file)
		closeErr := file.Close()
		if readErr != nil {
			return 0, fmt.Errorf("refuse to replace unreadable last_id.dat: %w", readErr)
		}
		if closeErr != nil {
			return 0, fmt.Errorf("close existing last_id.dat: %w", closeErr)
		}
		if existing == nil {
			return 0, fmt.Errorf("refuse to replace last_id.dat without root compound")
		}
		root = existing
		count, ok := root.Get("map").(*nbt.IntTag)
		if !ok || count == nil || count.Value < 0 {
			return 0, fmt.Errorf("refuse to replace last_id.dat with invalid map counter")
		}
		if count.Value == math.MaxInt32 {
			return 0, fmt.Errorf("map ID space exhausted")
		}
		nextID = count.Value + 1
	} else if !os.IsNotExist(openErr) {
		return 0, fmt.Errorf("open last_id.dat: %w", openErr)
	} else {
		// The previous implementation stored the next available value in
		// idcounts.dat. Keep that meaning when migrating old project worlds.
		legacyPath := filepath.Join(sm.worldDir, "data", "idcounts.dat")
		if file, legacyErr := os.Open(legacyPath); legacyErr == nil {
			_, existing, readErr := nbt.ReadGzipped(file)
			closeErr := file.Close()
			if readErr != nil {
				return 0, fmt.Errorf("refuse to replace unreadable idcounts.dat: %w", readErr)
			}
			if closeErr != nil {
				return 0, fmt.Errorf("close existing idcounts.dat: %w", closeErr)
			}
			if existing == nil {
				return 0, fmt.Errorf("refuse to replace idcounts.dat without root compound")
			}
			root = existing
			count, ok := root.Get("map").(*nbt.IntTag)
			if !ok || count == nil || count.Value < 0 {
				return 0, fmt.Errorf("refuse to replace idcounts.dat with invalid map counter")
			}
			nextID = count.Value
		} else if !os.IsNotExist(legacyErr) {
			return 0, fmt.Errorf("open idcounts.dat: %w", legacyErr)
		}
	}
	for {
		if _, statErr := os.Lstat(mapDataPath(mapDir, nextID)); os.IsNotExist(statErr) {
			if _, legacyErr := os.Lstat(legacyMapDataPath(filepath.Join(sm.worldDir, "data"), nextID)); os.IsNotExist(legacyErr) {
				break
			} else if legacyErr != nil {
				return 0, fmt.Errorf("inspect legacy map ID %d before reservation: %w", nextID, legacyErr)
			}
		} else if statErr != nil {
			return 0, fmt.Errorf("inspect map ID %d before reservation: %w", nextID, statErr)
		}
		if nextID == math.MaxInt32 {
			return 0, fmt.Errorf("map ID space exhausted")
		}
		nextID++
	}
	// Legacy idcounts values represented the next candidate. If an ID had
	// already been written since that counter, the loop above safely advances.
	root.Put("map", &nbt.IntTag{Value: nextID})
	if err := writeGzippedNBTAtomically(path, root); err != nil {
		return 0, fmt.Errorf("persist last map ID: %w", err)
	}
	return nextID, nil
}

// mapDataDirectoryLocked creates the current 26.1+ map directory. The caller
// must hold sm.mu so directory creation is serialized with map writes.
func (sm *SaveManager) mapDataDirectoryLocked() (string, error) {
	mapDir := filepath.Join(sm.worldDir, "data", "minecraft", "maps")
	nearestExistingDir, err := nearestExistingDirectory(mapDir)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(mapDir, 0755); err != nil {
		return "", fmt.Errorf("create map data directory: %w", err)
	}
	if err := syncDirectoryTree(mapDir, nearestExistingDir); err != nil {
		return "", fmt.Errorf("sync map data directory: %w", err)
	}
	return mapDir, nil
}

func writeGzippedNBTAtomically(path string, root *nbt.CompoundTag) error {
	file, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".tmp-*")
	if err != nil {
		return fmt.Errorf("create temporary NBT file: %w", err)
	}
	tmpPath := file.Name()
	defer os.Remove(tmpPath)

	if err := nbt.WriteGzipped(file, "", root); err != nil {
		_ = file.Close()
		return fmt.Errorf("encode NBT: %w", err)
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		return fmt.Errorf("sync temporary NBT file: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close temporary NBT file: %w", err)
	}
	if err := replaceFile(tmpPath, path); err != nil {
		return fmt.Errorf("atomically replace NBT file: %w", err)
	}
	return nil
}

// LoadMapData reads current map files first and falls back to legacy
// data/map_<id>.dat. A missing map returns (nil, nil); malformed files error.
func (sm *SaveManager) LoadMapData(id int32) (*MapData, error) {
	if sm == nil {
		return nil, fmt.Errorf("missing save manager")
	}
	if id < 0 {
		return nil, fmt.Errorf("invalid map ID %d", id)
	}

	sm.mu.Lock()
	defer sm.mu.Unlock()
	if sm.closed {
		return nil, os.ErrClosed
	}

	data, err := readMapData(mapDataPath(filepath.Join(sm.worldDir, "data", "minecraft", "maps"), id), id)
	if os.IsNotExist(err) {
		data, err = readMapData(legacyMapDataPath(filepath.Join(sm.worldDir, "data"), id), id)
	}
	if os.IsNotExist(err) {
		return nil, nil
	}
	return data, err
}

func mapDataPath(mapDir string, id int32) string {
	return filepath.Join(mapDir, fmt.Sprintf("%d.dat", id))
}

func legacyMapDataPath(dataDir string, id int32) string {
	return filepath.Join(dataDir, fmt.Sprintf("map_%d.dat", id))
}

func mapDimensionName(dimension MapDimension) string {
	switch dimension {
	case MapDimensionOverworld:
		return "minecraft:overworld"
	case MapDimensionNether:
		return "minecraft:the_nether"
	case MapDimensionEnd:
		return "minecraft:the_end"
	default:
		return ""
	}
}

func mapDimensionFromName(name string) (MapDimension, bool) {
	switch name {
	case "minecraft:overworld":
		return MapDimensionOverworld, true
	case "minecraft:the_nether":
		return MapDimensionNether, true
	case "minecraft:the_end":
		return MapDimensionEnd, true
	default:
		return 0, false
	}
}

func mapDataNBT(data MapData) *nbt.CompoundTag {
	root := nbt.NewCompound()
	root.Put("DataVersion", &nbt.IntTag{Value: MinecraftDataVersion})
	contents := nbt.NewCompound()
	contents.Put("scale", &nbt.ByteTag{Value: int8(data.Scale)})
	contents.Put("trackingPosition", &nbt.ByteTag{Value: 1})
	contents.Put("unlimitedTracking", &nbt.ByteTag{Value: 0})
	contents.Put("locked", &nbt.ByteTag{Value: 0})
	contents.Put("xCenter", &nbt.IntTag{Value: data.CenterX})
	contents.Put("zCenter", &nbt.IntTag{Value: data.CenterZ})
	contents.Put("dimension", &nbt.StringTag{Value: mapDimensionName(data.Dimension)})
	colors := make([]byte, len(data.Colors))
	copy(colors, data.Colors[:])
	contents.Put("colors", &nbt.ByteArrayTag{Value: colors})
	banners := &nbt.ListTag{ElementType: nbt.TagCompound}
	for _, marker := range data.Banners {
		entry := nbt.NewCompound()
		entry.Put("Color", &nbt.StringTag{Value: marker.Color})
		if marker.Name != "" {
			entry.Put("Name", &nbt.StringTag{Value: marker.Name})
		}
		pos := nbt.NewCompound()
		pos.Put("X", &nbt.IntTag{Value: marker.X})
		pos.Put("Y", &nbt.IntTag{Value: marker.Y})
		pos.Put("Z", &nbt.IntTag{Value: marker.Z})
		entry.Put("Pos", pos)
		banners.Elements = append(banners.Elements, entry)
	}
	contents.Put("banners", banners)
	root.Put("data", contents)
	return root
}

func readMapData(path string, expectedID int32) (*MapData, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	_, root, readErr := nbt.ReadGzipped(file)
	closeErr := file.Close()
	if readErr != nil {
		return nil, fmt.Errorf("decode map NBT: %w", readErr)
	}
	if closeErr != nil {
		return nil, fmt.Errorf("close map file: %w", closeErr)
	}
	if root == nil {
		return nil, fmt.Errorf("missing root compound")
	}
	if rawVersion := root.Get("DataVersion"); rawVersion != nil {
		if _, ok := rawVersion.(*nbt.IntTag); !ok {
			return nil, fmt.Errorf("DataVersion must be an int")
		}
	}
	contents, ok := root.Get("data").(*nbt.CompoundTag)
	if !ok || contents == nil {
		return nil, fmt.Errorf("missing data compound")
	}
	scale, ok := contents.Get("scale").(*nbt.ByteTag)
	if !ok || scale == nil || scale.Value < 0 || scale.Value > 4 {
		return nil, fmt.Errorf("invalid map scale")
	}
	xCenter, ok := contents.Get("xCenter").(*nbt.IntTag)
	if !ok || xCenter == nil {
		return nil, fmt.Errorf("missing or invalid xCenter")
	}
	zCenter, ok := contents.Get("zCenter").(*nbt.IntTag)
	if !ok || zCenter == nil {
		return nil, fmt.Errorf("missing or invalid zCenter")
	}
	dimensionTag, ok := contents.Get("dimension").(*nbt.StringTag)
	if !ok || dimensionTag == nil {
		return nil, fmt.Errorf("missing or invalid dimension")
	}
	dimension, ok := mapDimensionFromName(dimensionTag.Value)
	if !ok {
		return nil, fmt.Errorf("unsupported map dimension %q", dimensionTag.Value)
	}
	colors, ok := contents.Get("colors").(*nbt.ByteArrayTag)
	if !ok || colors == nil || len(colors.Value) != mapDataColorCount {
		return nil, fmt.Errorf("map colors must contain exactly %d bytes", mapDataColorCount)
	}
	data := &MapData{ID: expectedID, Dimension: dimension, CenterX: xCenter.Value, CenterZ: zCenter.Value, Scale: uint8(scale.Value)}
	copy(data.Colors[:], colors.Value)
	if rawBanners := contents.Get("banners"); rawBanners != nil {
		list, ok := rawBanners.(*nbt.ListTag)
		if !ok || list == nil || list.ElementType != nbt.TagCompound || len(list.Elements) > 4096 {
			return nil, fmt.Errorf("invalid map banners list")
		}
		for _, raw := range list.Elements {
			entry, ok := raw.(*nbt.CompoundTag)
			if !ok || entry == nil {
				return nil, fmt.Errorf("invalid map banner entry")
			}
			color, ok := entry.Get("Color").(*nbt.StringTag)
			pos, posOK := entry.Get("Pos").(*nbt.CompoundTag)
			if !ok || color == nil || !posOK || pos == nil {
				return nil, fmt.Errorf("map banner missing color or position")
			}
			x, xOK := pos.Get("X").(*nbt.IntTag)
			y, yOK := pos.Get("Y").(*nbt.IntTag)
			z, zOK := pos.Get("Z").(*nbt.IntTag)
			if !xOK || x == nil || !yOK || y == nil || !zOK || z == nil {
				return nil, fmt.Errorf("map banner has invalid position")
			}
			marker := MapBannerMarker{X: x.Value, Y: y.Value, Z: z.Value, Color: color.Value}
			if rawName := entry.Get("Name"); rawName != nil {
				name, ok := rawName.(*nbt.StringTag)
				if !ok || name == nil {
					return nil, fmt.Errorf("map banner has invalid name")
				}
				marker.Name = name.Value
			}
			data.Banners = append(data.Banners, marker)
		}
	}
	if err := ValidateMapData(*data); err != nil {
		return nil, err
	}
	return data, nil
}
