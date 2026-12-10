package inventory

const (
	ItemBigDripleaf          int32 = 16617
	BigDripleafStemStateBase int32 = 59300
	BigDripleafHeadStateBase int32 = 59400
	BigDripleafTiltNone            = 0
	BigDripleafTiltUnstable        = 1
	BigDripleafTiltPartial         = 2
	BigDripleafTiltFull            = 3
	BigDripleafStemTextureID int32 = 54180
	BigDripleafSideTextureID int32 = 54181
	BigDripleafTopTextureID  int32 = 54182
	BigDripleafTipTextureID  int32 = 54183
)

// BigDripleafStemBlockState encodes facing and waterlogging in a project-local
// runtime state. Java block-state IDs are handled by BlockStateNBT instead.
func BigDripleafStemBlockState(facing int, waterlogged bool) int32 {
	if facing < 0 || facing > 3 {
		return ItemBigDripleaf
	}
	state := BigDripleafStemStateBase + int32(facing*2)
	if waterlogged {
		state++
	}
	return state
}

func BigDripleafStemStateProperties(state int32) (facing int, waterlogged, ok bool) {
	offset := state - BigDripleafStemStateBase
	if offset < 0 || offset >= 8 {
		return 0, false, false
	}
	return int(offset / 2), offset%2 == 1, true
}

func BigDripleafHeadBlockState(facing, tilt int, waterlogged bool) int32 {
	if facing < 0 || facing > 3 || tilt < BigDripleafTiltNone || tilt > BigDripleafTiltFull {
		return ItemBigDripleaf
	}
	state := BigDripleafHeadStateBase + int32(facing*8+tilt*2)
	if waterlogged {
		state++
	}
	return state
}

func BigDripleafHeadStateProperties(state int32) (facing, tilt int, waterlogged, ok bool) {
	offset := state - BigDripleafHeadStateBase
	if offset < 0 || offset >= 32 {
		return 0, 0, false, false
	}
	return int(offset / 8), int(offset%8) / 2, offset%2 == 1, true
}

func IsBigDripleaf(blockID int32) bool {
	_, _, stem := BigDripleafStemStateProperties(blockID)
	_, _, _, head := BigDripleafHeadStateProperties(blockID)
	return blockID == ItemBigDripleaf || stem || head
}

// BigDripleafCanStay reports whether the plant substrate is valid. The plant
// can be waterlogged above any supported substrate; water does not change the
// substrate list for this block.
func BigDripleafCanStay(support int32) bool {
	if support == ItemDirt || support == ItemGrass || support == 2 || support == 3 || support == 60 || support == 82 {
		return true
	}
	for _, name := range [...]string{
		"coarse_dirt", "podzol", "rooted_dirt", "mycelium", "farmland", "moss_block", "mud", "muddy_mangrove_roots",
	} {
		if block, ok := ExtendedBlockByName("minecraft:" + name); ok && block.RuntimeID == support {
			return true
		}
	}
	return false
}
