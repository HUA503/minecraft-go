package inventory

import (
	"math"
	"strconv"
	"strings"

	"github.com/HUA503/minecraft-go/pkg/nbt"
)

const (
	ColoredBannerStateBase   int32 = 80000
	ColoredBannerTextureBase int32 = 55100
)

type BannerPattern struct {
	Pattern string
	Color   string
}

// BannerPatterns reads and validates the item-component representation used
// by loom outputs. It returns false for malformed or unsupported data.
func BannerPatterns(components *nbt.CompoundTag) ([]BannerPattern, bool) {
	if components == nil || components.Get("minecraft:banner_patterns") == nil {
		return nil, true
	}
	list, ok := components.Get("minecraft:banner_patterns").(*nbt.ListTag)
	if !ok || list.ElementType != nbt.TagCompound || len(list.Elements) > MaxLoomBannerPatterns {
		return nil, false
	}
	valid := make(map[string]struct{}, len(loomRegularPatterns)+len(loomBannerPatternItems))
	for _, pattern := range loomRegularPatterns {
		valid[pattern] = struct{}{}
	}
	for _, entry := range loomBannerPatternItems {
		valid[entry.pattern] = struct{}{}
	}
	colors := make(map[string]struct{}, len(loomDyes))
	for _, dye := range loomDyes {
		colors[dye.color] = struct{}{}
	}
	patterns := make([]BannerPattern, 0, len(list.Elements))
	for _, raw := range list.Elements {
		entry, ok := raw.(*nbt.CompoundTag)
		if !ok {
			return nil, false
		}
		name := strings.TrimPrefix(entry.GetString("pattern"), "minecraft:")
		color := entry.GetString("color")
		if _, ok := valid[name]; !ok {
			return nil, false
		}
		if _, ok := colors[color]; !ok {
			return nil, false
		}
		patterns = append(patterns, BannerPattern{Pattern: name, Color: color})
	}
	return patterns, true
}

func BannerPatternComponents(patterns []BannerPattern) *nbt.CompoundTag {
	components := nbt.NewCompound()
	if len(patterns) == 0 {
		return components
	}
	list := &nbt.ListTag{ElementType: nbt.TagCompound, Elements: make([]nbt.Tag, 0, len(patterns))}
	for _, pattern := range patterns {
		entry := nbt.NewCompound()
		name := pattern.Pattern
		if !strings.Contains(name, ":") {
			name = "minecraft:" + name
		}
		entry.Put("pattern", &nbt.StringTag{Value: name})
		entry.Put("color", &nbt.StringTag{Value: pattern.Color})
		list.Elements = append(list.Elements, entry)
	}
	components.Put("minecraft:banner_patterns", list)
	return components
}

func IsColoredBannerItem(itemID int32) bool {
	_, ok := ColoredBannerColorIndex(itemID)
	return ok
}

func IsColoredBannerBlock(state int32) bool {
	_, _, _, _, ok := ColoredBannerStateProperties(state)
	return ok
}

func ColoredBannerBlockState(itemID int32, rotation int, wall bool, facing SignFacing) int32 {
	color, ok := ColoredBannerColorIndex(itemID)
	if !ok {
		return 0
	}
	local := 0
	if wall {
		if facing > SignFacingEast {
			return 0
		}
		local = 16 + int(facing)
	} else {
		if rotation < 0 || rotation > 15 {
			return 0
		}
		local = rotation
	}
	return ColoredBannerStateBase + int32(color*20+local)
}

func ColoredBannerStateProperties(state int32) (itemID int32, rotation int, facing SignFacing, wall, ok bool) {
	offset := state - ColoredBannerStateBase
	if offset < 0 || offset >= 16*20 {
		return 0, 0, 0, false, false
	}
	color, local := offset/20, offset%20
	itemID = FirstColoredBannerItem + color
	if local >= 16 {
		if local >= 20 {
			return 0, 0, 0, false, false
		}
		return itemID, 0, SignFacing(local - 16), true, true
	}
	return itemID, int(local), 0, false, true
}

func ColoredBannerPlacementState(itemID int32, yaw float64, faceX, faceY, faceZ int32) int32 {
	if faceY == 1 {
		rotation := int(math.Floor(yaw/22.5+0.5)) & 15
		return ColoredBannerBlockState(itemID, rotation, false, 0)
	}
	if faceY != 0 {
		return 0
	}
	facing, ok := signFacingForFace(faceX, faceZ)
	if !ok {
		return 0
	}
	return ColoredBannerBlockState(itemID, 0, true, facing)
}

func ColoredBannerTextureID(itemID int32) int32 {
	color, ok := ColoredBannerColorIndex(itemID)
	if !ok {
		return 0
	}
	return ColoredBannerTextureBase + int32(color)
}

func ColoredBannerStateNBT(state int32) (string, map[string]string, bool) {
	itemID, rotation, facing, wall, ok := ColoredBannerStateProperties(state)
	if !ok {
		return "", nil, false
	}
	name, named := ItemRegistryName(itemID)
	if !named {
		return "", nil, false
	}
	if wall {
		name = strings.TrimSuffix(name, "_banner") + "_wall_banner"
		return name, map[string]string{"facing": [...]string{"north", "south", "west", "east"}[facing]}, true
	}
	return name, map[string]string{"rotation": strconv.Itoa(rotation)}, true
}

func ColoredBannerStateFromNBT(name string, props map[string]string) (int32, bool) {
	wall := strings.HasSuffix(name, "_wall_banner")
	itemName := name
	if wall {
		itemName = strings.TrimSuffix(name, "_wall_banner") + "_banner"
	}
	item, ok := ModernCreativeItemByName(itemName)
	if !ok || !IsColoredBannerItem(item.RuntimeID) {
		return 0, false
	}
	if wall {
		facing, facingOK := map[string]SignFacing{"north": SignFacingNorth, "south": SignFacingSouth, "west": SignFacingWest, "east": SignFacingEast}[props["facing"]]
		if !facingOK || !onlyBlockStateProperties(props, "facing") {
			return 0, false
		}
		return ColoredBannerBlockState(item.RuntimeID, 0, true, facing), true
	}
	rotation := 0
	if value, exists := props["rotation"]; exists {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 0 || parsed > 15 {
			return 0, false
		}
		rotation = parsed
	}
	if !onlyBlockStateProperties(props, "rotation") {
		return 0, false
	}
	return ColoredBannerBlockState(item.RuntimeID, rotation, false, 0), true
}
