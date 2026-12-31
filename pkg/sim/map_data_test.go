package sim

import (
	"reflect"
	"sync"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestConcurrentMapCreationReservesWorldGlobalIDsAcrossDimensions(t *testing.T) {
	dir := t.TempDir()
	storage, err := world.NewSaveManager(dir)
	if err != nil {
		t.Fatal(err)
	}
	engine := NewEngine()
	if err := engine.SetStorage(storage); err != nil {
		t.Fatal(err)
	}
	const mapCount = 48
	created := make(chan world.MapData, mapCount)
	errors := make(chan error, mapCount)
	var workers sync.WaitGroup
	for index := 0; index < mapCount; index++ {
		workers.Add(1)
		go func(dimension int) {
			defer workers.Done()
			engine.SwitchDimension(dimension)
			data, err := engine.CreateMap(int32(dimension), int32(dimension), 0)
			if err != nil {
				errors <- err
				return
			}
			created <- data
		}(index % 3)
	}
	workers.Wait()
	close(created)
	close(errors)
	for err := range errors {
		t.Errorf("create concurrent map: %v", err)
	}
	ids := make(map[int32]struct{}, mapCount)
	for data := range created {
		if _, duplicate := ids[data.ID]; duplicate {
			t.Fatalf("map ID %d was reserved more than once", data.ID)
		}
		ids[data.ID] = struct{}{}
	}
	if len(ids) != mapCount {
		t.Fatalf("created %d unique maps, want %d", len(ids), mapCount)
	}
	if err := engine.CloseStorage(); err != nil {
		t.Fatal(err)
	}
	reopened, err := world.NewSaveManager(dir)
	if err != nil {
		t.Fatal(err)
	}
	restored := NewEngine()
	if err := restored.SetStorage(reopened); err != nil {
		t.Fatal(err)
	}
	for id := int32(0); id < mapCount; id++ {
		if _, exists, err := restored.MapSnapshot(id); err != nil || !exists {
			t.Errorf("map %d missing after reopening shared world map directory (exists=%v err=%v)", id, exists, err)
		}
	}
	if err := restored.CloseStorage(); err != nil {
		t.Fatal(err)
	}
}

func TestEngineMapCreationUpdateAndRestartPersistence(t *testing.T) {
	dir := t.TempDir()
	storage, err := world.NewSaveManager(dir)
	if err != nil {
		t.Fatal(err)
	}
	engine := NewEngine()
	if err := engine.SetStorage(storage); err != nil {
		t.Fatal(err)
	}
	first, err := engine.CreateMap(-121, 73, 2)
	if err != nil || first.ID != 0 || first.Dimension != world.MapDimensionOverworld || first.CenterX != -121 || first.CenterZ != 73 {
		t.Fatalf("first map = %+v err=%v", first, err)
	}
	colors := make([]byte, world.MapDataSide*world.MapDataSide)
	for index := range colors {
		colors[index] = byte((index * 29) % 256)
	}
	var wantColors [world.MapDataSide * world.MapDataSide]byte
	copy(wantColors[:], colors)
	if err := engine.UpdateMapColors(first.ID, colors); err != nil {
		t.Fatalf("update map: %v", err)
	}
	if err := engine.CloseStorage(); err != nil {
		t.Fatalf("close first storage: %v", err)
	}

	reopened, err := world.NewSaveManager(dir)
	if err != nil {
		t.Fatal(err)
	}
	engine2 := NewEngine()
	if err := engine2.SetStorage(reopened); err != nil {
		t.Fatal(err)
	}
	defer engine2.CloseStorage()
	got, ok, err := engine2.MapSnapshot(first.ID)
	if err != nil || !ok || got.ID != first.ID {
		t.Fatalf("reloaded map = id=%d present=%v err=%v", got.ID, ok, err)
	}
	if got.Colors != wantColors {
		t.Fatal("reloaded map lost its color raster")
	}
	second, err := engine2.CreateMap(0, 0, 0)
	if err != nil || second.ID != 1 {
		t.Fatalf("second map id = %d err=%v, want 1", second.ID, err)
	}
}

func TestEngineMapsWorkWithoutStorageAndValidateRaster(t *testing.T) {
	engine := NewEngine()
	first, err := engine.CreateMap(12, -8, 0)
	if err != nil || first.ID != 0 {
		t.Fatalf("in-memory map = %+v err=%v", first, err)
	}
	if _, err := engine.CreateMap(0, 0, 5); err == nil {
		t.Fatal("accepted out-of-range map scale")
	}
	if err := engine.UpdateMapColors(first.ID, make([]byte, 10)); err == nil {
		t.Fatal("accepted incomplete map raster")
	}
	if err := engine.UpdateMapColors(99, make([]byte, world.MapDataSide*world.MapDataSide)); err == nil {
		t.Fatal("updated absent map ID")
	}
}

func TestMapBannerMarkerTogglePersistsAndRemoves(t *testing.T) {
	dir := t.TempDir()
	storage, err := world.NewSaveManager(dir)
	if err != nil {
		t.Fatal(err)
	}
	engine := NewEngine()
	if err := engine.SetStorage(storage); err != nil {
		t.Fatal(err)
	}
	mapData, err := engine.CreateMap(0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	marker := world.MapBannerMarker{X: 12, Y: 70, Z: -4, Color: "red"}
	if added, err := engine.ToggleMapBannerMarker(mapData.ID, marker); err != nil || !added {
		t.Fatalf("add marker=(%v,%v), want true,nil", added, err)
	}
	marker.Color = "blue"
	if added, err := engine.ToggleMapBannerMarker(mapData.ID, marker); err != nil || !added {
		t.Fatalf("update marker color=(%v,%v), want true,nil", added, err)
	}
	updated, ok, err := engine.MapSnapshot(mapData.ID)
	if err != nil || !ok || len(updated.Banners) != 1 || updated.Banners[0] != marker {
		t.Fatalf("recolored markers=%+v present=%v err=%v", updated.Banners, ok, err)
	}
	if err := engine.CloseStorage(); err != nil {
		t.Fatal(err)
	}
	reopened, err := world.NewSaveManager(dir)
	if err != nil {
		t.Fatal(err)
	}
	engine2 := NewEngine()
	if err := engine2.SetStorage(reopened); err != nil {
		t.Fatal(err)
	}
	got, ok, err := engine2.MapSnapshot(mapData.ID)
	if err != nil || !ok || len(got.Banners) != 1 || got.Banners[0] != marker {
		t.Fatalf("persisted markers=%+v present=%v err=%v", got.Banners, ok, err)
	}
	if added, err := engine2.ToggleMapBannerMarker(mapData.ID, marker); err != nil || added {
		t.Fatalf("remove marker=(%v,%v), want false,nil", added, err)
	}
	got, ok, err = engine2.MapSnapshot(mapData.ID)
	if err != nil || !ok || len(got.Banners) != 0 {
		t.Fatalf("removed markers=%+v present=%v err=%v", got.Banners, ok, err)
	}
	if err := engine2.CloseStorage(); err != nil {
		t.Fatal(err)
	}
}

func TestApplyMapSnapshotReplacesAndPersistsAuthoritativeState(t *testing.T) {
	engine := NewEngine()
	storage, err := world.NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer storage.Close()
	engine.Storage = storage
	data := world.MapData{ID: 77, Dimension: world.MapDimensionNether, CenterX: -32, CenterZ: 64, Scale: 2, Banners: []world.MapBannerMarker{{X: 2, Y: 70, Z: 3, Color: "red", Name: "base"}}}
	data.Colors[19] = 51
	if err := engine.ApplyMapSnapshot(data); err != nil {
		t.Fatal(err)
	}
	data.Banners[0].Name = "mutated caller copy"
	got, exists, err := engine.MapSnapshot(77)
	if err != nil || !exists || got.Banners[0].Name != "base" || got.Colors[19] != 51 || got.Dimension != world.MapDimensionNether || got.Scale != 2 {
		t.Fatalf("applied map snapshot=%+v exists=%t err=%v", got, exists, err)
	}
	invalid := got
	invalid.Banners = append(invalid.Banners, invalid.Banners[0])
	if err := engine.ApplyMapSnapshot(invalid); err == nil {
		t.Fatal("accepted duplicate banner marker")
	}
	unchanged, _, err := engine.MapSnapshot(77)
	if err != nil || len(unchanged.Banners) != 1 || unchanged.Banners[0].Name != "base" {
		t.Fatalf("invalid snapshot changed map: %+v err=%v", unchanged, err)
	}
}

func TestCarriedMapIDsAreUniqueAndIncludeOffhand(t *testing.T) {
	engine := NewEngine()
	first := engine.AddPlayer("first-map-carrier", [16]byte{10}, Vec3{})
	second := engine.AddPlayer("second-map-carrier", [16]byte{11}, Vec3{})
	for _, id := range []int32{9, 3, 9} {
		stack, ok := inventory.FilledMapStack(id)
		if !ok {
			t.Fatalf("could not create filled map %d", id)
		}
		first.Inventory.AddItemStack(stack)
	}
	offhand, ok := inventory.FilledMapStack(7)
	if !ok {
		t.Fatal("could not create offhand map")
	}
	second.Inventory.Offhand = offhand
	if got := engine.CarriedMapIDs(); !reflect.DeepEqual(got, []int32{3, 7, 9}) {
		t.Fatalf("carried map IDs=%v want [3 7 9]", got)
	}
}

func TestUseEmptyMapMatchesSurvivalAndCreativeInventoryRules(t *testing.T) {
	t.Run("replace single map", func(t *testing.T) {
		engine := NewEngine()
		player := engine.AddPlayer("single", [16]byte{12}, Vec3{X: 4.5, Y: 65, Z: 8.5})
		player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemMap, Count: 1}
		data, err := engine.UseEmptyMap(player.ID)
		if err != nil {
			t.Fatal(err)
		}
		if id, ok := inventory.FilledMapID(player.Inventory.Slots[0]); !ok || id != data.ID {
			t.Fatalf("selected slot=%+v mapID=%d", player.Inventory.Slots[0], data.ID)
		}
	})
	t.Run("split stacked maps", func(t *testing.T) {
		engine := NewEngine()
		player := engine.AddPlayer("stacked", [16]byte{13}, Vec3{})
		player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemMap, Count: 3}
		data, err := engine.UseEmptyMap(player.ID)
		if err != nil {
			t.Fatal(err)
		}
		if player.Inventory.Slots[0].Count != 2 {
			t.Fatalf("empty map remainder=%d want 2", player.Inventory.Slots[0].Count)
		}
		found := false
		for index, stack := range player.Inventory.Slots {
			if index != 0 {
				if id, ok := inventory.FilledMapID(stack); ok && id == data.ID {
					found = true
				}
			}
		}
		if !found {
			t.Fatal("filled map was not placed in an empty slot")
		}
	})
	t.Run("creative preserves source map", func(t *testing.T) {
		engine := NewEngine()
		player := engine.AddPlayer("creative", [16]byte{14}, Vec3{})
		player.GameMode = 1
		player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemMap, Count: 1}
		data, err := engine.UseEmptyMap(player.ID)
		if err != nil {
			t.Fatal(err)
		}
		if player.Inventory.Slots[0].ItemID != inventory.ItemMap || player.Inventory.Slots[0].Count != 1 {
			t.Fatal("creative source map changed")
		}
		found := false
		for index, stack := range player.Inventory.Slots {
			if index != 0 {
				if id, ok := inventory.FilledMapID(stack); ok && id == data.ID {
					found = true
				}
			}
		}
		if !found {
			t.Fatal("creative filled map was not placed in an empty slot")
		}
	})
	t.Run("no output slot refuses without consuming", func(t *testing.T) {
		engine := NewEngine()
		player := engine.AddPlayer("full", [16]byte{15}, Vec3{})
		for index := range player.Inventory.Slots {
			player.Inventory.Slots[index] = inventory.ItemStack{ItemID: inventory.ItemStone, Count: 64}
		}
		player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemMap, Count: 2}
		if _, err := engine.UseEmptyMap(player.ID); err == nil {
			t.Fatal("used map with no output space")
		}
		if player.Inventory.Slots[0].Count != 2 {
			t.Fatal("failed use consumed an empty map")
		}
	})
}

func TestMapRefreshRemovesBannerMarkersOnlyWhenTheirChunkIsLoaded(t *testing.T) {
	engine := NewEngine()
	mapData, err := engine.CreateMap(0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	unloadedPos := world.BlockPos{X: 128, Y: 70, Z: 128}
	if added, err := engine.ToggleMapBannerMarker(mapData.ID, world.MapBannerMarker{X: unloadedPos.X, Y: unloadedPos.Y, Z: unloadedPos.Z, Color: "blue"}); err != nil || !added {
		t.Fatalf("add unloaded marker=(%v,%v)", added, err)
	}
	pos := world.BlockPos{X: 8, Y: 70, Z: 8}
	engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.ColoredBannerBlockState(inventory.FirstColoredBannerItem+14, 0, false, 0))
	if added, err := engine.ToggleMapBannerMarker(mapData.ID, world.MapBannerMarker{X: pos.X, Y: pos.Y, Z: pos.Z, Color: "red"}); err != nil || !added {
		t.Fatalf("add marker=(%v,%v)", added, err)
	}
	if err := engine.UpdateMapFromLoadedWorld(mapData.ID); err != nil {
		t.Fatal(err)
	}
	data, ok, err := engine.MapSnapshot(mapData.ID)
	if err != nil || !ok || len(data.Banners) != 2 {
		t.Fatalf("live banner markers=%+v present=%v err=%v", data.Banners, ok, err)
	}
	engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.ItemAir)
	if err := engine.UpdateMapFromLoadedWorld(mapData.ID); err != nil {
		t.Fatal(err)
	}
	data, ok, err = engine.MapSnapshot(mapData.ID)
	if err != nil || !ok || len(data.Banners) != 1 || data.Banners[0].Color != "blue" {
		t.Fatalf("broken banner markers=%+v present=%v err=%v", data.Banners, ok, err)
	}
}

func TestCreateMapForPlayerUsesCurrentPositionAndDimension(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("mapper", [16]byte{}, Vec3{X: -12.4, Y: 70, Z: 34.9})
	engine.SwitchDimension(1)
	data, err := engine.CreateMapForPlayer(player.ID, 1)
	if err != nil || data.ID != 0 || data.Dimension != world.MapDimensionNether || data.CenterX != 64 || data.CenterZ != 64 {
		t.Fatalf("player map = %+v err=%v", data, err)
	}
}

func TestMapCenterCoordinateAlignsScaleGridIncludingNegatives(t *testing.T) {
	for _, test := range []struct {
		position int32
		scale    uint8
		want     int32
	}{
		{-65, 0, -128}, {-64, 0, 0}, {0, 0, 0}, {63, 0, 0},
		{64, 0, 128}, {191, 0, 128}, {192, 0, 256},
		{-129, 0, -128}, {-128, 0, -128}, {-1, 0, 0},
		{-65, 1, -192}, {-64, 1, 64}, {0, 1, 64}, {191, 1, 64},
		{192, 1, 320}, {319, 1, 320}, {320, 1, 320},
	} {
		if got := mapCenterCoordinate(test.position, test.scale); got != test.want {
			t.Errorf("map center for x=%d scale=%d = %d, want %d", test.position, test.scale, got, test.want)
		}
	}
}

func TestScaleMapCreatesBlankHigherResolutionMapAndKeepsSource(t *testing.T) {
	engine := NewEngine()
	source, err := engine.CreateMap(-128, 256, 1)
	if err != nil {
		t.Fatal(err)
	}
	colors := make([]byte, world.MapDataSide*world.MapDataSide)
	colors[64*world.MapDataSide+64] = 57
	if err := engine.UpdateMapColors(source.ID, colors); err != nil {
		t.Fatal(err)
	}
	scaled, err := engine.ScaleMap(source.ID)
	if err != nil {
		t.Fatalf("scale map: %v", err)
	}
	if scaled.ID == source.ID || scaled.Scale != 2 || scaled.CenterX != source.CenterX || scaled.CenterZ != source.CenterZ {
		t.Fatalf("scaled map metadata = %+v, source=%+v", scaled, source)
	}
	if scaled.Colors[64*world.MapDataSide+64] != 0 {
		t.Fatalf("scaled map should start unexplored, center pixel = %d", scaled.Colors[64*world.MapDataSide+64])
	}
	if scaled.Colors[64*world.MapDataSide+96] != 0 {
		t.Fatalf("old map filled too much of expanded map at x=96: %d", scaled.Colors[64*world.MapDataSide+96])
	}
	original, ok, err := engine.MapSnapshot(source.ID)
	if err != nil || !ok || original.Scale != 1 || original.Colors[64*world.MapDataSide+64] != 57 {
		t.Fatalf("source map changed after scaling: %+v present=%v err=%v", original, ok, err)
	}
	if _, err := engine.ScaleMap(scaled.ID); err != nil {
		t.Fatalf("second scale: %v", err)
	}
	max, err := engine.ScaleMap(2)
	if err != nil || max.Scale != 4 {
		t.Fatalf("final supported scale = %+v err=%v", max, err)
	}
	if _, err := engine.ScaleMap(max.ID); err == nil {
		t.Fatal("scaled map beyond vanilla maximum")
	}
}

func TestMapSamplingUsesLoadedSurfaceAndPreservesUnloadedPixels(t *testing.T) {
	engine := NewEngine()
	chunkPos := world.ChunkPos{}
	chunk := world.NewChunk(chunkPos)
	engine.World[chunkPos] = chunk
	chunk.SetBlock(8, 64, 8, inventory.ItemGrass)
	data, err := engine.CreateMap(8, 8, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := engine.UpdateMapFromLoadedWorld(data.ID); err != nil {
		t.Fatalf("sample map: %v", err)
	}
	got, ok, err := engine.MapSnapshot(data.ID)
	if err != nil || !ok {
		t.Fatalf("snapshot sampled map: present=%v err=%v", ok, err)
	}
	center := 64*world.MapDataSide + 64
	if got.Colors[center] != 5 {
		t.Fatalf("sampled grass color = %d, want grass normal shade 5", got.Colors[center])
	}
	if got.Colors[0] != 0 {
		t.Fatalf("unloaded terrain pixel changed to %d", got.Colors[0])
	}
}

func TestMapRefreshReplacesLegacyGrayTerrainPixel(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 64, 8, inventory.ItemStone)
	engine.World[world.ChunkPos{}] = chunk
	data, err := engine.CreateMap(8, 8, 0)
	if err != nil {
		t.Fatal(err)
	}
	// A gray base color persisted from a prior map update should be replaced
	// by the loaded terrain's current map color when the map is refreshed.
	colors := make([]byte, world.MapDataSide*world.MapDataSide)
	center := 64*world.MapDataSide + 64
	colors[center] = 59*4 + 1
	if err := engine.UpdateMapColors(data.ID, colors); err != nil {
		t.Fatal(err)
	}
	if err := engine.UpdateMapFromLoadedWorld(data.ID); err != nil {
		t.Fatalf("refresh stale map pixel: %v", err)
	}
	got, ok, err := engine.MapSnapshot(data.ID)
	if err != nil || !ok {
		t.Fatalf("snapshot refreshed map: present=%v err=%v", ok, err)
	}
	if got.Colors[center] != 45 {
		t.Fatalf("refreshed stone pixel = %d, want stone base color with normal shade (45)", got.Colors[center])
	}
}

func TestMapPixelRefreshUsesOneStripeNearCarriers(t *testing.T) {
	data := world.MapData{Scale: 4}
	carriers := []Vec3{{X: 0, Z: 0}}
	if !mapPixelDueForCarrier(64, 64, carriers, data, 0) {
		t.Fatal("center pixel in current stripe should refresh near carrier")
	}
	if mapPixelDueForCarrier(65, 64, carriers, data, 0) {
		t.Fatal("pixel outside current stripe refreshed")
	}
	if mapPixelDueForCarrier(64, 64, carriers, data, 1) {
		t.Fatal("pixel outside current stripe refreshed")
	}
	if mapPixelDueForCarrier(0, 64, carriers, data, 0) {
		t.Fatal("pixel outside carrier radius refreshed")
	}
	if !mapPixelDueForCarrier(63, 64, carriers, data, 15) {
		t.Fatal("nearby pixel in wrapped stripe should refresh")
	}
}

func TestMapPixelRefreshMatchesVanillaRadiusAndNegativeCoordinateRounding(t *testing.T) {
	data := world.MapData{CenterX: 0, CenterZ: 0, Scale: 4}
	carriers := []Vec3{{X: -1, Z: 0}}
	// Vanilla floors -1 first, then divides by 16 (integer division), so the
	// carrier remains on map pixel 64. Its radius-8 diagonal corner is outside
	// the circular refresh area even though it lies inside a square radius.
	if !mapPixelDueForCarrier(64, 64, carriers, data, 0) {
		t.Fatal("carrier pixel should refresh")
	}
	if !mapPixelDueForCarrier(71, 64, carriers, data, 7) {
		t.Fatal("negative carrier delta used the wrong scale rounding")
	}
	if mapPixelDueForCarrier(71, 71, carriers, data, 7) {
		t.Fatal("diagonal pixel outside the circular radius refreshed")
	}
	if !mapPixelDueForCarrier(70, 64, carriers, data, 6) {
		t.Fatal("inner-radius pixel should refresh")
	}
	// The outer two-pixel band is dithered: one checkerboard parity updates.
	if mapPixelDueForCarrier(71, 65, carriers, data, 7) {
		t.Fatal("even-parity dither pixel should remain unchanged")
	}
	if !mapPixelDueForCarrier(71, 64, carriers, data, 7) {
		t.Fatal("odd-parity dither pixel should update")
	}
}

func TestNetherMapPixelRefreshUsesHalfRadius(t *testing.T) {
	data := world.MapData{Scale: 4, Dimension: world.MapDimensionNether}
	carriers := []Vec3{{X: 0, Z: 0}}
	if !mapPixelDueForCarrier(66, 64, carriers, data, 2) {
		t.Fatal("Nether inner-radius pixel should refresh")
	}
	if mapPixelDueForCarrier(68, 64, carriers, data, 4) {
		t.Fatal("Nether pixel at radius boundary should not refresh")
	}
}

func TestNetherMapUsesVanillaCoordinatePatternInsteadOfTerrainColor(t *testing.T) {
	engine := NewEngine()
	engine.SwitchDimension(1)
	chunk := world.NewChunk(world.ChunkPos{})
	engine.World[world.ChunkPos{}] = chunk
	data, err := engine.CreateMap(0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	center := 64*world.MapDataSide + 64
	if err := engine.UpdateMapFromLoadedWorld(data.ID); err != nil {
		t.Fatalf("refresh empty Nether map: %v", err)
	}
	got, ok, err := engine.MapSnapshot(data.ID)
	if err != nil || !ok {
		t.Fatalf("snapshot empty Nether map: present=%v err=%v", ok, err)
	}
	if got.Colors[center] != 0 {
		t.Fatalf("empty Nether chunk produced map color %d", got.Colors[center])
	}
	chunk.SetBlock(8, 64, 8, inventory.ItemGrass)
	if err := engine.UpdateMapFromLoadedWorld(data.ID); err != nil {
		t.Fatalf("refresh Nether map: %v", err)
	}
	got, ok, err = engine.MapSnapshot(data.ID)
	if err != nil || !ok {
		t.Fatalf("snapshot Nether map: present=%v err=%v", ok, err)
	}
	want := netherMapColorBase(data.CenterX, data.CenterZ, 64, 64, 1)*4 + 1
	if got.Colors[center] != want {
		t.Fatalf("Nether center color = %d, want vanilla coordinate-pattern color %d", got.Colors[center], want)
	}
	if got.Colors[center] == inventory.MapColorBaseID(inventory.ItemGrass)*4+1 {
		t.Fatal("Nether map exposed the underlying grass color")
	}

	base := netherMapColorBase(0, 0, 64, 64, 1)
	if base != inventory.MapColorBaseID(inventory.ItemDirt) && base != inventory.MapColorBaseID(inventory.ItemStone) {
		t.Fatalf("Nether synthetic base color = %d, want dirt or stone", base)
	}
	if again := netherMapColorBase(0, 0, 64, 64, 1); again != base {
		t.Fatalf("Nether pattern is not deterministic: first=%d second=%d", base, again)
	}
}

func TestScaledMapSamplingUsesDominantColorAcrossPixelArea(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	engine.World[world.ChunkPos{}] = chunk
	// The center pixel of a scale-1 map covers a 2x2 area. Three grass
	// columns must win over the lone stone column in the map color histogram.
	chunk.SetBlock(8, 64, 8, inventory.ItemGrass)
	chunk.SetBlock(9, 64, 8, inventory.ItemGrass)
	chunk.SetBlock(8, 64, 9, inventory.ItemGrass)
	chunk.SetBlock(9, 64, 9, inventory.ItemStone)
	data, err := engine.CreateMap(8, 8, 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := engine.UpdateMapFromLoadedWorld(data.ID); err != nil {
		t.Fatalf("sample scale-1 map: %v", err)
	}
	got, ok, err := engine.MapSnapshot(data.ID)
	if err != nil || !ok {
		t.Fatalf("snapshot sampled map: present=%v err=%v", ok, err)
	}
	center := 64*world.MapDataSide + 64
	if got.Colors[center] != 5 {
		t.Fatalf("dominant area color = %d, want grass normal shade 5", got.Colors[center])
	}
}

func TestScaledMapSamplingShadesWaterByDepth(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	engine.World[world.ChunkPos{}] = chunk
	for x := int32(8); x < 10; x++ {
		for z := int32(8); z < 10; z++ {
			chunk.SetBlock(x, 60, z, inventory.ItemStone)
			for y := int32(61); y <= 64; y++ {
				chunk.SetBlock(x, y, z, inventory.FluidBlockState(false, 0))
			}
		}
	}
	data, err := engine.CreateMap(8, 8, 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := engine.UpdateMapFromLoadedWorld(data.ID); err != nil {
		t.Fatalf("sample water map: %v", err)
	}
	got, _, err := engine.MapSnapshot(data.ID)
	if err != nil {
		t.Fatal(err)
	}
	center := 64*world.MapDataSide + 64
	if got.Colors[center] != 50 {
		t.Fatalf("four-block water depth color = %d, want bright water shade 50", got.Colors[center])
	}
}

func TestMapWaterDepthStopsAtMissingSection(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.Sections[3] = nil // section -1 below the water column is absent
	chunk.SetBlock(0, 0, 0, inventory.FluidBlockState(false, 0))
	engine.World[world.ChunkPos{}] = chunk
	data, err := engine.CreateMap(0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := engine.UpdateMapFromLoadedWorld(data.ID); err != nil {
		t.Fatalf("sample sparse water column: %v", err)
	}
	got, _, err := engine.MapSnapshot(data.ID)
	if err != nil {
		t.Fatal(err)
	}
	if color := got.Colors[64*world.MapDataSide+64]; color != 50 {
		t.Fatalf("water over missing section color = %d, want shallow water shade 50", color)
	}
}

func TestMapSamplingClearsExploredPixelWhenLoadedColumnBecomesEmpty(t *testing.T) {
	engine := NewEngine()
	chunkPos := world.ChunkPos{}
	engine.World[chunkPos] = world.NewChunk(chunkPos)
	data, err := engine.CreateMap(8, 8, 0)
	if err != nil {
		t.Fatal(err)
	}
	colors := make([]byte, world.MapDataSide*world.MapDataSide)
	center := 64*world.MapDataSide + 64
	colors[center] = 5
	if err := engine.UpdateMapColors(data.ID, colors); err != nil {
		t.Fatal(err)
	}
	if err := engine.UpdateMapFromLoadedWorld(data.ID); err != nil {
		t.Fatalf("sample empty loaded column: %v", err)
	}
	got, _, err := engine.MapSnapshot(data.ID)
	if err != nil || got.Colors[center] != 0 {
		t.Fatalf("loaded empty column left stale color %d (err=%v)", got.Colors[center], err)
	}

	engine.mu.Lock()
	delete(engine.World, chunkPos)
	engine.mu.Unlock()
	colors[center] = 5
	if err := engine.UpdateMapColors(data.ID, colors); err != nil {
		t.Fatal(err)
	}
	if err := engine.UpdateMapFromLoadedWorld(data.ID); err != nil {
		t.Fatalf("sample unloaded column: %v", err)
	}
	got, _, err = engine.MapSnapshot(data.ID)
	if err != nil || got.Colors[center] != 5 {
		t.Fatalf("unloaded column should preserve its prior color, got %d (err=%v)", got.Colors[center], err)
	}
}

func TestMapPlayerMarkersOnlyIncludesPlayersCarryingSameMap(t *testing.T) {
	engine := NewEngine()
	first := engine.AddPlayer("first map carrier", [16]byte{1}, Vec3{X: 4.5, Z: 8.5})
	second := engine.AddPlayer("second map carrier", [16]byte{2}, Vec3{X: -10.5, Z: 3.5})
	other := engine.AddPlayer("different map", [16]byte{3}, Vec3{X: 99, Z: 99})
	data, err := engine.CreateMap(0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	otherMap, err := engine.CreateMap(0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	firstStack, _ := inventory.FilledMapStack(data.ID)
	secondStack, _ := inventory.FilledMapStack(data.ID)
	otherStack, _ := inventory.FilledMapStack(otherMap.ID)
	first.Inventory.Slots[4] = firstStack
	second.Inventory.Offhand = secondStack
	other.Inventory.Slots[0] = otherStack
	markers := engine.MapPlayerMarkers(data.ID)
	if len(markers) != 2 {
		t.Fatalf("same-map carriers = %+v, want two", markers)
	}
	if markers[0].PlayerID != first.ID || markers[1].PlayerID != second.ID {
		t.Fatalf("map carrier order/IDs = %+v, want [%d %d]", markers, first.ID, second.ID)
	}
	if markers[0].X != first.Position.X || markers[0].Z != first.Position.Z || markers[1].Yaw != float64(second.Yaw) {
		t.Fatalf("map carrier positions = %+v", markers)
	}
}
