package render

// ServerListEntry is a saved multiplayer endpoint shown in the server browser.
type ServerListEntry struct {
	Name    string
	Address string
}

// MultiplayerScreenButtons exposes the server-browser hit regions.
type MultiplayerScreenButtons struct {
	Join, Direct, Add, Edit, Delete, Refresh, Done [4]int
	Rows                                           [][4]int
}

// DrawMultiplayerScreen renders a Java-style server list and its action rows.
func (fb *Framebuffer) DrawMultiplayerScreen(servers []ServerListEntry, selected int, status string, mouseX, mouseY int) MultiplayerScreenButtons {
	var buttons MultiplayerScreenButtons
	if fb == nil || fb.Width < 1 || fb.Height < 1 {
		return buttons
	}
	drawTitlePanorama(fb)
	for i, color := range fb.Color {
		r, g, b := (color>>16)&0xFF, (color>>8)&0xFF, color&0xFF
		fb.Color[i] = 0xFF000000 | ((r * 2 / 5) << 16) | ((g * 2 / 5) << 8) | (b * 2 / 5)
	}
	scale := CalculateGUIScaleFromDimensions(fb.Width, fb.Height)
	logicalW, logicalH := fb.Width/scale, fb.Height/scale
	if logicalW < 320 {
		logicalW = 320
	}
	title := "多人游戏"
	fb.DrawText5x7((fb.Width-MeasureText5x7(title, 2*scale))/2, 14*scale, title, 0xFFFFFFFF, 2*scale)
	listWLogical := min(360, logicalW-20)
	if listWLogical < 120 {
		listWLogical = 120
	}
	listX, listY := (fb.Width-listWLogical*scale)/2, 42*scale
	listW, listH := listWLogical*scale, max(70, logicalH-132)*scale
	fb.DrawRect(listX, listY, listW, listH, 0xFF161616)
	fb.DrawRect(listX, listY, listW, scale, 0xFF707070)
	fb.DrawRect(listX, listY+listH-scale, listW, scale, 0xFF707070)
	rowH := 34 * scale
	buttons.Rows = make([][4]int, len(servers))
	visible := max(0, (listH-4*scale)/rowH)
	if len(servers) == 0 {
		msg := "没有保存的服务器"
		fb.DrawText5x7((fb.Width-MeasureText5x7(msg, scale))/2, listY+listH/2-4*scale, msg, 0xFFAAAAAA, scale)
	} else {
		for i, server := range servers {
			if i >= visible {
				break
			}
			y := listY + 2*scale + i*rowH
			rect := [4]int{listX + 2*scale, y, listW - 4*scale, rowH - scale}
			buttons.Rows[i] = rect
			selectedRow := i == selected
			bg := uint32(0xFF282828)
			if selectedRow {
				bg = 0xFF344D67
			}
			fb.DrawRect(rect[0], rect[1], rect[2], rect[3], bg)
			name := server.Name
			if name == "" {
				name = server.Address
			}
			fb.DrawText5x7(rect[0]+8*scale, rect[1]+5*scale, name, 0xFFFFFFFF, scale)
			fb.DrawText5x7(rect[0]+8*scale, rect[1]+18*scale, server.Address, 0xFFAAAAAA, scale)
		}
	}
	if status != "" {
		fb.DrawText5x7(listX+4*scale, listY+listH+4*scale, status, 0xFFFF7777, scale)
	}
	buttonW, buttonH := 98*scale, 20*scale
	startX := (logicalW/2 - 151) * scale
	row1Y, row2Y := (logicalH-78)*scale, (logicalH-54)*scale
	buttons.Join = drawMultiplayerButton(fb, [4]int{startX, row1Y, buttonW, buttonH}, "加入服务器", selected >= 0 && selected < len(servers), mouseX, mouseY, scale)
	buttons.Direct = drawMultiplayerButton(fb, [4]int{startX + 102*scale, row1Y, buttonW, buttonH}, "直接连接", true, mouseX, mouseY, scale)
	buttons.Add = drawMultiplayerButton(fb, [4]int{startX + 204*scale, row1Y, buttonW, buttonH}, "添加服务器", true, mouseX, mouseY, scale)
	buttons.Edit = drawMultiplayerButton(fb, [4]int{startX, row2Y, buttonW, buttonH}, "编辑", selected >= 0 && selected < len(servers), mouseX, mouseY, scale)
	buttons.Delete = drawMultiplayerButton(fb, [4]int{startX + 102*scale, row2Y, buttonW, buttonH}, "删除", selected >= 0 && selected < len(servers), mouseX, mouseY, scale)
	buttons.Refresh = drawMultiplayerButton(fb, [4]int{startX + 204*scale, row2Y, buttonW, buttonH}, "刷新", false, mouseX, mouseY, scale)
	buttons.Done = drawMultiplayerButton(fb, [4]int{(logicalW/2 - 50) * scale, (logicalH - 30) * scale, 100 * scale, buttonH}, "完成", true, mouseX, mouseY, scale)
	return buttons
}

// DrawServerEntryScreen draws direct-connect and add-server forms. A blank name
// selects direct-connect mode; a non-empty title shows the saved-server form.
func (fb *Framebuffer) DrawServerEntryScreen(title, name, address, status string, activeField int, mouseX, mouseY int) (nameField, addressField, primaryButton, cancelButton [4]int) {
	if fb == nil || fb.Width < 1 || fb.Height < 1 {
		return nameField, addressField, primaryButton, cancelButton
	}
	drawTitlePanorama(fb)
	for i, color := range fb.Color {
		r, g, b := (color>>16)&0xFF, (color>>8)&0xFF, color&0xFF
		fb.Color[i] = 0xFF000000 | ((r * 2 / 5) << 16) | ((g * 2 / 5) << 8) | (b * 2 / 5)
	}
	scale := CalculateGUIScaleFromDimensions(fb.Width, fb.Height)
	logicalW, logicalH := fb.Width/scale, fb.Height/scale
	panelW, panelH := min(360, logicalW-24)*scale, min(190, logicalH-24)*scale
	if panelW < 180*scale || panelH < 100*scale {
		return nameField, addressField, primaryButton, cancelButton
	}
	x, y := (fb.Width-panelW)/2, (fb.Height-panelH)/2
	fb.DrawRect(x, y, panelW, panelH, 0xFF292929)
	fb.DrawRect(x+2*scale, y+2*scale, panelW-4*scale, panelH-4*scale, 0xFF3D3D3D)
	fb.DrawText5x7(x+(panelW-MeasureText5x7(title, 2*scale))/2, y+12*scale, title, 0xFFFFFFFF, 2*scale)
	rowY := y + 58*scale
	if title != "直接连接" {
		fb.DrawText5x7(x+18*scale, rowY, "服务器名称", 0xFFFFFFFF, scale)
		nameField = [4]int{x + 18*scale, rowY + 10*scale, panelW - 36*scale, 22 * scale}
		drawServerTextField(fb, nameField, name, activeField == 0, mouseX, mouseY, scale)
		rowY += 42 * scale
	}
	fb.DrawText5x7(x+18*scale, rowY, "服务器地址", 0xFFFFFFFF, scale)
	addressField = [4]int{x + 18*scale, rowY + 10*scale, panelW - 36*scale, 22 * scale}
	drawServerTextField(fb, addressField, address, activeField == 1 || title == "直接连接", mouseX, mouseY, scale)
	if status != "" {
		fb.DrawText5x7(x+18*scale, y+panelH-58*scale, status, 0xFFFF7777, scale)
	}
	buttonW, buttonH := 100*scale, 20*scale
	buttonsY := y + panelH - 32*scale
	primaryButton = [4]int{x + panelW/2 - buttonW - 2*scale, buttonsY, buttonW, buttonH}
	cancelButton = [4]int{x + panelW/2 + 2*scale, buttonsY, buttonW, buttonH}
	primaryLabel := "连接"
	if title != "直接连接" {
		primaryLabel = "完成"
	}
	drawMultiplayerButton(fb, primaryButton, primaryLabel, address != "" && (title == "直接连接" || name != ""), mouseX, mouseY, scale)
	drawMultiplayerButton(fb, cancelButton, "取消", true, mouseX, mouseY, scale)
	return nameField, addressField, primaryButton, cancelButton
}

func drawServerTextField(fb *Framebuffer, rect [4]int, text string, active bool, mouseX, mouseY, scale int) {
	bg := uint32(0xFF101010)
	if active || (mouseX >= rect[0] && mouseX < rect[0]+rect[2] && mouseY >= rect[1] && mouseY < rect[1]+rect[3]) {
		bg = 0xFF181818
	}
	fb.DrawRect(rect[0], rect[1], rect[2], rect[3], bg)
	border := uint32(0xFF555555)
	if active {
		border = 0xFFFFFFFF
	}
	fb.DrawRect(rect[0], rect[1], rect[2], scale, border)
	fb.DrawRect(rect[0], rect[1]+rect[3]-scale, rect[2], scale, border)
	fb.DrawRect(rect[0], rect[1], scale, rect[3], border)
	fb.DrawRect(rect[0]+rect[2]-scale, rect[1], scale, rect[3], border)
	if text == "" {
		text = "例如：play.example.net"
	}
	fb.DrawText5x7(rect[0]+4*scale, rect[1]+7*scale, text, 0xFFFFFFFF, scale)
}

func drawMultiplayerButton(fb *Framebuffer, rect [4]int, label string, enabled bool, mouseX, mouseY, scale int) [4]int {
	hovered := enabled && mouseX >= rect[0] && mouseX < rect[0]+rect[2] && mouseY >= rect[1] && mouseY < rect[1]+rect[3]
	texture := "gui/sprites/widget/button_disabled.png"
	if enabled {
		texture = "gui/sprites/widget/button.png"
		if hovered {
			texture = "gui/sprites/widget/button_highlighted.png"
		}
	}
	if sprite, ok := GetOfficialImage(texture); ok {
		drawNineSliceRawImage(fb, sprite, rect[0], rect[1], scale, rect[2], rect[3], 3, true)
	}
	color := uint32(0xFFFFFFFF)
	if !enabled {
		color = 0xFF999999
	}
	textW := MeasureText5x7(label, scale)
	fb.DrawText5x7(rect[0]+(rect[2]-textW)/2, rect[1]+(rect[3]-7*scale)/2, label, color, scale)
	return rect
}
