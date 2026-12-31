package world

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/nbt"
)

func TestSaveManagerMapDataRoundTripAndVanillaFields(t *testing.T) {
	manager, err := NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()

	want := MapData{ID: 42, Dimension: MapDimensionNether, CenterX: -123456, CenterZ: 98765, Scale: 4, Banners: []MapBannerMarker{{X: 12, Y: 64, Z: -9, Color: "cyan", Name: "home"}}}
	for index := range want.Colors {
		want.Colors[index] = byte((index*37 + index/128) % 256)
	}
	if err := manager.SaveMapData(want); err != nil {
		t.Fatalf("save map: %v", err)
	}
	path := filepath.Join(manager.worldDir, "data", "minecraft", "maps", "42.dat")
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("map file missing at vanilla path: %v", err)
	}

	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	_, root, decodeErr := nbt.ReadGzipped(file)
	closeErr := file.Close()
	if decodeErr != nil || closeErr != nil {
		t.Fatalf("read raw map NBT: decode=%v close=%v", decodeErr, closeErr)
	}
	contents, ok := root.Get("data").(*nbt.CompoundTag)
	if !ok || contents == nil {
		t.Fatal("map file lacks vanilla data compound")
	}
	if got := contents.GetString("dimension"); got != "minecraft:the_nether" {
		t.Fatalf("dimension = %q, want minecraft:the_nether", got)
	}
	if got, ok := contents.Get("colors").(*nbt.ByteArrayTag); !ok || got == nil || len(got.Value) != MapDataSide*MapDataSide {
		t.Fatalf("colors tag = %#v, want %d-byte array", contents.Get("colors"), MapDataSide*MapDataSide)
	}

	got, err := manager.LoadMapData(want.ID)
	if err != nil {
		t.Fatalf("load map: %v", err)
	}
	if got == nil || !reflect.DeepEqual(*got, want) {
		t.Fatalf("round-trip map = %#v, want %#v", got, want)
	}

	want.CenterX++
	want.Colors[0] = 253
	if err := manager.SaveMapData(want); err != nil {
		t.Fatalf("replace valid map: %v", err)
	}
	got, err = manager.LoadMapData(want.ID)
	if err != nil || got == nil || !reflect.DeepEqual(*got, want) {
		t.Fatalf("updated map = %#v, error %v, want %#v", got, err, want)
	}
}

func TestSaveManagerMapDataMissingAndClosed(t *testing.T) {
	manager, err := NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if got, err := manager.LoadMapData(0); err != nil || got != nil {
		t.Fatalf("missing map = %#v, error %v, want nil, nil", got, err)
	}
	if err := manager.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := manager.LoadMapData(0); !errors.Is(err, os.ErrClosed) {
		t.Fatalf("load after close error = %v, want os.ErrClosed", err)
	}
	if err := manager.SaveMapData(MapData{ID: 0}); !errors.Is(err, os.ErrClosed) {
		t.Fatalf("save after close error = %v, want os.ErrClosed", err)
	}
}

func TestMapDataIDScaleAndDimensionValidation(t *testing.T) {
	for _, test := range []struct {
		name string
		data MapData
	}{
		{name: "negative id", data: MapData{ID: -1}},
		{name: "unsupported dimension", data: MapData{ID: 1, Dimension: MapDimension(3)}},
		{name: "scale too large", data: MapData{ID: 1, Scale: 5}},
		{name: "invalid banner name UTF-8", data: MapData{ID: 1, Banners: []MapBannerMarker{{Color: "red", Name: string([]byte{0xff})}}}},
		{name: "oversized banner name", data: MapData{ID: 1, Banners: []MapBannerMarker{{Color: "red", Name: strings.Repeat("x", 32768)}}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := ValidateMapData(test.data); err == nil {
				t.Fatal("invalid map data passed validation")
			}
			manager, err := NewSaveManager(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			defer manager.Close()
			if err := manager.SaveMapData(test.data); err == nil {
				t.Fatal("invalid map data was saved")
			}
		})
	}
	manager, err := NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()
	if _, err := manager.LoadMapData(-1); err == nil {
		t.Fatal("negative map ID was accepted for loading")
	}
}

func TestSaveManagerNextMapIDConcurrentAndPersistent(t *testing.T) {
	worldDir := t.TempDir()
	manager, err := NewSaveManager(worldDir)
	if err != nil {
		t.Fatal(err)
	}
	const count = 48
	ids := make(chan int32, count)
	errs := make(chan error, count)
	var workers sync.WaitGroup
	for i := 0; i < count; i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			id, err := manager.NextMapID()
			if err != nil {
				errs <- err
				return
			}
			ids <- id
		}()
	}
	workers.Wait()
	close(ids)
	close(errs)
	for err := range errs {
		t.Errorf("reserve map ID: %v", err)
	}
	gotIDs := make([]int, 0, count)
	for id := range ids {
		gotIDs = append(gotIDs, int(id))
	}
	if len(gotIDs) != count {
		t.Fatalf("reserved %d map IDs, want %d", len(gotIDs), count)
	}
	sort.Ints(gotIDs)
	for want, got := range gotIDs {
		if got != want {
			t.Fatalf("sorted map IDs = %v; first mismatch at index %d: got %d", gotIDs, want, got)
		}
	}
	if err := manager.Close(); err != nil {
		t.Fatal(err)
	}

	reopened, err := NewSaveManager(worldDir)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if got, err := reopened.NextMapID(); err != nil || got != count {
		t.Fatalf("first ID after reopen = %d, error %v, want %d", got, err, count)
	}
	if got, err := reopened.NextMapID(); err != nil || got != count+1 {
		t.Fatalf("next ID after reopen = %d, error %v, want %d", got, err, count+1)
	}

	file, err := os.Open(filepath.Join(worldDir, "data", "minecraft", "maps", "last_id.dat"))
	if err != nil {
		t.Fatal(err)
	}
	_, root, decodeErr := nbt.ReadGzipped(file)
	closeErr := file.Close()
	if decodeErr != nil || closeErr != nil {
		t.Fatalf("read last_id.dat: decode=%v close=%v", decodeErr, closeErr)
	}
	if got := root.GetInt("map"); got != count+1 {
		t.Fatalf("stored last map ID=%d, want %d", got, count+1)
	}
}

func TestSaveManagerNextMapIDSkipsExistingMapWhenCounterIsMissing(t *testing.T) {
	manager, err := NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()
	if err := manager.SaveMapData(MapData{ID: 0}); err != nil {
		t.Fatal(err)
	}
	if got, err := manager.NextMapID(); err != nil || got != 1 {
		t.Fatalf("reserved ID with existing 0.dat = %d, error %v, want 1", got, err)
	}
}

func TestSaveManagerLoadsLegacyMapAndWritesCurrentLayout(t *testing.T) {
	worldDir := t.TempDir()
	manager, err := NewSaveManager(worldDir)
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()

	want := MapData{ID: 77, Dimension: MapDimensionEnd, CenterX: 123, CenterZ: -456, Scale: 2}
	want.Colors[17] = 91
	legacyPath := legacyMapDataPath(filepath.Join(worldDir, "data"), want.ID)
	if err := os.MkdirAll(filepath.Dir(legacyPath), 0755); err != nil {
		t.Fatal(err)
	}
	if err := writeGzippedNBTAtomically(legacyPath, mapDataNBT(want)); err != nil {
		t.Fatal(err)
	}

	got, err := manager.LoadMapData(want.ID)
	if err != nil || got == nil || !reflect.DeepEqual(*got, want) {
		t.Fatalf("legacy map load = %#v, error %v, want %#v", got, err, want)
	}
	want.Colors[18] = 92
	if err := manager.SaveMapData(want); err != nil {
		t.Fatal(err)
	}
	currentPath := mapDataPath(filepath.Join(worldDir, "data", "minecraft", "maps"), want.ID)
	if _, err := os.Stat(currentPath); err != nil {
		t.Fatalf("save did not write current path: %v", err)
	}
	got, err = manager.LoadMapData(want.ID)
	if err != nil || got == nil || !reflect.DeepEqual(*got, want) {
		t.Fatalf("current map after legacy migration = %#v, error %v, want %#v", got, err, want)
	}
}

func TestSaveManagerNextMapIDMigratesLegacyCounterWithoutCollision(t *testing.T) {
	worldDir := t.TempDir()
	manager, err := NewSaveManager(worldDir)
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()

	dataDir := filepath.Join(worldDir, "data")
	legacyMapPath := legacyMapDataPath(dataDir, 8)
	if err := os.MkdirAll(filepath.Dir(legacyMapPath), 0755); err != nil {
		t.Fatal(err)
	}
	if err := writeGzippedNBTAtomically(legacyMapPath, mapDataNBT(MapData{ID: 8})); err != nil {
		t.Fatal(err)
	}
	legacyCounterPath := filepath.Join(dataDir, "idcounts.dat")
	if err := os.WriteFile(legacyCounterPath, encodeIDCountsTestNBT(t, &nbt.IntTag{Value: 8}), 0600); err != nil {
		t.Fatal(err)
	}

	if got, err := manager.NextMapID(); err != nil || got != 9 {
		t.Fatalf("first migrated ID = %d, error %v, want 9", got, err)
	}
	newCounterPath := filepath.Join(dataDir, "minecraft", "maps", "last_id.dat")
	file, err := os.Open(newCounterPath)
	if err != nil {
		t.Fatal(err)
	}
	_, root, decodeErr := nbt.ReadGzipped(file)
	closeErr := file.Close()
	if decodeErr != nil || closeErr != nil {
		t.Fatalf("read migrated counter: decode=%v close=%v", decodeErr, closeErr)
	}
	if got := root.GetInt("map"); got != 9 {
		t.Fatalf("migrated last ID = %d, want 9", got)
	}
	if got, err := manager.NextMapID(); err != nil || got != 10 {
		t.Fatalf("second migrated ID = %d, error %v, want 10", got, err)
	}
}

func TestSaveManagerNextMapIDFailsClosedOnCorruptLegacyCounter(t *testing.T) {
	worldDir := t.TempDir()
	manager, err := NewSaveManager(worldDir)
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()
	path := filepath.Join(worldDir, "data", "idcounts.dat")
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	corrupt := []byte("not gzip")
	if err := os.WriteFile(path, corrupt, 0600); err != nil {
		t.Fatal(err)
	}
	if id, err := manager.NextMapID(); err == nil {
		t.Fatalf("corrupt legacy counter reserved ID %d", id)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, corrupt) {
		t.Fatal("corrupt legacy counter was overwritten")
	}
	if _, err := os.Stat(filepath.Join(worldDir, "data", "minecraft", "maps", "last_id.dat")); !os.IsNotExist(err) {
		t.Fatalf("created current counter after legacy corruption: stat error %v", err)
	}
}

func TestSaveManagerNextMapIDRejectsCorruptCounterWithoutReset(t *testing.T) {
	for _, test := range []struct {
		name string
		data []byte
	}{
		{name: "invalid gzip", data: []byte("not gzip")},
		{name: "wrong tag type", data: encodeIDCountsTestNBT(t, &nbt.StringTag{Value: "12"})},
		{name: "negative counter", data: encodeIDCountsTestNBT(t, &nbt.IntTag{Value: -1})},
		{name: "missing counter", data: encodeIDCountsTestNBT(t, nil)},
	} {
		t.Run(test.name, func(t *testing.T) {
			worldDir := t.TempDir()
			manager, err := NewSaveManager(worldDir)
			if err != nil {
				t.Fatal(err)
			}
			defer manager.Close()
			path := filepath.Join(worldDir, "data", "minecraft", "maps", "last_id.dat")
			if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, test.data, 0600); err != nil {
				t.Fatal(err)
			}
			if id, err := manager.NextMapID(); err == nil {
				t.Fatalf("corrupt counter reserved ID %d", id)
			}
			got, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, test.data) {
				t.Fatal("corrupt last_id.dat was overwritten")
			}
		})
	}
}

func TestSaveManagerNextMapIDRejectsExhaustedCounter(t *testing.T) {
	worldDir := t.TempDir()
	manager, err := NewSaveManager(worldDir)
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()
	path := filepath.Join(worldDir, "data", "minecraft", "maps", "last_id.dat")
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, encodeIDCountsTestNBT(t, &nbt.IntTag{Value: int32(^uint32(0) >> 1)}), 0600); err != nil {
		t.Fatal(err)
	}
	if id, err := manager.NextMapID(); err == nil {
		t.Fatalf("exhausted map ID counter reserved %d", id)
	}
}

func encodeIDCountsTestNBT(t *testing.T, counter nbt.Tag) []byte {
	t.Helper()
	root := nbt.NewCompound()
	if counter != nil {
		root.Put("map", counter)
	}
	var encoded bytes.Buffer
	if err := nbt.WriteGzipped(&encoded, "", root); err != nil {
		t.Fatalf("encode idcounts NBT: %v", err)
	}
	return encoded.Bytes()
}

func TestSaveManagerMapDataRejectsCorruptionWithoutOverwriting(t *testing.T) {
	for _, test := range []struct {
		name string
		data []byte
	}{
		{name: "invalid gzip", data: []byte("not a gzip map")},
		{name: "invalid map shape", data: encodeMapTestNBT(t, func(root *nbt.CompoundTag) {
			contents := root.Get("data").(*nbt.CompoundTag)
			contents.Put("colors", &nbt.ByteArrayTag{Value: make([]byte, MapDataSide*MapDataSide-1)})
		})},
		{name: "invalid dimension", data: encodeMapTestNBT(t, func(root *nbt.CompoundTag) {
			contents := root.Get("data").(*nbt.CompoundTag)
			contents.Put("dimension", &nbt.StringTag{Value: "minecraft:unknown"})
		})},
	} {
		t.Run(test.name, func(t *testing.T) {
			manager, err := NewSaveManager(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			defer manager.Close()
			path := mapDataPath(filepath.Join(manager.worldDir, "data", "minecraft", "maps"), 7)
			if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, test.data, 0600); err != nil {
				t.Fatal(err)
			}
			if _, err := manager.LoadMapData(7); err == nil {
				t.Fatal("corrupt map file loaded without error")
			}
			before, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if err := manager.SaveMapData(MapData{ID: 7}); err == nil {
				t.Fatal("save replaced a corrupt existing map")
			}
			after, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(before, after) {
				t.Fatal("save changed the corrupt file despite refusing the write")
			}
		})
	}
}

func encodeMapTestNBT(t *testing.T, mutate func(*nbt.CompoundTag)) []byte {
	t.Helper()
	data := MapData{ID: 7, Dimension: MapDimensionOverworld}
	root := mapDataNBT(data)
	mutate(root)
	var encoded bytes.Buffer
	if err := nbt.WriteGzipped(&encoded, "", root); err != nil {
		t.Fatalf("encode map test NBT: %v", err)
	}
	return encoded.Bytes()
}
