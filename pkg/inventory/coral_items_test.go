package inventory

import "testing"

func TestCoralPlantsAndFansCoverLiveAndDeadCreativeVariants(t *testing.T) {
	corals := [...]string{"tube_coral", "brain_coral", "bubble_coral", "fire_coral", "horn_coral"}
	for index, coral := range corals {
		ids := [...]int32{
			FirstLiveCoralPlant + int32(index), FirstDeadCoralPlant + int32(index),
			FirstLiveCoralFan + int32(index), FirstDeadCoralFan + int32(index),
		}
		names := [...]string{
			"minecraft:" + coral, "minecraft:dead_" + coral,
			"minecraft:" + coral + "_fan", "minecraft:dead_" + coral + "_fan",
		}
		for kind, id := range ids {
			definition, ok := ExtendedBlockByID(id)
			if !ok || definition.Name != names[kind] || definition.Category != CreativeNatural || !IsPlaceableBlock(id) {
				t.Errorf("coral item %d definition = %+v, found=%v, want %s", id, definition, ok, names[kind])
			}
			found := false
			for _, item := range CreativeCatalog(CreativeNatural) {
				if item.ID == id && creativeItemRegistryName(id) == names[kind] {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("coral item %s is absent from Natural catalog", names[kind])
			}
		}
		if !IsLiveCoralBlock(ids[0]) || DeadCoralBlockForLive(ids[0]) != ids[1] ||
			!IsLiveCoralBlock(ids[2]) || DeadCoralBlockForLive(ids[2]) != ids[3] {
			t.Errorf("live coral mappings are wrong for %s: plant=%d fan=%d", coral, ids[0], ids[2])
		}
	}
}
