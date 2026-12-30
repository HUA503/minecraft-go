package main

import (
	"math"
	"time"
)

const windChargeAdvancementHeight = 8.0
const windChargeAdvancementWindow = 10 * time.Second

func (c *Client) beginWindChargeLaunchTracking(startY float64) {
	if c == nil || !c.isLocal || math.IsNaN(startY) || math.IsInf(startY, 0) {
		return
	}
	if !c.windChargeLaunchActive || time.Since(c.windChargeLaunchStarted) > windChargeAdvancementWindow {
		c.windChargeLaunchStartY = startY
		c.windChargeLaunchPeakY = startY
		c.windChargeLaunchStarted = time.Now()
		c.windChargeLaunchActive = true
		return
	}
	if startY < c.windChargeLaunchStartY {
		c.windChargeLaunchStartY = startY
	}
	if startY > c.windChargeLaunchPeakY {
		c.windChargeLaunchPeakY = startY
	}
}

func (c *Client) recordWindChargeLaunchProgress() {
	if c == nil || !c.isLocal || !c.windChargeLaunchActive || c.player == nil {
		return
	}
	if time.Since(c.windChargeLaunchStarted) > windChargeAdvancementWindow {
		c.windChargeLaunchActive = false
		return
	}
	y := c.player.Position.Y
	if math.IsNaN(y) || math.IsInf(y, 0) {
		c.windChargeLaunchActive = false
		return
	}
	if y > c.windChargeLaunchPeakY {
		c.windChargeLaunchPeakY = y
	}
	if c.windChargeLaunchPeakY-c.windChargeLaunchStartY >= windChargeAdvancementHeight {
		c.UnlockAdvancement("minecraft:adventure/who_needs_rockets", "还要啥火箭啊？")
		c.windChargeLaunchActive = false
	}
}
