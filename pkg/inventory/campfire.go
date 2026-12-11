package inventory

import "strconv"

const (
	ItemCampfire               int32 = 14507
	ItemSoulCampfire           int32 = 14508
	CampfireStateBase          int32 = 61000
	CampfireFireTextureID      int32 = 61040
	SoulCampfireFireTextureID  int32 = 61041
	CampfireUnlitTextureID     int32 = 61042
	SoulCampfireUnlitTextureID int32 = 61043
)

const (
	CampfireFacingNorth = iota
	CampfireFacingEast
	CampfireFacingSouth
	CampfireFacingWest
)

// Campfire state stores facing, lit, signal_fire, and waterlogged. Lit and
// waterlogged cannot both be true in vanilla, so that encoding is rejected.
func CampfireBlockState(itemID int32, facing int, lit, signalFire, waterlogged bool) int32 {
	if itemID != ItemCampfire && itemID != ItemSoulCampfire || facing < CampfireFacingNorth || facing > CampfireFacingWest || lit && waterlogged {
		return 0
	}
	bits := int32(facing * 8)
	if lit {
		bits |= 4
	}
	if signalFire {
		bits |= 2
	}
	if waterlogged {
		bits |= 1
	}
	base := CampfireStateBase
	if itemID == ItemSoulCampfire {
		base += 32
	}
	return base + bits
}

func CampfireStateProperties(state int32) (itemID int32, facing int, lit, signalFire, waterlogged, ok bool) {
	offset := state - CampfireStateBase
	if offset < 0 || offset >= 64 {
		return 0, 0, false, false, false, false
	}
	itemID = ItemCampfire
	if offset >= 32 {
		itemID = ItemSoulCampfire
		offset -= 32
	}
	facing = int(offset / 8)
	flags := offset % 8
	lit, signalFire, waterlogged = flags&4 != 0, flags&2 != 0, flags&1 != 0
	if lit && waterlogged {
		return 0, 0, false, false, false, false
	}
	return itemID, facing, lit, signalFire, waterlogged, true
}

func IsCampfireState(state int32) bool {
	_, _, _, _, _, ok := CampfireStateProperties(state)
	return ok
}

func CampfireBlockDefinition(itemID int32) (ExtendedBlockDefinition, bool) {
	name, log, icon := "minecraft:campfire", "campfire_log_lit", "campfire"
	if itemID == ItemSoulCampfire {
		name, log, icon = "minecraft:soul_campfire", "soul_campfire_log_lit", "soul_campfire"
	}
	if itemID != ItemCampfire && itemID != ItemSoulCampfire {
		return ExtendedBlockDefinition{}, false
	}
	extendedBlockDisplayNames[name] = map[string]string{"minecraft:campfire": "篝火", "minecraft:soul_campfire": "灵魂篝火"}[name]
	return ExtendedBlockDefinition{RuntimeID: itemID, Name: name, TextureTop: log, TextureBottom: log, TextureSide: log, TextureItem: icon, Category: CreativeFunctional, Hardness: 2, HarvestTool: ToolAxe, DropRuntimeID: itemID}, true
}

func CampfireStateNBT(state int32) (string, map[string]string, bool) {
	itemID, facing, lit, signalFire, waterlogged, ok := CampfireStateProperties(state)
	if !ok {
		return "", nil, false
	}
	name := "minecraft:campfire"
	if itemID == ItemSoulCampfire {
		name = "minecraft:soul_campfire"
	}
	facings := [...]string{"north", "east", "south", "west"}
	return name, map[string]string{"facing": facings[facing], "lit": strconv.FormatBool(lit), "signal_fire": strconv.FormatBool(signalFire), "waterlogged": strconv.FormatBool(waterlogged)}, true
}
