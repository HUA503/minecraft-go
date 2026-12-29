package inventory

import (
	"fmt"
	"strconv"
	"strings"
)

// BlockStateNBT returns the namespaced Java block ID and the properties that
// the local runtime ID can represent. Runtime IDs are project-local; callers
// must not use them as Java global block-state IDs.
func BlockStateNBT(state int32) (string, map[string]string, bool) {
	if itemID, facing, chestType, open, waterlogged, ok := CopperChestStateProperties(state); ok {
		name, exists := ItemRegistryName(itemID)
		if !exists {
			return "", nil, false
		}
		facingNames := [...]string{"north", "east", "south", "west"}
		typeNames := [...]string{"single", "left", "right"}
		return name, map[string]string{
			"facing": facingNames[facing], "type": typeNames[chestType],
			"open": strconv.FormatBool(open), "waterlogged": strconv.FormatBool(waterlogged),
		}, true
	}
	if facing, waterlogged, ok := EnderChestStateProperties(state); ok {
		return "minecraft:ender_chest", map[string]string{
			"facing":      [...]string{"north", "east", "south", "west"}[facing],
			"waterlogged": strconv.FormatBool(waterlogged),
		}, true
	}
	if itemID, pose, facing, waterlogged, ok := CopperGolemStatueStateProperties(state); ok {
		name, exists := ItemRegistryName(itemID)
		if !exists {
			return "", nil, false
		}
		return name, map[string]string{
			"facing":            [...]string{"north", "east", "south", "west"}[facing],
			"waterlogged":       strconv.FormatBool(waterlogged),
			"copper_golem_pose": [...]string{"standing", "sitting", "running", "star"}[pose],
		}, true
	}
	if itemID, wall, orientation, ok := SkullStateProperties(state); ok {
		return skullNBT(itemID, wall, orientation)
	}
	if _, ok := SkullDefinitionByItem(state); ok {
		return skullNBT(state, false, 0)
	}
	if facing, ominous, vaultState, ok := VaultStateProperties(state); ok {
		facingName, _ := VaultFacingName(facing)
		stateName, _ := VaultStateName(vaultState)
		return "minecraft:vault", map[string]string{
			"facing": facingName, "ominous": strconv.FormatBool(ominous), "vault_state": stateName,
		}, true
	}
	if state == ItemVault {
		return BlockStateNBT(VaultBlockState(VaultFacingNorth, false, VaultStateInactive))
	}
	if facing, triggered, ok := CrafterStateProperties(state); ok {
		return "minecraft:crafter", map[string]string{"facing": pistonFacingName(facing), "triggered": strconv.FormatBool(triggered)}, true
	}
	if state == ItemCrafter {
		return BlockStateNBT(CrafterBlockState(PistonFacingNorth, false))
	}
	if facing, triggered, ok := DispenserStateProperties(state); ok {
		return "minecraft:dispenser", map[string]string{"facing": pistonFacingName(facing), "triggered": strconv.FormatBool(triggered)}, true
	}
	if facing, powered, ok := ObserverStateProperties(state); ok {
		return "minecraft:observer", map[string]string{"facing": observerFacingName(facing), "powered": strconv.FormatBool(powered)}, true
	}
	if charges, ok := RespawnAnchorStateProperties(state); ok {
		return "minecraft:respawn_anchor", map[string]string{"charges": strconv.Itoa(charges)}, true
	}
	if itemID, facing, extended, ok := PistonStatePropertiesExtended(state); ok {
		name := "minecraft:piston"
		if itemID == ItemStickyPiston {
			name = "minecraft:sticky_piston"
		}
		return name, map[string]string{"extended": strconv.FormatBool(extended), "facing": pistonFacingName(facing)}, true
	}
	if facing, sticky, short, ok := PistonHeadStateProperties(state); ok {
		typeName := "normal"
		if sticky {
			typeName = "sticky"
		}
		return "minecraft:piston_head", map[string]string{"facing": pistonFacingName(facing), "short": strconv.FormatBool(short), "type": typeName}, true
	}
	if IsPistonItem(state) {
		return BlockStateNBT(PistonBlockState(state, PistonFacingNorth))
	}
	if facing, ok := LecternStateProperties(state); ok {
		return "minecraft:lectern", map[string]string{"facing": [...]string{"north", "east", "south", "west"}[facing]}, true
	}
	if state == ItemLectern {
		return "minecraft:lectern", map[string]string{"facing": "north"}, true
	}
	if kind, level, ok := CauldronStateProperties(state); ok {
		name := [...]string{"minecraft:water_cauldron", "minecraft:powder_snow_cauldron", "minecraft:lava_cauldron"}[kind]
		props := map[string]string{}
		if kind != CauldronLava {
			props["level"] = strconv.Itoa(level)
		}
		return name, props, true
	}
	if itemID, facing, ok := AnvilStateProperties(state); ok {
		name := [...]string{"minecraft:anvil", "minecraft:chipped_anvil", "minecraft:damaged_anvil"}[itemID-ItemAnvil]
		return name, map[string]string{"facing": [...]string{"north", "east", "south", "west"}[facing]}, true
	}
	if face, facing, ok := GrindstoneStateProperties(state); ok {
		faces := [...]string{"floor", "wall", "ceiling"}
		facings := [...]string{"north", "east", "south", "west"}
		return "minecraft:grindstone", map[string]string{"face": faces[face], "facing": facings[facing]}, true
	}
	if state == ItemGrindstone {
		return "minecraft:grindstone", map[string]string{"face": "floor", "facing": "north"}, true
	}
	if facing, ok := LoomStateProperties(state); ok {
		return "minecraft:loom", map[string]string{"facing": [...]string{"north", "east", "south", "west"}[facing]}, true
	}
	if state == ItemLoom {
		return "minecraft:loom", map[string]string{"facing": "north"}, true
	}
	if props, ok := daylightDetectorStateNBT(state); ok {
		return "minecraft:daylight_detector", props, true
	}
	if state == ItemDaylightDetector {
		return "minecraft:daylight_detector", map[string]string{"power": "0", "inverted": "false"}, true
	}
	if facing, chestType, waterlogged, ok := TrappedChestStateProperties(state); ok {
		facingNames := [...]string{"north", "east", "south", "west"}
		typeNames := [...]string{"single", "left", "right"}
		return "minecraft:trapped_chest", map[string]string{
			"facing": facingNames[facing], "type": typeNames[chestType], "waterlogged": strconv.FormatBool(waterlogged),
		}, true
	}
	if name, props, ok := ColoredBannerStateNBT(state); ok {
		return name, props, true
	}
	if properties, ok := ScaffoldingStateNBT(state); ok {
		return "minecraft:scaffolding", properties, true
	}
	if state == ItemScaffolding {
		return "minecraft:scaffolding", map[string]string{"distance": "0", "bottom": "true", "waterlogged": "false"}, true
	}
	if itemID, facing, powered, ok := WoodShelfStateProperties(state); ok {
		name, exists := ItemRegistryName(itemID)
		if !exists {
			return "", nil, false
		}
		return name, map[string]string{"facing": [...]string{"north", "east", "south", "west"}[facing], "powered": strconv.FormatBool(powered)}, true
	}
	if itemID, lit, powered, ok := CopperBulbStateProperties(state); ok {
		name, exists := ItemRegistryName(itemID)
		if exists {
			return name, map[string]string{"lit": strconv.FormatBool(lit), "powered": strconv.FormatBool(powered)}, true
		}
	}
	if facing, occupiedMask, ok := ChiseledBookshelfStateProperties(state); ok {
		props := map[string]string{"facing": [...]string{"north", "east", "south", "west"}[facing]}
		for slot := 0; slot < ChiseledBookshelfSlotCount; slot++ {
			props[fmt.Sprintf("slot_%d_occupied", slot)] = strconv.FormatBool(occupiedMask&uint8(1<<slot) != 0)
		}
		return "minecraft:chiseled_bookshelf", props, true
	}
	if state == ItemChiseledBookshelf {
		return "minecraft:chiseled_bookshelf", nil, true
	}
	if name, ok := PottedPlantRegistryName(state); ok {
		return name, nil, true
	}
	if state == RedstoneLampOff || state == ItemRedstoneLamp {
		return "minecraft:redstone_lamp", map[string]string{"lit": strconv.FormatBool(state == ItemRedstoneLamp)}, true
	}
	if state == 0 {
		return "minecraft:air", nil, true
	}
	if props, ok := TargetBlockStateNBT(state); ok {
		return "minecraft:target", props, true
	}
	if props, ok := ComparatorStateNBT(state); ok {
		return "minecraft:comparator", props, true
	}
	if props, ok := RepeaterStateNBT(state); ok {
		return "minecraft:repeater", props, true
	}
	if props, ok := RedstoneWireBlockStateNBT(state); ok {
		return "minecraft:redstone_wire", props, true
	}
	if name, props, ok := SignStateNBT(state); ok {
		return name, props, true
	}
	if facing, open, waterlogged, ok := BarrelWaterloggedStateProperties(state); ok {
		facingNames := [...]string{"down", "up", "north", "south", "west", "east"}
		return "minecraft:barrel", map[string]string{
			"facing":      facingNames[facing],
			"open":        strconv.FormatBool(open),
			"waterlogged": strconv.FormatBool(waterlogged),
		}, true
	}
	if facing, attachment, powered, ok := BellStateProperties(state); ok {
		facingNames := [...]string{"north", "east", "south", "west"}
		attachmentNames := [...]string{"floor", "ceiling", "single_wall", "double_wall"}
		return "minecraft:bell", map[string]string{
			"facing":     facingNames[facing],
			"attachment": attachmentNames[attachment],
			"powered":    strconv.FormatBool(powered),
		}, true
	}
	if name, props, ok := CampfireStateNBT(state); ok {
		return name, props, true
	}
	if level, ok := ComposterStateProperties(state); ok {
		return "minecraft:composter", map[string]string{"level": strconv.Itoa(level)}, true
	}
	if facing, enabled, ok := HopperStateProperties(state); ok {
		return "minecraft:hopper", map[string]string{"facing": hopperFacingName(facing), "enabled": strconv.FormatBool(enabled)}, true
	}
	if state == ItemHopper {
		return "minecraft:hopper", map[string]string{"facing": "down", "enabled": "true"}, true
	}
	if itemID, facing, lit, ok := FurnaceStateProperties(state); ok {
		name := "minecraft:furnace"
		if itemID == ItemSmoker {
			name = "minecraft:smoker"
		} else if itemID == ItemBlastFurnace {
			name = "minecraft:blast_furnace"
		}
		return name, map[string]string{
			"facing": [...]string{"north", "east", "south", "west"}[facing],
			"lit":    strconv.FormatBool(lit),
		}, true
	}
	if head, berries, ok := CaveVinesStateProperties(state); ok {
		name := "minecraft:cave_vines_plant"
		if head {
			name = "minecraft:cave_vines"
		}
		return name, map[string]string{"berries": strconv.FormatBool(berries)}, true
	}
	if itemID, facing, upper, waterlogged, ok := SmallDripleafStateProperties(state); ok {
		facingNames := [...]string{"north", "east", "south", "west"}
		half := "lower"
		if upper {
			half = "upper"
		}
		return "minecraft:small_dripleaf", map[string]string{
			"facing": facingNames[facing], "half": half, "waterlogged": strconv.FormatBool(waterlogged),
		}, itemID == ItemSmallDripleaf
	}
	if facing, waterlogged, ok := BigDripleafStemStateProperties(state); ok {
		facingNames := [...]string{"north", "east", "south", "west"}
		return "minecraft:big_dripleaf_stem", map[string]string{
			"facing": facingNames[facing], "waterlogged": strconv.FormatBool(waterlogged),
		}, true
	}
	if facing, tilt, waterlogged, ok := BigDripleafHeadStateProperties(state); ok {
		facingNames := [...]string{"north", "east", "south", "west"}
		tiltNames := [...]string{"none", "unstable", "partial", "full"}
		return "minecraft:big_dripleaf", map[string]string{
			"facing": facingNames[facing], "tilt": tiltNames[tilt], "waterlogged": strconv.FormatBool(waterlogged),
		}, true
	}
	if age, exists := ChorusFlowerAge(state); exists {
		return "minecraft:chorus_flower", map[string]string{"age": strconv.Itoa(age)}, true
	}
	if IsChorusPlant(state) {
		return "minecraft:chorus_plant", nil, true
	}
	if lava, level, ok := FluidStateProperties(state); ok {
		name := "minecraft:water"
		if lava {
			name = "minecraft:lava"
		}
		return name, map[string]string{"level": strconv.Itoa(level)}, true
	}
	itemID := BlockItemForState(state)
	name, ok := ItemRegistryName(itemID)
	if kind, _, exists := CropStateProperties(state); exists {
		name, ok = cropNameForKind(kind), true
	}
	if IsCocoaPod(state) {
		name, ok = "minecraft:cocoa", true
	}
	if IsSeaPickleBlock(state) {
		name, ok = "minecraft:sea_pickle", true
	}
	if IsTurtleEggBlock(state) {
		name, ok = "minecraft:turtle_egg", true
	}
	if _, exists := CakeStateProperties(state); exists {
		name, ok = "minecraft:cake", true
	}
	if IsPointedDripstone(state) {
		name, ok = "minecraft:pointed_dripstone", true
	}
	if IsSulfurSpike(state) {
		name, ok = "minecraft:sulfur_spike", true
	}
	if itemID, _, _, exists := BeeHiveStateProperties(state); exists {
		name, _ = ItemRegistryName(itemID)
		ok = true
	}
	if IsIcicle(state) {
		name, ok = "minecraft:icicle", true
	}
	if _, exists := IceCrystalStateProperties(state); exists {
		name, ok = "minecraft:ice_crystal", true
	}
	if _, exists := BrittleIceStateProperties(state); exists {
		name, ok = "minecraft:brittle_ice", true
	}
	if !ok {
		return "", nil, false
	}
	props := map[string]string{}
	put := func(key, value string) { props[key] = value }
	if item, head, exists := NetherVineItem(state); exists {
		name, _ = ItemRegistryName(item)
		put("age", map[bool]string{true: "0", false: "1"}[head])
	}
	boolString := func(value bool) string { return strconv.FormatBool(value) }
	horizontal := [...]string{"north", "east", "south", "west"}
	face := func(value int) string {
		if value >= 0 && value < len(horizontal) {
			return horizontal[value]
		}
		return "north"
	}

	if facing, exists := IceCrystalStateProperties(state); exists {
		put("facing", [...]string{"down", "up", "north", "south", "west", "east"}[facing])
	} else if age, exists := BrittleIceStateProperties(state); exists {
		put("age", strconv.Itoa(age))
	} else if _, facing, waterlogged, exists := AmethystBudStateProperties(state); exists {
		put("facing", [...]string{"down", "up", "north", "south", "west", "east"}[facing])
		put("waterlogged", boolString(waterlogged))
	} else if down, thickness, waterlogged, exists := PointedDripstoneStateProperties(state); exists {
		verticalDirection := "up"
		if down {
			verticalDirection = "down"
		}
		put("vertical_direction", verticalDirection)
		put("thickness", [...]string{"tip", "tip_merge", "frustum", "middle", "base"}[thickness])
		put("waterlogged", boolString(waterlogged))
	} else if down, thickness, waterlogged, exists := SulfurSpikeStateProperties(state); exists {
		verticalDirection := "up"
		if down {
			verticalDirection = "down"
		}
		put("vertical_direction", verticalDirection)
		put("thickness", [...]string{"tip", "tip_merge", "frustum", "middle", "base"}[thickness])
		put("waterlogged", boolString(waterlogged))
	} else if _, facing, honey, exists := BeeHiveStateProperties(state); exists {
		put("facing", horizontal[facing])
		put("honey_level", strconv.Itoa(honey))
	} else if down, thickness, attached, exists := IcicleStateProperties(state); exists {
		verticalDirection := "up"
		if down {
			verticalDirection = "down"
		}
		put("vertical_direction", verticalDirection)
		put("thickness", [...]string{"tip", "tip_merge", "frustum", "middle", "base"}[thickness])
		put("attached", boolString(attached))
	} else if item, hanging, waterlogged, exists := LanternStateProperties(state); exists && state != item {
		name, ok = ItemRegistryName(item)
		put("hanging", boolString(hanging))
		put("waterlogged", boolString(waterlogged))
	} else if count, waterlogged, exists := SeaPickleStateProperties(state); exists {
		put("pickles", strconv.Itoa(count))
		put("waterlogged", boolString(waterlogged))
	} else if eggs, hatch, exists := TurtleEggStateProperties(state); exists {
		put("eggs", strconv.Itoa(eggs))
		put("hatch", strconv.Itoa(hatch))
	} else if bites, exists := CakeStateProperties(state); exists {
		put("bites", strconv.Itoa(bites))
	} else if moisture, exists := FarmlandMoisture(state); exists {
		put("moisture", strconv.Itoa(moisture))
	} else if kind, age, exists := CropStateProperties(state); exists {
		put("age", strconv.Itoa(age))
		if kind == CropPitcher {
			put("half", "lower")
		}
	} else if facing, age, exists := CocoaPodStateProperties(state); exists {
		put("age", strconv.Itoa(age))
		put("facing", face(facing))
	} else if item, facing, age, exists := ShelfMushroomStateProperties(state); exists && state != item {
		put("age", strconv.Itoa(age))
		put("facing", face(facing))
	} else if item, facing, head, exists := BedStateProperties(state); exists && state != item {
		bedFacing := [...]string{"south", "west", "north", "east"}
		put("facing", bedFacing[facing])
		if head {
			put("part", "head")
		} else {
			put("part", "foot")
		}
		put("occupied", "false")
	} else if item, upper, exists := TallFlowerStateProperties(state); exists && state != item {
		if upper {
			put("half", "upper")
		} else {
			put("half", "lower")
		}
	} else if axis, exists := IronChainStateProperties(state); exists && state != ItemIronChain {
		put("axis", [...]string{"y", "x", "z"}[axis])
	} else if axis, exists := CopperChainStateProperties(state); exists && state != ItemCopperChain {
		put("axis", [...]string{"y", "x", "z"}[axis])
	} else if facing, exists := EndRodStateProperties(state); exists && state != ItemEndRod {
		put("facing", [...]string{"down", "up", "north", "south", "west", "east"}[facing])
	} else if facing, powered, waterlogged, exists := LightningRodStateProperties(state); exists {
		put("facing", [...]string{"down", "up", "north", "south", "west", "east"}[facing])
		put("powered", boolString(powered))
		put("waterlogged", boolString(waterlogged))
	} else if faces, waterlogged, exists := GlowLichenStateProperties(state); exists {
		put("down", boolString(faces&LichenFaceDown != 0))
		put("up", boolString(faces&LichenFaceUp != 0))
		put("north", boolString(faces&LichenFaceNorth != 0))
		put("south", boolString(faces&LichenFaceSouth != 0))
		put("west", boolString(faces&LichenFaceWest != 0))
		put("east", boolString(faces&LichenFaceEast != 0))
		put("waterlogged", boolString(waterlogged))
	} else if faces, waterlogged, exists := SculkVeinStateProperties(state); exists {
		put("down", boolString(faces&LichenFaceDown != 0))
		put("up", boolString(faces&LichenFaceUp != 0))
		put("north", boolString(faces&LichenFaceNorth != 0))
		put("south", boolString(faces&LichenFaceSouth != 0))
		put("west", boolString(faces&LichenFaceWest != 0))
		put("east", boolString(faces&LichenFaceEast != 0))
		put("waterlogged", boolString(waterlogged))
	} else if age, exists := ChorusFlowerAge(state); exists {
		put("age", strconv.Itoa(age))
	} else if canSummon, exists := SculkShriekerStateProperties(state); exists {
		put("can_summon", boolString(canSummon))
	} else if layers, exists := SnowLayerStateProperties(state); exists {
		put("layers", strconv.Itoa(layers))
	} else if faces, exists := VineStateProperties(state); exists {
		put("up", boolString(faces&VineFaceUp != 0))
		put("north", boolString(faces&VineFaceNorth != 0))
		put("south", boolString(faces&VineFaceSouth != 0))
		put("west", boolString(faces&VineFaceWest != 0))
		put("east", boolString(faces&VineFaceEast != 0))
	} else if item, facing, upsideDown, exists := StairStateProperties(state); exists && state != item {
		name, ok = ItemRegistryName(item)
		put("facing", face(int(facing)))
		if upsideDown {
			put("half", "top")
		} else {
			put("half", "bottom")
		}
		put("shape", "straight")
		put("waterlogged", "false")
	} else if slabItem, exists := SlabItemForBlockState(state); exists {
		name, ok = ItemRegistryName(slabItem)
		switch {
		case IsDoubleSlabState(state):
			put("type", "double")
		case isTopSlabState(state):
			put("type", "top")
		default:
			put("type", "bottom")
		}
		put("waterlogged", "false")
	} else if item, facing, open, inWall, exists := FenceGateStateProperties(state); exists && state != item {
		name, ok = ItemRegistryName(item)
		put("facing", face(facing))
		put("in_wall", boolString(inWall))
		put("open", boolString(open))
		put("powered", "false")
	} else if item, facing, open, hinge, upper, exists := WoodDoorStateProperties(state); exists && state != item {
		name, ok = ItemRegistryName(item)
		put("facing", face(facing))
		put("half", map[bool]string{true: "upper", false: "lower"}[upper])
		put("hinge", map[bool]string{true: "right", false: "left"}[hinge])
		put("open", boolString(open))
		put("powered", "false")
	} else if item, facing, open, top, exists := WoodTrapdoorStateProperties(state); exists && state != item {
		name, ok = ItemRegistryName(item)
		put("facing", face(facing))
		put("half", map[bool]string{true: "top", false: "bottom"}[top])
		put("open", boolString(open))
		put("powered", "false")
	} else if facing, open, top, exists := IronTrapdoorStateProperties(state); exists {
		put("facing", face(facing))
		put("half", map[bool]string{true: "top", false: "bottom"}[top])
		put("open", boolString(open))
		put("powered", "false")
	} else if item, facing, open, exists := ButtonStateProperties(state); exists {
		name, ok = ItemRegistryName(item)
		buttonFacing := [...]string{"north", "south", "north", "south", "west", "east"}
		buttonFace := [...]string{"ceiling", "floor", "wall", "wall", "wall", "wall"}
		put("facing", buttonFacing[facing])
		put("face", buttonFace[facing])
		put("powered", boolString(open))
	} else if face, facing, powered, exists := LeverStateProperties(state); exists {
		name, ok = ItemRegistryName(ItemLever)
		faceNames := [...]string{"floor", "wall", "ceiling"}
		facingNames := [...]string{"north", "east", "south", "west"}
		put("face", faceNames[face])
		put("facing", facingNames[facing])
		put("powered", boolString(powered))
	} else if item, powered, exists := PressurePlateStateProperties(state); exists {
		name, ok = ItemRegistryName(item)
		if controlDefinitionByID(weightedPressurePlateDefinitions, item) != nil {
			put("power", strconv.Itoa(PressurePlateSignalStrength(state)))
		} else {
			put("powered", boolString(powered))
		}
	} else if item, count, lit, exists := CandleStateProperties(state); exists && state != item {
		name, ok = ItemRegistryName(item)
		put("candles", strconv.Itoa(count))
		put("lit", boolString(lit))
	}
	if !ok {
		return "", nil, false
	}
	if len(props) == 0 {
		props = nil
	}
	return name, props, true
}

// BlockStateFromNBT maps supported Java block IDs and properties into local
// state IDs. Unsupported property combinations are rejected instead of
// silently turning a detailed block state into its default state.
func skullNBT(itemID int32, wall bool, orientation int) (string, map[string]string, bool) {
	definition, ok := SkullDefinitionByItem(itemID)
	if !ok {
		return "", nil, false
	}
	name := definition.Name
	if wall {
		name = strings.TrimSuffix(name, "_skull") + "_wall_skull"
		if strings.HasSuffix(definition.Name, "_head") {
			name = strings.TrimSuffix(definition.Name, "_head") + "_wall_head"
		}
		return name, map[string]string{"facing": [...]string{"north", "east", "south", "west"}[orientation]}, true
	}
	return name, map[string]string{"rotation": strconv.Itoa(orientation)}, true
}

func skullItemForBlockName(name string) (int32, bool) {
	for _, definition := range skullDefinitions {
		if name == definition.Name {
			return definition.ItemID, true
		}
		base := strings.TrimSuffix(definition.Name, "_skull")
		if strings.HasSuffix(definition.Name, "_head") {
			base = strings.TrimSuffix(definition.Name, "_head")
		}
		if name == base+"_wall_skull" || name == base+"_wall_head" {
			return definition.ItemID, true
		}
	}
	return 0, false
}

func BlockStateFromNBT(name string, props map[string]string) (int32, bool) {
	if item, exists := ModernCreativeItemByName(name); exists && IsCopperChestItem(item.RuntimeID) {
		if !onlyBlockStateProperties(props, "facing", "type", "open", "waterlogged") {
			return 0, false
		}
		facing, ok := map[string]int{"north": 0, "east": 1, "south": 2, "west": 3}[props["facing"]]
		chestType, typeOK := map[string]int{"single": CopperChestTypeSingle, "left": CopperChestTypeLeft, "right": CopperChestTypeRight}[props["type"]]
		open, openErr := strconv.ParseBool(props["open"])
		waterlogged, wetErr := strconv.ParseBool(props["waterlogged"])
		if !ok || !typeOK || openErr != nil || wetErr != nil {
			return 0, false
		}
		return CopperChestBlockState(item.RuntimeID, facing, chestType, open, waterlogged), true
	}
	if name == "minecraft:ender_chest" {
		if !onlyBlockStateProperties(props, "facing", "waterlogged") {
			return 0, false
		}
		facing, ok := map[string]int{"north": 0, "east": 1, "south": 2, "west": 3}[props["facing"]]
		waterlogged, err := strconv.ParseBool(props["waterlogged"])
		if !ok || err != nil {
			return 0, false
		}
		return EnderChestBlockState(facing, waterlogged), true
	}
	if definition, exists := ModernCreativeItemByName(name); exists {
		if _, statue := CopperGolemStatueDefinitionByItem(definition.RuntimeID); statue {
			if !onlyBlockStateProperties(props, "facing", "waterlogged", "copper_golem_pose") {
				return 0, false
			}
			facing, facingOK := map[string]int{"north": 0, "east": 1, "south": 2, "west": 3}[props["facing"]]
			waterlogged, waterErr := strconv.ParseBool(props["waterlogged"])
			pose, poseOK := map[string]CopperGolemPose{"standing": CopperGolemPoseStanding, "sitting": CopperGolemPoseSitting, "running": CopperGolemPoseRunning, "star": CopperGolemPoseStar}[props["copper_golem_pose"]]
			if !facingOK || waterErr != nil || !poseOK {
				return 0, false
			}
			return CopperGolemStatueBlockState(definition.RuntimeID, pose, facing, waterlogged), true
		}
	}
	if itemID, ok := skullItemForBlockName(name); ok {
		if strings.HasSuffix(name, "_wall_skull") || strings.HasSuffix(name, "_wall_head") {
			if !onlyBlockStateProperties(props, "facing") {
				return 0, false
			}
			facing, valid := map[string]int{"north": 0, "east": 1, "south": 2, "west": 3}[props["facing"]]
			if !valid {
				return 0, false
			}
			return SkullBlockState(itemID, true, facing), true
		}
		if !onlyBlockStateProperties(props, "rotation") {
			return 0, false
		}
		rotation, err := strconv.Atoi(props["rotation"])
		if err != nil || rotation < 0 || rotation > 15 {
			return 0, false
		}
		return SkullBlockState(itemID, false, rotation), true
	}
	if name == "minecraft:vault" {
		if !onlyBlockStateProperties(props, "facing", "ominous", "vault_state") {
			return 0, false
		}
		facing, facingOK := ParseVaultFacing(props["facing"])
		vaultState, stateOK := ParseVaultState(props["vault_state"])
		ominous, ominousErr := strconv.ParseBool(props["ominous"])
		if !facingOK || !stateOK || ominousErr != nil || props["ominous"] != "true" && props["ominous"] != "false" {
			return 0, false
		}
		return VaultBlockState(facing, ominous, vaultState), true
	}
	if name == "minecraft:crafter" {
		if !onlyBlockStateProperties(props, "facing", "triggered") {
			return 0, false
		}
		facing, ok := parsePistonFacing(props["facing"])
		if !ok {
			return 0, false
		}
		triggered := props["triggered"] == "true"
		if props["triggered"] != "true" && props["triggered"] != "false" {
			return 0, false
		}
		return CrafterBlockState(facing, triggered), true
	}
	if name == "minecraft:dispenser" {
		if !onlyBlockStateProperties(props, "facing", "triggered") {
			return 0, false
		}
		facing, ok := parsePistonFacing(props["facing"])
		if !ok {
			return 0, false
		}
		triggered := props["triggered"] == "true"
		if props["triggered"] != "true" && props["triggered"] != "false" {
			return 0, false
		}
		return DispenserBlockState(facing, triggered), true
	}
	if name == "minecraft:observer" {
		if !onlyBlockStateProperties(props, "facing", "powered") {
			return 0, false
		}
		facing, ok := parsePistonFacing(props["facing"])
		if !ok {
			return 0, false
		}
		powered := props["powered"] == "true"
		if props["powered"] != "true" && props["powered"] != "false" {
			return 0, false
		}
		return ObserverBlockState(facing, powered), true
	}
	if name == "minecraft:respawn_anchor" {
		if len(props) != 1 {
			return 0, false
		}
		charges, err := strconv.Atoi(props["charges"])
		if err != nil {
			return 0, false
		}
		state := RespawnAnchorBlockState(charges)
		return state, state != 0
	}
	if name == "minecraft:piston" || name == "minecraft:sticky_piston" {
		if !onlyBlockStateProperties(props, "extended", "facing") {
			return 0, false
		}
		extended := props["extended"] == "true"
		if value, exists := props["extended"]; exists && value != "true" && value != "false" {
			return 0, false
		}
		facing, ok := parsePistonFacing(props["facing"])
		if !ok {
			return 0, false
		}
		itemID := ItemPiston
		if name == "minecraft:sticky_piston" {
			itemID = ItemStickyPiston
		}
		return PistonBlockStateExtended(itemID, facing, extended), true
	}
	if name == "minecraft:piston_head" {
		if !onlyBlockStateProperties(props, "facing", "short", "type") {
			return 0, false
		}
		facing, ok := parsePistonFacing(props["facing"])
		if !ok {
			return 0, false
		}
		sticky := props["type"] == "sticky"
		if props["type"] != "sticky" && props["type"] != "normal" {
			return 0, false
		}
		short := props["short"] == "true"
		if props["short"] != "true" && props["short"] != "false" {
			return 0, false
		}
		return PistonHeadBlockState(facing, sticky, short), true
	}
	if name == "minecraft:lectern" {
		if !onlyBlockStateProperties(props, "facing") {
			return 0, false
		}
		facing, ok := parseHorizontalFacing(props["facing"])
		if !ok {
			return 0, false
		}
		return LecternBlockState(facing), true
	}
	kind := -1
	switch name {
	case "minecraft:water_cauldron":
		kind = CauldronWater
	case "minecraft:powder_snow_cauldron":
		kind = CauldronPowderSnow
	case "minecraft:lava_cauldron":
		kind = CauldronLava
	}
	if kind >= 0 {
		if kind == CauldronLava {
			if len(props) != 0 {
				return 0, false
			}
			return CauldronBlockState(kind, 0), true
		}
		level, err := strconv.Atoi(props["level"])
		if err != nil || len(props) != 1 || level < 1 || level > 3 {
			return 0, false
		}
		return CauldronBlockState(kind, level), true
	}
	if name == "minecraft:anvil" || name == "minecraft:chipped_anvil" || name == "minecraft:damaged_anvil" {
		if !onlyBlockStateProperties(props, "facing") {
			return 0, false
		}
		itemID := map[string]int32{"minecraft:anvil": ItemAnvil, "minecraft:chipped_anvil": ItemChippedAnvil, "minecraft:damaged_anvil": ItemDamagedAnvil}[name]
		facing := 0
		if value, exists := props["facing"]; exists {
			parsed, ok := parseHorizontalFacing(value)
			if !ok {
				return 0, false
			}
			facing = parsed
		}
		return AnvilBlockState(itemID, facing), true
	}
	if name == "minecraft:grindstone" {
		if !onlyBlockStateProperties(props, "face", "facing") {
			return 0, false
		}
		face := GrindstoneFaceFloor
		if value, exists := props["face"]; exists {
			switch value {
			case "floor":
			case "wall":
				face = GrindstoneFaceWall
			case "ceiling":
				face = GrindstoneFaceCeiling
			default:
				return 0, false
			}
		}
		facing := 0
		if value, exists := props["facing"]; exists {
			parsed, ok := parseHorizontalFacing(value)
			if !ok {
				return 0, false
			}
			facing = parsed
		}
		return GrindstoneBlockState(face, facing), true
	}
	if name == "minecraft:loom" {
		if !onlyBlockStateProperties(props, "facing") {
			return 0, false
		}
		facing := 0
		if value, exists := props["facing"]; exists {
			parsed, ok := parseHorizontalFacing(value)
			if !ok {
				return 0, false
			}
			facing = parsed
		}
		return LoomBlockState(facing), true
	}
	if name == "minecraft:daylight_detector" {
		if !onlyBlockStateProperties(props, "power", "inverted") {
			return 0, false
		}
		power := 0
		if value, exists := props["power"]; exists {
			parsed, err := strconv.Atoi(value)
			if err != nil || parsed < 0 || parsed > 15 {
				return 0, false
			}
			power = parsed
		}
		inverted := false
		if value, exists := props["inverted"]; exists {
			parsed, err := strconv.ParseBool(value)
			if err != nil {
				return 0, false
			}
			inverted = parsed
		}
		return DaylightDetectorBlockState(power, inverted), true
	}
	if name == "minecraft:trapped_chest" {
		if !onlyBlockStateProperties(props, "facing", "type", "waterlogged") {
			return 0, false
		}
		facing := 0
		if value, exists := props["facing"]; exists {
			parsed, ok := parseHorizontalFacing(value)
			if !ok {
				return 0, false
			}
			facing = parsed
		}
		chestType := TrappedChestTypeSingle
		if value, exists := props["type"]; exists {
			switch value {
			case "left":
				chestType = TrappedChestTypeLeft
			case "right":
				chestType = TrappedChestTypeRight
			case "single":
			default:
				return 0, false
			}
		}
		waterlogged := false
		if value, exists := props["waterlogged"]; exists {
			parsed, err := strconv.ParseBool(value)
			if err != nil {
				return 0, false
			}
			waterlogged = parsed
		}
		return TrappedChestBlockState(facing, chestType, waterlogged), true
	}
	if strings.HasSuffix(name, "_wall_banner") || strings.HasSuffix(name, "_banner") {
		if state, ok := ColoredBannerStateFromNBT(name, props); ok {
			return state, true
		}
		if strings.HasSuffix(name, "_wall_banner") || strings.Contains(name, "_banner") {
			return 0, false
		}
	}
	if name == "minecraft:scaffolding" {
		if len(props) == 0 {
			return ScaffoldingState(0, true, false), true
		}
		distance, distanceErr := strconv.Atoi(props["distance"])
		bottom, bottomErr := strconv.ParseBool(props["bottom"])
		waterlogged, waterloggedErr := strconv.ParseBool(props["waterlogged"])
		if distanceErr != nil || bottomErr != nil || waterloggedErr != nil || distance < 0 || distance > 7 || !onlyBlockStateProperties(props, "distance", "bottom", "waterlogged") {
			return 0, false
		}
		return ScaffoldingState(distance, bottom, waterlogged), true
	}
	if definition, ok := ExtendedBlockByName(name); ok && IsWoodShelfItem(definition.RuntimeID) {
		facing, facingOK := parseHorizontalFacing(props["facing"])
		powered, poweredOK := false, true
		if len(props) == 0 {
			facing, facingOK = WoodShelfFacingNorth, true
		} else if value, exists := props["powered"]; exists {
			parsed, err := strconv.ParseBool(value)
			powered, poweredOK = parsed, err == nil
		}
		if !facingOK || !poweredOK || !onlyBlockStateProperties(props, "facing", "powered") {
			return 0, false
		}
		return WoodShelfBlockState(definition.RuntimeID, facing, powered), true
	}
	if definition, ok := ExtendedBlockByName(name); ok && definition.RuntimeID >= FirstCopperBulbItem && definition.RuntimeID <= LastCopperBulbItem {
		lit, litOK := parseRequiredBool(props, "lit")
		powered, poweredOK := parseRequiredBool(props, "powered")
		if !litOK || !poweredOK || !onlyBlockStateProperties(props, "lit", "powered") {
			return 0, false
		}
		return CopperBulbBlockState(definition.RuntimeID, lit, powered), true
	}
	if name == "minecraft:chiseled_bookshelf" {
		if len(props) == 0 {
			return ItemChiseledBookshelf, true
		}
		facing := 0
		if text, exists := props["facing"]; exists {
			parsed, ok := parseHorizontalFacing(text)
			if !ok {
				return 0, false
			}
			facing = parsed
		}
		allowed := []string{"facing"}
		mask := uint8(0)
		for slot := 0; slot < ChiseledBookshelfSlotCount; slot++ {
			key := fmt.Sprintf("slot_%d_occupied", slot)
			allowed = append(allowed, key)
			if text, exists := props[key]; exists {
				occupied, err := strconv.ParseBool(text)
				if err != nil {
					return 0, false
				}
				if occupied {
					mask |= uint8(1 << slot)
				}
			}
		}
		if !onlyBlockStateProperties(props, allowed...) {
			return 0, false
		}
		return ChiseledBookshelfBlockState(facing, mask), true
	}
	if state, ok := PottedPlantStateFromRegistryName(name); ok && len(props) == 0 {
		return state, true
	}
	if name == "minecraft:redstone_lamp" {
		if len(props) == 0 {
			return RedstoneLampOff, true
		}
		lit, ok := parseRequiredBool(props, "lit")
		if !ok || !onlyBlockStateProperties(props, "lit") {
			return 0, false
		}
		if lit {
			return ItemRedstoneLamp, true
		}
		return RedstoneLampOff, true
	}
	if name == "minecraft:comparator" {
		facing, facingOK := parseHorizontalFacing(props["facing"])
		subtract := props["mode"] == "subtract"
		if props["mode"] != "compare" && !subtract {
			return 0, false
		}
		powered, valid := parseRequiredBool(props, "powered")
		if !facingOK || !valid || !onlyBlockStateProperties(props, "facing", "mode", "powered") {
			return 0, false
		}
		// The analog level is retained by the local palette runtime ID.
		// Plain palettes only specify the binary flag. Recompute on tick.
		return ComparatorBlockState(facing, subtract, powered, 0), true
	}
	if name == "minecraft:target" {
		power, err := strconv.Atoi(props["power"])
		if err != nil || power < 0 || power > 15 || !onlyBlockStateProperties(props, "power") {
			return 0, false
		}
		return TargetBlockState(power), true
	}
	if name == "minecraft:repeater" {
		facing, facingOK := parseHorizontalFacing(props["facing"])
		delay, delayErr := strconv.Atoi(props["delay"])
		locked, lockErr := strconv.ParseBool(props["locked"])
		powered, powerErr := strconv.ParseBool(props["powered"])
		if !facingOK || delayErr != nil || lockErr != nil || powerErr != nil || delay < 1 || delay > 4 ||
			!onlyBlockStateProperties(props, "facing", "delay", "locked", "powered") {
			return 0, false
		}
		return RepeaterBlockState(facing, delay, locked, powered), true
	}
	if name == "minecraft:redstone_wire" {
		power, err := strconv.Atoi(props["power"])
		if err != nil || power < 0 || power > 15 {
			return 0, false
		}
		connections := [4]int{}
		connectionNames := map[string]int{"none": RedstoneWireConnectionNone, "side": RedstoneWireConnectionSide, "up": RedstoneWireConnectionUp}
		for direction, key := range [...]string{"north", "east", "south", "west"} {
			connection, ok := connectionNames[props[key]]
			if !ok {
				return 0, false
			}
			connections[direction] = connection
		}
		if !onlyBlockStateProperties(props, "north", "east", "south", "west", "power") {
			return 0, false
		}
		return RedstoneWireBlockState(power, connections), true
	}
	if strings.HasSuffix(name, "_wall_hanging_sign") {
		return SignStateFromNBT(name, props)
	}
	if item, ok := ModernCreativeItemByName(name); ok && (IsWoodSignItem(item.RuntimeID) || IsWoodHangingSignItem(item.RuntimeID)) {
		return SignStateFromNBT(name, props)
	}
	if name == "minecraft:barrel" {
		facingNames := map[string]BarrelFacing{
			"down": BarrelFacingDown, "up": BarrelFacingUp, "north": BarrelFacingNorth,
			"south": BarrelFacingSouth, "west": BarrelFacingWest, "east": BarrelFacingEast,
		}
		facing := BarrelFacingUp
		if value, exists := props["facing"]; exists {
			parsed, ok := facingNames[value]
			if !ok {
				return 0, false
			}
			facing = parsed
		}
		open := false
		if value, exists := props["open"]; exists {
			parsed, err := strconv.ParseBool(value)
			if err != nil {
				return 0, false
			}
			open = parsed
		}
		waterlogged := false
		if value, exists := props["waterlogged"]; exists {
			parsed, err := strconv.ParseBool(value)
			if err != nil {
				return 0, false
			}
			waterlogged = parsed
		}
		return BarrelBlockState(facing, open, waterlogged), onlyBlockStateProperties(props, "facing", "open", "waterlogged")
	}
	if name == "minecraft:bell" {
		facing, facingOK := parseHorizontalFacing(props["facing"])
		attachmentNames := map[string]BellAttachment{
			"floor": BellAttachmentFloor, "ceiling": BellAttachmentCeiling,
			"single_wall": BellAttachmentSingleWall, "double_wall": BellAttachmentDoubleWall,
		}
		attachment, attachmentOK := attachmentNames[props["attachment"]]
		powered, poweredOK := parseRequiredBool(props, "powered")
		if !facingOK || !attachmentOK || !poweredOK || !onlyBlockStateProperties(props, "facing", "attachment", "powered") {
			return 0, false
		}
		return BellBlockState(BellFacing(facing), attachment, powered), true
	}
	if name == "minecraft:campfire" || name == "minecraft:soul_campfire" {
		facing, facingOK := parseHorizontalFacing(props["facing"])
		lit, litOK := parseRequiredBool(props, "lit")
		signal, signalOK := parseRequiredBool(props, "signal_fire")
		waterlogged, waterOK := parseRequiredBool(props, "waterlogged")
		if !facingOK || !litOK || !signalOK || !waterOK || !onlyBlockStateProperties(props, "facing", "lit", "signal_fire", "waterlogged") {
			return 0, false
		}
		itemID := ItemCampfire
		if name == "minecraft:soul_campfire" {
			itemID = ItemSoulCampfire
		}
		state := CampfireBlockState(itemID, facing, lit, signal, waterlogged)
		return state, state != 0
	}
	if name == "minecraft:composter" {
		level := 0
		if value, exists := props["level"]; exists {
			parsed, ok := ParseComposterLevel(value)
			if !ok {
				return 0, false
			}
			level = parsed
		}
		if !onlyBlockStateProperties(props, "level") {
			return 0, false
		}
		return ComposterBlockState(level), true
	}
	if name == "minecraft:hopper" {
		facing, facingOK := parseHopperFacing(props["facing"])
		enabled, enabledOK := parseRequiredBool(props, "enabled")
		if !facingOK || !enabledOK || !onlyBlockStateProperties(props, "facing", "enabled") {
			return 0, false
		}
		return HopperBlockState(facing, enabled), true
	}
	if name == "minecraft:furnace" || name == "minecraft:smoker" || name == "minecraft:blast_furnace" {
		itemID := ItemFurnace
		if name == "minecraft:smoker" {
			itemID = ItemSmoker
		} else if name == "minecraft:blast_furnace" {
			itemID = ItemBlastFurnace
		}
		facing := 0
		if value, exists := props["facing"]; exists {
			parsed, ok := parseHorizontalFacing(value)
			if !ok {
				return 0, false
			}
			facing = parsed
		}
		lit := false
		if value, exists := props["lit"]; exists {
			parsed, err := strconv.ParseBool(value)
			if err != nil {
				return 0, false
			}
			lit = parsed
		}
		if !onlyBlockStateProperties(props, "facing", "lit") {
			return 0, false
		}
		return FurnaceBlockState(itemID, facing, lit), true
	}
	if name == "minecraft:cave_vines" || name == "minecraft:cave_vines_plant" {
		berries, ok := parseRequiredBool(props, "berries")
		if !ok || !onlyBlockStateProperties(props, "berries") {
			return 0, false
		}
		return CaveVinesState(name == "minecraft:cave_vines", berries), true
	}
	if name == "minecraft:big_dripleaf_stem" {
		facing, facingOK := parseHorizontalFacing(props["facing"])
		waterlogged, waterOK := parseRequiredBool(props, "waterlogged")
		if !facingOK || !waterOK || !onlyBlockStateProperties(props, "facing", "waterlogged") {
			return 0, false
		}
		return BigDripleafStemBlockState(facing, waterlogged), true
	}
	if name == "minecraft:big_dripleaf" {
		facing, facingOK := parseHorizontalFacing(props["facing"])
		tilts := map[string]int{"none": BigDripleafTiltNone, "unstable": BigDripleafTiltUnstable, "partial": BigDripleafTiltPartial, "full": BigDripleafTiltFull}
		tilt, tiltOK := tilts[props["tilt"]]
		waterlogged, waterOK := parseRequiredBool(props, "waterlogged")
		if !facingOK || !tiltOK || !waterOK || !onlyBlockStateProperties(props, "facing", "tilt", "waterlogged") {
			return 0, false
		}
		return BigDripleafHeadBlockState(facing, tilt, waterlogged), true
	}
	if name == "minecraft:small_dripleaf" {
		facingNames := map[string]int{"north": 0, "east": 1, "south": 2, "west": 3}
		facing, facingOK := facingNames[props["facing"]]
		half := props["half"]
		upper := half == "upper"
		waterText, waterExists := props["waterlogged"]
		waterlogged, waterErr := strconv.ParseBool(waterText)
		waterOK := waterExists && waterErr == nil
		if !facingOK || !waterOK || (half != "lower" && half != "upper") || !onlyBlockStateProperties(props, "facing", "half", "waterlogged") {
			return 0, false
		}
		return SmallDripleafBlockState(facing, upper, waterlogged), true
	}
	if name == "minecraft:cake" {
		bites := 0
		if value, exists := props["bites"]; exists {
			parsed, err := strconv.Atoi(value)
			if err != nil {
				return 0, false
			}
			bites = parsed
		}
		if bites < 0 || bites > 6 || !onlyBlockStateProperties(props, "bites") {
			return 0, false
		}
		return CakeBlockState(bites), true
	}
	if name == "minecraft:sculk_shrieker" {
		value := false
		if text, exists := props["can_summon"]; exists {
			parsed, ok := parseSculkShriekerCanSummon(text)
			if !ok || !onlyBlockStateProperties(props, "can_summon") {
				return 0, false
			}
			value = parsed
		} else if len(props) != 0 {
			return 0, false
		}
		return SculkShriekerBlockState(value), true
	}
	if name == "minecraft:water" || name == "minecraft:lava" {
		level := 0
		if text, exists := props["level"]; exists {
			parsed, err := strconv.Atoi(text)
			if err != nil {
				return 0, false
			}
			level = parsed
		}
		if level < 0 || level > 15 || !onlyBlockStateProperties(props, "level") {
			return 0, false
		}
		return FluidBlockState(name == "minecraft:lava", level), true
	}
	if name == "minecraft:cocoa" {
		facingNames := map[string]int{"north": 0, "east": 1, "south": 2, "west": 3}
		facing, facingOK := facingNames[props["facing"]]
		age, err := strconv.Atoi(props["age"])
		return CocoaPodBlockState(facing, age), facingOK && err == nil && age >= 0 && age <= 2 && onlyBlockStateProperties(props, "age", "facing")
	}
	if name == "minecraft:brittle_ice" {
		age := 0
		if value, exists := props["age"]; exists {
			parsed, err := strconv.Atoi(value)
			if err != nil {
				return 0, false
			}
			age = parsed
		}
		if age < 0 || age > BrittleIceMaxAge || !onlyBlockStateProperties(props, "age") {
			return 0, false
		}
		return BrittleIceBlockState(age), true
	}
	if kind, recognized := cropKindForName(name); recognized {
		ageText, exists := props["age"]
		age := 0
		if exists {
			parsed, err := strconv.Atoi(ageText)
			if err != nil {
				return 0, false
			}
			age = parsed
		}
		if !onlyBlockStateProperties(props, "age", "half") || age < 0 || age > CropMaxAge(kind) ||
			(kind == CropPitcher && props["half"] != "" && props["half"] != "lower") {
			return 0, false
		}
		return CropBlockState(kind, age), true
	}
	itemID, ok := ItemIDByRegistryName(name)
	if !ok {
		return 0, false
	}
	if IsNetherVineItem(itemID) {
		age, ageOK := 0, true
		if value, exists := props["age"]; exists {
			parsed, err := strconv.Atoi(value)
			age = parsed
			ageOK = err == nil
		}
		if !onlyBlockStateProperties(props, "age") || !ageOK || age < 0 || age > 25 {
			return 0, false
		}
		return NetherVineState(itemID, age == 0), true
	}
	get := func(key, fallback string) string {
		if value, exists := props[key]; exists {
			return value
		}
		return fallback
	}
	parseInt := func(key string, fallback int) (int, bool) {
		value, exists := props[key]
		if !exists {
			return fallback, true
		}
		parsed, err := strconv.Atoi(value)
		return parsed, err == nil
	}
	parseBool := func(key string) (bool, bool) {
		value, exists := props[key]
		if !exists {
			return false, true
		}
		parsed, err := strconv.ParseBool(value)
		return parsed, err == nil
	}
	parseFacing := func(fallback int) (int, bool) {
		values := map[string]int{"north": 0, "east": 1, "south": 2, "west": 3}
		value, exists := values[get("facing", [...]string{"north", "east", "south", "west"}[fallback])]
		return value, exists
	}
	stateProps := func(allowed ...string) bool {
		for key := range props {
			found := false
			for _, valid := range allowed {
				if key == valid {
					found = true
					break
				}
			}
			if !found {
				return false
			}
		}
		return true
	}
	if name == "minecraft:air" {
		return 0, len(props) == 0
	}
	if itemID == ItemPointedDripstone {
		directions := map[string]bool{"up": false, "down": true}
		down, directionOK := directions[get("vertical_direction", "up")]
		thicknesses := map[string]PointedDripstoneThickness{"tip": DripstoneTip, "tip_merge": DripstoneTipMerge, "frustum": DripstoneFrustum, "middle": DripstoneMiddle, "base": DripstoneBase}
		thickness, thicknessOK := thicknesses[get("thickness", "tip")]
		waterlogged, wetOK := parseBool("waterlogged")
		return PointedDripstoneBlockState(down, thickness, waterlogged), directionOK && thicknessOK && wetOK && stateProps("vertical_direction", "thickness", "waterlogged")
	}
	if itemID == ItemSulfurSpike {
		directions := map[string]bool{"up": false, "down": true}
		down, directionOK := directions[get("vertical_direction", "up")]
		thicknesses := map[string]PointedDripstoneThickness{"tip": DripstoneTip, "tip_merge": DripstoneTipMerge, "frustum": DripstoneFrustum, "middle": DripstoneMiddle, "base": DripstoneBase}
		thickness, thicknessOK := thicknesses[get("thickness", "tip")]
		waterlogged, wetOK := parseBool("waterlogged")
		return SulfurSpikeBlockState(down, thickness, waterlogged), directionOK && thicknessOK && wetOK && stateProps("vertical_direction", "thickness", "waterlogged")
	}
	if itemID == ItemIcicle {
		directions := map[string]bool{"up": false, "down": true}
		down, directionOK := directions[get("vertical_direction", "up")]
		thicknesses := map[string]PointedDripstoneThickness{"tip": DripstoneTip, "tip_merge": DripstoneTipMerge, "frustum": DripstoneFrustum, "middle": DripstoneMiddle, "base": DripstoneBase}
		thickness, thicknessOK := thicknesses[get("thickness", "tip")]
		attached, attachedOK := parseBool("attached")
		return IcicleBlockState(down, thickness, attached), directionOK && thicknessOK && attachedOK && stateProps("vertical_direction", "thickness", "attached")
	}
	if itemID == ItemBeeNest || itemID == ItemBeehive {
		facing, facingOK := parseFacing(0)
		honey, err := strconv.Atoi(get("honey_level", "0"))
		if err != nil || honey < 0 || honey > 5 || !stateProps("facing", "honey_level") {
			return 0, false
		}
		return BeeHiveBlockState(itemID, facing, honey), facingOK
	}
	if itemID == ItemIceCrystal {
		facingNames := map[string]AmethystBudFacing{
			"down": AmethystBudDown, "up": AmethystBudUp, "north": AmethystBudNorth,
			"south": AmethystBudSouth, "west": AmethystBudWest, "east": AmethystBudEast,
		}
		facing, facingOK := facingNames[get("facing", "up")]
		return IceCrystalBlockState(facing), facingOK && stateProps("facing")
	}
	if IsAmethystBudItem(itemID) {
		facingNames := map[string]AmethystBudFacing{
			"down": AmethystBudDown, "up": AmethystBudUp, "north": AmethystBudNorth,
			"south": AmethystBudSouth, "west": AmethystBudWest, "east": AmethystBudEast,
		}
		facing, facingOK := facingNames[get("facing", "up")]
		waterlogged, wetOK := parseBool("waterlogged")
		return AmethystBudBlockState(itemID, facing, waterlogged), facingOK && wetOK && stateProps("facing", "waterlogged")
	}
	if itemID >= ItemLantern && itemID <= ItemCopperLantern {
		hanging, hangingOK := parseBool("hanging")
		waterlogged, waterloggedOK := parseBool("waterlogged")
		return LanternBlockState(itemID, hanging, waterlogged), hangingOK && waterloggedOK && stateProps("hanging", "waterlogged")
	}
	if itemID == ItemCopperChain {
		axisNames := map[string]int{"y": 0, "x": 1, "z": 2}
		axis, valid := axisNames[get("axis", "y")]
		state, axisValid := CopperChainBlockState(axis)
		return state, valid && axisValid && stateProps("axis")
	}
	if itemID == ItemEndRod {
		facingNames := map[string]int{"down": 0, "up": 1, "north": 2, "south": 3, "west": 4, "east": 5}
		facing, valid := facingNames[get("facing", "up")]
		state, facingValid := EndRodBlockState(facing)
		return state, valid && facingValid && stateProps("facing")
	}
	if itemID == ItemLightningRod {
		facingNames := map[string]int{"down": 0, "up": 1, "north": 2, "south": 3, "west": 4, "east": 5}
		facing, facingOK := facingNames[get("facing", "up")]
		powered, poweredOK := parseBool("powered")
		waterlogged, waterOK := parseBool("waterlogged")
		state, stateOK := LightningRodBlockState(facing, powered, waterlogged)
		return state, facingOK && poweredOK && waterOK && stateOK && stateProps("facing", "powered", "waterlogged")
	}
	if itemID == ItemGlowLichen {
		faces := uint8(0)
		properties := []struct {
			name string
			bit  uint8
		}{{"down", LichenFaceDown}, {"up", LichenFaceUp}, {"north", LichenFaceNorth}, {"south", LichenFaceSouth}, {"west", LichenFaceWest}, {"east", LichenFaceEast}}
		valid := stateProps("down", "up", "north", "south", "west", "east", "waterlogged")
		for _, property := range properties {
			value, valueOK := parseBool(property.name)
			valid = valid && valueOK
			if value {
				faces |= property.bit
			}
		}
		waterlogged, wetOK := parseBool("waterlogged")
		return GlowLichenBlockState(faces, waterlogged), valid && wetOK && faces != 0
	}
	if itemID == ItemSculkVein {
		faces := uint8(0)
		properties := []struct {
			name string
			bit  uint8
		}{{"down", LichenFaceDown}, {"up", LichenFaceUp}, {"north", LichenFaceNorth}, {"south", LichenFaceSouth}, {"west", LichenFaceWest}, {"east", LichenFaceEast}}
		valid := stateProps("down", "up", "north", "south", "west", "east", "waterlogged")
		for _, property := range properties {
			value, valueOK := parseBool(property.name)
			valid = valid && valueOK
			if value {
				faces |= property.bit
			}
		}
		waterlogged, wetOK := parseBool("waterlogged")
		return SculkVeinBlockState(faces, waterlogged), valid && wetOK && faces != 0
	}
	if itemID == ItemSnowLayer {
		layers, valid := parseInt("layers", 1)
		return SnowLayerBlockState(layers), valid && layers >= 1 && layers <= 8 && stateProps("layers")
	}
	if itemID == ItemVines {
		faces := uint8(0)
		properties := []struct {
			name string
			bit  uint8
		}{{"north", VineFaceNorth}, {"south", VineFaceSouth}, {"west", VineFaceWest}, {"east", VineFaceEast}, {"up", VineFaceUp}}
		valid := stateProps("north", "south", "west", "east", "up")
		for _, property := range properties {
			value, valueOK := parseBool(property.name)
			valid = valid && valueOK
			if value {
				faces |= property.bit
			}
		}
		return VineBlockState(faces), valid && faces != 0
	}

	if itemID == 60 && name == "minecraft:farmland" {
		moisture, valid := parseInt("moisture", 0)
		return FarmlandBlockState(moisture), valid && stateProps("moisture") && moisture >= 0 && moisture <= 7
	}
	if itemID == ItemSeaPickle {
		count, countOK := parseInt("pickles", 1)
		waterlogged, wetOK := parseBool("waterlogged")
		return SeaPickleBlockState(count, waterlogged), countOK && wetOK && count >= 1 && count <= 4 && stateProps("pickles", "waterlogged")
	}
	if itemID == ItemTurtleEgg {
		eggs, eggsOK := parseInt("eggs", 1)
		hatch, hatchOK := parseInt("hatch", 0)
		return TurtleEggBlockState(eggs, hatch), eggsOK && hatchOK && eggs >= 1 && eggs <= 4 && hatch >= 0 && hatch <= 2 && stateProps("eggs", "hatch")
	}
	if IsShelfMushroom(itemID) {
		faceNames := map[string]int{"north": 0, "east": 1, "south": 2, "west": 3}
		faceValue, faceOK := faceNames[get("facing", "north")]
		ageValue, ageOK := parseInt("age", 0)
		return ShelfMushroomBlockState(faceValue, ageValue), faceOK && ageOK && stateProps("facing", "age") && ageValue >= 0 && ageValue <= 1
	}
	if IsBedItem(itemID) {
		faceNames := map[string]int{"south": 0, "west": 1, "north": 2, "east": 3}
		faceValue, faceOK := faceNames[get("facing", "south")]
		part := get("part", "foot")
		return BedBlockState(itemID, faceValue, part == "head"), faceOK && (part == "head" || part == "foot") && stateProps("facing", "part", "occupied") && get("occupied", "false") == "false"
	}
	if stairID, valid := parseStairState(itemID, props); valid {
		return stairID, true
	}
	if slabID, valid := parseSlabState(itemID, props); valid {
		return slabID, true
	}
	if IsWoodFenceGateItem(itemID) {
		facing, facingOK := parseFacing(0)
		open, openOK := parseBool("open")
		inWall, wallOK := parseBool("in_wall")
		return FenceGateBlockState(itemID, facing, open, inWall), facingOK && openOK && wallOK && stateProps("facing", "open", "in_wall", "powered") && get("powered", "false") == "false"
	}
	if IsWoodDoorItem(itemID) {
		facing, facingOK := parseFacing(0)
		open, openOK := parseBool("open")
		hinge := get("hinge", "left")
		half := get("half", "lower")
		return WoodDoorBlockState(itemID, facing, open, hinge == "right", half == "upper"), facingOK && openOK && (hinge == "left" || hinge == "right") && (half == "lower" || half == "upper") && stateProps("facing", "open", "hinge", "half", "powered") && get("powered", "false") == "false"
	}
	if IsWoodTrapdoorItem(itemID) {
		facing, facingOK := parseFacing(0)
		open, openOK := parseBool("open")
		half := get("half", "bottom")
		return WoodTrapdoorBlockState(itemID, facing, open, half == "top"), facingOK && openOK && (half == "bottom" || half == "top") && stateProps("facing", "open", "half", "powered") && get("powered", "false") == "false"
	}
	if itemID == ItemIronTrapdoor {
		facing, facingOK := parseFacing(0)
		open, openOK := parseBool("open")
		half := get("half", "bottom")
		return IronTrapdoorBlockState(facing, open, half == "top"), facingOK && openOK && (half == "bottom" || half == "top") && stateProps("facing", "open", "half", "powered") && get("powered", "false") == "false"
	}
	if IsButtonItem(itemID) {
		faceValue := get("face", "wall")
		facingName := get("facing", "north")
		facing := -1
		switch faceValue {
		case "floor":
			facing = 1
		case "ceiling":
			facing = 0
		case "wall":
			facing = map[string]int{"north": 2, "south": 3, "west": 4, "east": 5}[facingName]
		}
		powered, poweredOK := parseBool("powered")
		orientationOK := faceValue == "wall" ||
			(faceValue == "ceiling" && facingName == "north") ||
			(faceValue == "floor" && facingName == "south")
		return ButtonBlockState(itemID, facing, powered), facing >= 0 && poweredOK && orientationOK && (faceValue == "floor" || faceValue == "ceiling" || faceValue == "wall") && stateProps("face", "facing", "powered")
	}
	if itemID == ItemLever {
		faceValue := get("face", "wall")
		face := -1
		switch faceValue {
		case "floor":
			face = LeverFaceFloor
		case "wall":
			face = LeverFaceWall
		case "ceiling":
			face = LeverFaceCeiling
		}
		facingNames := map[string]int{"north": 0, "east": 1, "south": 2, "west": 3}
		facing, facingOK := facingNames[get("facing", "north")]
		powered, poweredOK := parseBool("powered")
		return LeverBlockState(face, facing, powered), face >= 0 && facingOK && poweredOK && stateProps("face", "facing", "powered")
	}
	if IsPressurePlateItem(itemID) {
		if controlDefinitionByID(weightedPressurePlateDefinitions, itemID) != nil {
			power, valid := parseInt("power", 0)
			return WeightedPressurePlateBlockState(itemID, power), valid && power >= 0 && power <= 15 && stateProps("power")
		}
		powered, valid := parseBool("powered")
		return PressurePlateBlockState(itemID, powered), valid && stateProps("powered")
	}
	if IsCandleItem(itemID) {
		candles, countOK := parseInt("candles", 1)
		lit, litOK := parseBool("lit")
		return CandleBlockState(itemID, candles, lit), countOK && litOK && candles >= 1 && candles <= 4 && stateProps("candles", "lit")
	}
	if itemID == ItemIronChain {
		axis := map[string]int{"y": 0, "x": 1, "z": 2}[get("axis", "y")]
		state, valid := IronChainBlockState(axis)
		return state, valid && stateProps("axis")
	}
	if IsTallFlowerItem(itemID) {
		half := get("half", "lower")
		state, valid := TallFlowerBlockState(itemID, half == "upper")
		return state, valid && (half == "lower" || half == "upper") && stateProps("half")
	}
	return itemID, len(props) == 0
}

func parseHorizontalFacing(value string) (int, bool) {
	switch value {
	case "north":
		return 0, true
	case "east":
		return 1, true
	case "south":
		return 2, true
	case "west":
		return 3, true
	default:
		return 0, false
	}
}

func parseRequiredBool(properties map[string]string, key string) (bool, bool) {
	value, exists := properties[key]
	if !exists {
		return false, false
	}
	parsed, err := strconv.ParseBool(value)
	return parsed, err == nil
}

func onlyBlockStateProperties(properties map[string]string, allowed ...string) bool {
	for key := range properties {
		found := false
		for _, candidate := range allowed {
			if key == candidate {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func parseStairState(itemID int32, props map[string]string) (int32, bool) {
	if _, ok := StairItemForBlockState(itemID); !ok {
		return 0, false
	}
	facingNames := map[string]StairFacing{"north": 0, "east": 1, "south": 2, "west": 3}
	facing, ok := facingNames[props["facing"]]
	if !ok && len(props) == 0 {
		facing, ok = StairFacing(0), true
	}
	half := props["half"]
	if half == "" {
		half = "bottom"
	}
	if _, exists := props["shape"]; exists && props["shape"] != "straight" {
		return 0, false
	}
	if _, exists := props["waterlogged"]; exists && props["waterlogged"] != "false" {
		return 0, false
	}
	for key := range props {
		if key != "facing" && key != "half" && key != "shape" && key != "waterlogged" {
			return 0, false
		}
	}
	if half != "top" && half != "bottom" {
		return 0, false
	}
	return StairBlockState(itemID, facing, half == "top")
}

func parseSlabState(itemID int32, props map[string]string) (int32, bool) {
	if _, ok := SlabItemForBlockState(itemID); !ok {
		return 0, false
	}
	typeName := props["type"]
	if typeName == "" && len(props) == 0 {
		typeName = "bottom"
	}
	if _, exists := props["waterlogged"]; exists && props["waterlogged"] != "false" {
		return 0, false
	}
	for key := range props {
		if key != "type" && key != "waterlogged" {
			return 0, false
		}
	}
	switch typeName {
	case "bottom":
		return SlabPlacementState(itemID, 1, 0)
	case "top":
		return SlabPlacementState(itemID, -1, 1)
	case "double":
		switch {
		case itemID == ItemStoneSlab:
			return BlockStoneSlabDouble, true
		case itemID == ItemOakSlab:
			return BlockOakSlabDouble, true
		case itemID >= FirstWoodSlabItem && itemID <= LastWoodSlabItem:
			return FirstWoodSlabDouble + itemID - FirstWoodSlabItem, true
		case itemID >= FirstColorSlabItem && itemID <= LastColorSlabItem:
			return FirstColorSlabDouble + itemID - FirstColorSlabItem, true
		case itemID >= FirstMasonrySlabItem && itemID < FirstMasonrySlabItem+int32(len(masonrySlabDefinitions)):
			return FirstMasonrySlabDouble + itemID - FirstMasonrySlabItem, true
		}
	}
	return 0, false
}

func cropKindForName(name string) (CropKind, bool) {
	switch name {
	case "minecraft:wheat":
		return CropWheat, true
	case "minecraft:carrots":
		return CropCarrot, true
	case "minecraft:potatoes":
		return CropPotato, true
	case "minecraft:beetroots":
		return CropBeetroot, true
	case "minecraft:pumpkin_stem":
		return CropPumpkinStem, true
	case "minecraft:melon_stem":
		return CropMelonStem, true
	case "minecraft:torchflower_crop":
		return CropTorchflower, true
	case "minecraft:pitcher_crop":
		return CropPitcher, true
	case "minecraft:nether_wart":
		return CropNetherWart, true
	default:
		return 0, false
	}
}

func cropNameForKind(kind CropKind) string {
	switch kind {
	case CropWheat:
		return "minecraft:wheat"
	case CropCarrot:
		return "minecraft:carrots"
	case CropPotato:
		return "minecraft:potatoes"
	case CropBeetroot:
		return "minecraft:beetroots"
	case CropPumpkinStem:
		return "minecraft:pumpkin_stem"
	case CropMelonStem:
		return "minecraft:melon_stem"
	case CropTorchflower:
		return "minecraft:torchflower_crop"
	case CropPitcher:
		return "minecraft:pitcher_crop"
	case CropNetherWart:
		return "minecraft:nether_wart"
	default:
		return ""
	}
}
