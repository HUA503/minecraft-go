package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestBarrelFacingAndOpenStateUseOfficialLidTexture(t *testing.T) {
	closedLid, ok := GetOfficialTexture("block", "barrel_top")
	if !ok {
		t.Fatal("missing official barrel top texture")
	}
	openLid, ok := GetOfficialTexture("block", "barrel_top_open")
	if !ok {
		t.Fatal("missing official open barrel top texture")
	}
	for facing := inventory.BarrelFacingDown; facing <= inventory.BarrelFacingEast; facing++ {
		closedState := inventory.BarrelBlockState(facing, false)
		openState := inventory.BarrelBlockState(facing, true)
		closed, open := Textures[closedState], Textures[openState]
		if closed == nil || open == nil {
			t.Fatalf("missing barrel face textures for facing=%d", facing)
		}
		switch facing {
		case inventory.BarrelFacingUp:
			if closed.Top != closedLid || open.Top != openLid {
				t.Errorf("up-facing barrel lid textures do not match official closed/open sprites")
			}
		case inventory.BarrelFacingDown:
			if closed.Bottom != closedLid || open.Bottom != openLid {
				t.Errorf("down-facing barrel lid textures do not match official closed/open sprites")
			}
		default:
			face := map[inventory.BarrelFacing]int{
				inventory.BarrelFacingNorth: 5, inventory.BarrelFacingSouth: 4,
				inventory.BarrelFacingWest: 1, inventory.BarrelFacingEast: 0,
			}[facing]
			if closed.SideFaces[face] == nil || *closed.SideFaces[face] != closedLid || open.SideFaces[face] == nil || *open.SideFaces[face] != openLid {
				t.Errorf("horizontal barrel facing=%d lid face %d does not match official texture", facing, face)
			}
		}
	}
}
