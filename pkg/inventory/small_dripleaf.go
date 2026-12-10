package inventory

// Small dripleaf uses two block positions and records facing and waterlogging
// independently for each half. These are project-local runtime states.
const (
	ItemSmallDripleaf                int32 = 16616
	SmallDripleafStateBase           int32 = 59200
	SmallDripleafStemTopTextureID    int32 = 54170
	SmallDripleafStemBottomTextureID int32 = 54171
	SmallDripleafSideTextureID       int32 = 54172
	SmallDripleafTopTextureID        int32 = 54173
)

func SmallDripleafBlockState(facing int, upper, waterlogged bool) int32 {
	if facing < 0 || facing > 3 {
		return ItemSmallDripleaf
	}
	offset := facing * 4
	if upper {
		offset += 2
	}
	if waterlogged {
		offset++
	}
	return SmallDripleafStateBase + int32(offset)
}

func SmallDripleafStateProperties(state int32) (itemID int32, facing int, upper, waterlogged, ok bool) {
	offset := state - SmallDripleafStateBase
	if offset < 0 || offset >= 16 {
		return 0, 0, false, false, false
	}
	itemID = ItemSmallDripleaf
	facing = int(offset / 4)
	upper = offset%4 >= 2
	waterlogged = offset%2 == 1
	return itemID, facing, upper, waterlogged, true
}

func IsSmallDripleaf(blockID int32) bool {
	return blockID == ItemSmallDripleaf || isSmallDripleafState(blockID)
}

func isSmallDripleafState(blockID int32) bool {
	_, _, _, _, ok := SmallDripleafStateProperties(blockID)
	return ok
}

// SmallDripleafCanStay reports whether the lower half has a valid vanilla
// substrate. Clay and moss work on land; dirt is accepted only underwater.
func SmallDripleafCanStay(support int32, waterlogged bool) bool {
	moss, hasMoss := ExtendedBlockByName("minecraft:moss_block")
	if support == 82 || hasMoss && support == moss.RuntimeID {
		return true
	}
	if !waterlogged {
		return false
	}
	if support == ItemDirt || support == ItemGrass || support == 2 || support == 3 || support == 60 {
		return true
	}
	for _, name := range [...]string{
		"coarse_dirt", "podzol", "rooted_dirt", "mycelium", "farmland", "mud", "muddy_mangrove_roots",
	} {
		if block, ok := ExtendedBlockByName("minecraft:" + name); ok && block.RuntimeID == support {
			return true
		}
	}
	return false
}
