package inventory

import "testing"

func TestSculkDevicesAreRegisteredAsPlaceableNaturalItems(t *testing.T) {
	devices := []struct {
		id   int32
		name string
	}{
		{ItemSculkCatalyst, "minecraft:sculk_catalyst"},
		{ItemSculkShrieker, "minecraft:sculk_shrieker"},
		{ItemSculkSensor, "minecraft:sculk_sensor"},
		{ItemCalibratedSculkSensor, "minecraft:calibrated_sculk_sensor"},
	}
	for _, device := range devices {
		t.Run(device.name, func(t *testing.T) {
			definition, ok := ExtendedBlockByID(device.id)
			if !ok || definition.Name != device.name || definition.Category != CreativeNatural {
				t.Fatalf("block definition = %+v, found=%v; want %s in Natural", definition, ok, device.name)
			}
			if !IsPlaceableBlock(device.id) || GetMaxStackSize(device.id) != 64 {
				t.Fatalf("%s is not a placeable stack of 64", device.name)
			}
			if got := ExtendedBlockItemTextureName(device.id); got != definition.TextureItem {
				t.Fatalf("item texture = %q, want %q", got, definition.TextureItem)
			}
			name, properties, encoded := BlockStateNBT(device.id)
			if !encoded || name != device.name || len(properties) != 0 {
				t.Fatalf("block state NBT = %q %v encoded=%v", name, properties, encoded)
			}
			decoded, ok := BlockStateFromNBT(name, properties)
			if !ok || decoded != device.id {
				t.Fatalf("block state decoded as %d/%v, want %d", decoded, ok, device.id)
			}
		})
	}
}
