package render

import (
	"reflect"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestCopperChestWorldModelAndTextureVariants(t *testing.T) {
	for oxidation := 0; oxidation < 4; oxidation++ {
		for _, waxed := range []bool{false, true} {
			itemID := inventory.CopperChestItem(oxidation, waxed)
			for facing := 0; facing < 4; facing++ {
				state := inventory.CopperChestBlockState(itemID, facing, inventory.CopperChestTypeSingle, true, false)
				mesh := BuildSectionMesh(func(x, y, z int32) int32 {
					if x == 0 && y == 0 && z == 0 {
						return state
					}
					return 0
				}, 0, 0, 0)
				if got, want := len(mesh.Vertices), 44; got != want {
					t.Fatalf("item=%d facing=%d vertices=%d, want %d for lid/body/lock", itemID, facing, got, want)
				}
				bodyFaces, lidFaces, lockFaces := 0, 0, 0
				for _, vertex := range mesh.Vertices {
					bodyStart := copperChestModelTextureID(itemID, 0, 0)
					lidStart := copperChestModelTextureID(itemID, 1, 0)
					lockID := copperChestModelTextureID(itemID, 2, 0)
					switch {
					case vertex.BlockID >= bodyStart && vertex.BlockID < bodyStart+6:
						bodyFaces++
					case vertex.BlockID >= lidStart && vertex.BlockID < lidStart+6:
						lidFaces++
					case vertex.BlockID == lockID:
						lockFaces++
					default:
						t.Fatalf("item=%d facing=%d unexpected model texture ID %d", itemID, facing, vertex.BlockID)
					}
				}
				if bodyFaces != 20 || lidFaces != 20 || lockFaces != 4 {
					t.Fatalf("item=%d facing=%d body/lid/lock vertices=%d/%d/%d", itemID, facing, bodyFaces, lidFaces, lockFaces)
				}
			}
			for part := 0; part < 2; part++ {
				for face := 0; face < 6; face++ {
					texture := Textures[copperChestModelTextureID(itemID, part, face)]
					if texture == nil || texture.Top == (BlockTexture{}) {
						t.Fatalf("item=%d part=%d face=%d has no copper-tinted texture", itemID, part, face)
					}
				}
			}
		}
	}
}

func TestCopperChestUsesTintedChestModelItemSprites(t *testing.T) {
	var previous [16][16]uint32
	for oxidation := 0; oxidation < 4; oxidation++ {
		itemID := inventory.CopperChestItem(oxidation, false)
		sprite := GetItemSprite16x16(itemID)
		if reflect.DeepEqual(sprite, RenderIsometricBlock16x16(itemID)) || sprite == ([16][16]uint32{}) {
			t.Fatalf("item=%d did not produce a chest model sprite", itemID)
		}
		if oxidation > 0 && reflect.DeepEqual(previous, sprite) {
			t.Fatalf("item=%d sprite did not change at oxidation stage %d", itemID, oxidation)
		}
		previous = sprite
		waxedSprite := GetItemSprite16x16(inventory.CopperChestItem(oxidation, true))
		if !reflect.DeepEqual(sprite, waxedSprite) {
			t.Fatalf("oxidation=%d waxing unexpectedly changed the chest body texture", oxidation)
		}
	}
}
