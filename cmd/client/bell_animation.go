package main

import (
	"math"
	"time"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

const bellSwingDuration = 900 * time.Millisecond

type bellSwing struct {
	position world.BlockPos
	started  time.Time
}

func (c *Client) startBellSwing(pos world.BlockPos) {
	if c == nil || !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
		return
	}
	c.bellSwingMu.Lock()
	if c.bellSwingStarted == nil {
		c.bellSwingStarted = make(map[world.BlockPos]time.Time)
	}
	c.bellSwingStarted[pos] = time.Now()
	c.bellSwingMu.Unlock()
}

func (c *Client) bellSwingSnapshot(now time.Time) []bellSwing {
	c.bellSwingMu.Lock()
	defer c.bellSwingMu.Unlock()
	active := make([]bellSwing, 0, len(c.bellSwingStarted))
	for pos, started := range c.bellSwingStarted {
		if now.Sub(started) >= bellSwingDuration || now.Before(started) {
			delete(c.bellSwingStarted, pos)
			continue
		}
		active = append(active, bellSwing{position: pos, started: started})
	}
	return active
}

// animateBellBodyPoint rotates only the bell body around its hanging pivot;
// the bracket remains fixed. The procedural model uses local block-space
// coordinates and a damped oscillation until the real Java model renderer is
// available.
func animateBellBodyPoint(x, y, z float64, state int32, swings []bellSwing, now time.Time) (float64, float64, float64, bool) {
	facing, attachment, _, ok := inventory.BellStateProperties(state)
	if !ok {
		return x, y, z, false
	}
	for _, swing := range swings {
		px, py, pz := float64(swing.position.X), float64(swing.position.Y), float64(swing.position.Z)
		localX, localY, localZ := x-px, y-py, z-pz
		if localX < .25-1e-6 || localX > .75+1e-6 || localY < .25-1e-6 || localY > .75+1e-6 || localZ < .25-1e-6 || localZ > .75+1e-6 {
			continue
		}
		// Keep the body vertices that touch its support bracket anchored.
		mountedFace := false
		switch attachment {
		case inventory.BellAttachmentFloor:
			mountedFace = math.Abs(localY-.75) < 1e-6
		case inventory.BellAttachmentCeiling:
			mountedFace = math.Abs(localY-.25) < 1e-6
		case inventory.BellAttachmentSingleWall, inventory.BellAttachmentDoubleWall:
			switch facing {
			case inventory.BellFacingNorth:
				mountedFace = math.Abs(localZ-.25) < 1e-6
			case inventory.BellFacingEast:
				mountedFace = math.Abs(localX-.75) < 1e-6
			case inventory.BellFacingSouth:
				mountedFace = math.Abs(localZ-.75) < 1e-6
			case inventory.BellFacingWest:
				mountedFace = math.Abs(localX-.25) < 1e-6
			}
		}
		if mountedFace {
			return x, y, z, false
		}
		elapsed := now.Sub(swing.started).Seconds()
		if elapsed < 0 || elapsed >= bellSwingDuration.Seconds() {
			continue
		}
		angle := .42 * math.Sin(2*math.Pi*2.4*elapsed) * math.Exp(-3.2*elapsed)
		pivotY := .78
		if attachment == inventory.BellAttachmentCeiling {
			pivotY = .22
		}
		if attachment == inventory.BellAttachmentFloor || attachment == inventory.BellAttachmentCeiling || facing == inventory.BellFacingNorth || facing == inventory.BellFacingSouth {
			dy, dz := localY-pivotY, localZ-.5
			return px + localX, py + pivotY + math.Cos(angle)*dy - math.Sin(angle)*dz,
				pz + .5 + math.Sin(angle)*dy + math.Cos(angle)*dz, true
		}
		dx, dy := localX-.5, localY-pivotY
		return px + .5 + math.Cos(angle)*dx + math.Sin(angle)*dy,
			py + pivotY - math.Sin(angle)*dx + math.Cos(angle)*dy, pz + localZ, true
	}
	return x, y, z, false
}
