package inventory

const (
	ItemCauldron            int32 = 17803
	CauldronOuterTextureID  int32 = 69100
	CauldronInnerTextureID  int32 = 69101
	CauldronBottomTextureID int32 = 69102
)

// CauldronModelBoxes describes the empty cauldron's base and four thin walls.
func CauldronModelBoxes() []BlockBox {
	return []BlockBox{
		{MinX: 2.0 / 16, MinY: 0, MinZ: 2.0 / 16, MaxX: 14.0 / 16, MaxY: 3.0 / 16, MaxZ: 14.0 / 16},
		{MinX: 2.0 / 16, MinY: 3.0 / 16, MinZ: 2.0 / 16, MaxX: 14.0 / 16, MaxY: 16.0 / 16, MaxZ: 3.0 / 16},
		{MinX: 2.0 / 16, MinY: 3.0 / 16, MinZ: 13.0 / 16, MaxX: 14.0 / 16, MaxY: 16.0 / 16, MaxZ: 14.0 / 16},
		{MinX: 2.0 / 16, MinY: 3.0 / 16, MinZ: 3.0 / 16, MaxX: 3.0 / 16, MaxY: 16.0 / 16, MaxZ: 13.0 / 16},
		{MinX: 13.0 / 16, MinY: 3.0 / 16, MinZ: 3.0 / 16, MaxX: 14.0 / 16, MaxY: 16.0 / 16, MaxZ: 13.0 / 16},
	}
}
