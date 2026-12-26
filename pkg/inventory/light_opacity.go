package inventory

// IsOpaqueFullBlock reports whether a state fully occupies its voxel and is
// treated as opaque by terrain meshing and light occlusion.
func IsOpaqueFullBlock(blockID int32) bool {
	if blockID == ItemSlimeBlock || blockID == ItemPowderSnow || IsHoneyBlock(blockID) || IsBrittleIce(blockID) {
		return false
	}
	if IsWoodShelfBlock(blockID) || IsWoodSignBlock(blockID) {
		return false
	}
	if _, ok := CakeStateProperties(blockID); ok {
		return false
	}
	if _, _, isFluid := FluidStateProperties(blockID); isFluid {
		return false
	}
	if IsCrop(blockID) || IsFarmland(blockID) {
		return false
	}
	if IsExtendedLeaves(blockID) || IsExtendedFoliage(blockID) || IsStainedGlassBlock(blockID) || IsTintedGlassBlock(blockID) {
		return false
	}
	if boxes, ok := BlockCollisionBoxes(blockID); ok {
		for _, box := range boxes {
			if box.MinX > 0 || box.MinY > 0 || box.MinZ > 0 || box.MaxX < 1 || box.MaxY < 1 || box.MaxZ < 1 {
				return false
			}
		}
		return len(boxes) > 0
	}
	switch blockID {
	case 0, 6, 8, 9, 10, 11, 18, ItemGlass, 31, 32, 37, 38, 50, 65, ItemIce, 83, ItemNetherPortal:
		return false
	default:
		return true
	}
}
