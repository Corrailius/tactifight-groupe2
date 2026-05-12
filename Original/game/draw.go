package game

import (
	"fmt"
	"strings"

	"tactifight/Original/entities"
	"tactifight/Original/systems"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (g *Game) DrawWorld() {
	rl.BeginMode2D(g.Camera)

	// Sous-couche de lisibilité: fond marbre gris dans la cité
	// pour éviter tout "trou noir" entre sprites transparents.
	rl.DrawRectangle(
		greekCityX1*TileSize,
		greekCityY1*TileSize,
		(greekCityX2-greekCityX1+1)*TileSize,
		(greekCityY2-greekCityY1+1)*TileSize,
		rl.NewColor(172, 172, 178, 255),
	)

	// TERRAIN
	for y := 0; y < g.CurrentMap.Height; y++ {
		for x := 0; x < g.CurrentMap.Width; x++ {
			tileID := terrainTextureID(g.CurrentMap.Tiles[y][x])
			tex := g.getSecondplanTexture(tileID)
			drawTextureAsTile(tex, x*TileSize, y*TileSize)
		}
	}

	// BÂTIMENTS
	rl.BeginShaderMode(g.BuildingFx)
	for _, b := range g.CurrentMap.Buildings {
		if !b.Visible {
			continue
		}
		tex := g.getFirstplanTexture(b.AssetID)
		drawX, drawY := getBuildingDrawPosition(b, tex)
		rl.DrawTexture(tex, int32(drawX), int32(drawY), rl.White)
	}
	rl.EndShaderMode()

	g.drawNPCs()
	g.DrawEnemies()
	g.DrawDashEffects() // traînée + particules AVANT le joueur
	g.drawPlayer()
	rl.EndMode2D()
	g.DrawHUD()
	g.drawMiniMap(16, 92, 180, 130)
	if g.ShowMap {
		g.DrawMapOverlay()
	}
}

func drawTextureAsTile(tex rl.Texture2D, worldX, worldY int) {
	src := rl.Rectangle{X: 0, Y: 0, Width: float32(tex.Width), Height: float32(tex.Height)}
	dst := rl.Rectangle{
		X:      float32(worldX),
		Y:      float32(worldY),
		Width:  TileSize,
		Height: TileSize,
	}
	rl.DrawTexturePro(tex, src, dst, rl.Vector2{}, 0, rl.White)
}

func terrainTextureID(tile TileType) int {
	switch tile {
	case TileSand:
		return 50
	case TileGrass:
		return 57
	case TileStone:
		return 51
	case TileWater:
		return 59
	case TileWood:
		return 72
	case TileRoadA:
		return 50
	case TileRoadB:
		return 51
	case TileRoute80:
		return secondplanRoutesTexID
	default:
		return 57
	}
}

func (g *Game) drawWarps() {
	for _, w := range g.CurrentMap.Warps {
		x, y := float32(w.X*TileSize), float32(w.Y*TileSize)
		rl.DrawRectangleLinesEx(
			rl.Rectangle{X: x + 4, Y: y + 4, Width: TileSize - 8, Height: TileSize - 8},
			2, rl.NewColor(100, 200, 255, 220),
		)
	}
}

func (g *Game) drawNPCs() {
	for _, npc := range g.CurrentMap.NPCs {
		rl.DrawRectangleRounded(
			rl.Rectangle{X: npc.X - 10, Y: npc.Y - 12, Width: 20, Height: 24},
			0.25, 8, npc.Color,
		)
		rl.DrawCircleV(rl.Vector2{X: npc.X, Y: npc.Y - 16}, 8, rl.NewColor(230, 210, 180, 255))
		rl.DrawText(npc.Name, int32(npc.X)-22, int32(npc.Y)-34, 8, rl.RayWhite)
	}
}

func (g *Game) drawPlayer() {
	p := &g.Player
	rl.DrawRectangleRounded(
		rl.Rectangle{X: p.X - 10, Y: p.Y - 12, Width: 20, Height: 24},
		0.25, 8, rl.NewColor(220, 70, 70, 255),
	)
	rl.DrawCircleV(rl.Vector2{X: p.X, Y: p.Y - 16}, 8, rl.NewColor(235, 220, 190, 255))
	rl.DrawCircleV(rl.Vector2{X: p.X + p.FacingX*10, Y: p.Y + p.FacingY*10}, 2, rl.Yellow)
}

func (g *Game) DrawDashEffects() {
	p := &g.Player

	// Dessiner la traînée électrique intense
	for i := range p.DashTrail {
		rl.DrawCircleV(p.DashTrail[i], 6, rl.Fade(rl.Yellow, 0.8))
		rl.DrawCircleV(p.DashTrail[i], 4, rl.Fade(rl.Gold, 1.0))
	}

	// Dessiner les 120 particules de foudre boostées
	for _, particle := range p.LightningParticles {
		// Dessiner cercle principal avec taille variable
		rl.DrawCircleV(particle.Pos, particle.Size, particle.Color)

		// Dessiner centre plus lumineux
		rl.DrawCircleV(particle.Pos, particle.Size/2, rl.Fade(rl.Gold, particle.Life*6))
	}
}

func (g *Game) DrawDashCooldown() {
	p := &g.Player

	// Dessiner la jauge du dash au-dessus de la tête
	barWidth := 40
	barHeight := 6
	x := p.X - float32(barWidth)/2
	y := p.Y - 40

	if p.CanDash {
		rl.DrawRectangle(int32(x), int32(y), int32(barWidth), int32(barHeight), rl.Yellow)
	} else {
		// Pourcentage de recharge
		pct := p.DashTimer / p.DashCooldown
		rl.DrawRectangle(int32(x), int32(y), int32(float32(barWidth)*pct), int32(barHeight), rl.Purple)
	}
}

func (g *Game) DrawHUD() {
	p := &g.Player

	rl.DrawRectangle(0, 0, ScreenWidth, 68, rl.NewColor(8, 10, 18, 230))
	rl.DrawLine(0, 68, ScreenWidth, 68, rl.NewColor(214, 208, 0, 180))
	rl.DrawText(fmt.Sprintf("TACTIFIGHT | %s", g.CurrentMap.Name), 18, 10, 22, rl.NewColor(214, 208, 0, 255))
	drawGreekKeyLine(14, 32, ScreenWidth-28, 10, rl.NewColor(214, 208, 0, 220))

	drawBar(18, 42, 140, 14, p.HP, p.MaxHP, rl.NewColor(80, 200, 100, 255), rl.NewColor(40, 80, 50, 255))
	rl.DrawText(fmt.Sprintf("PV %d/%d", p.HP, p.MaxHP), 168, 44, 16, rl.RayWhite)

	// Dessiner le TDR du dash
	// Position fixe en haut de l'écran pour garantir la visibilité
	tdrX := int32(ScreenWidth/2 - 20) // Centre horizontal
	tdrY := int32(100)                // Position fixe en haut

	barWidth := int32(40)
	barHeight := int32(6)

	// Fond permanent du cooldown pour rester visible même à 0%
	rl.DrawRectangle(tdrX, tdrY, barWidth, barHeight, rl.NewColor(40, 40, 40, 220))
	rl.DrawRectangleLines(tdrX-1, tdrY-1, barWidth+2, barHeight+2, rl.NewColor(130, 130, 130, 200))

	if p.CanDash {
		rl.DrawRectangle(tdrX, tdrY, barWidth, barHeight, rl.Yellow)
	} else {
		pct := p.DashTimer / p.DashCooldown
		if pct < 0 {
			pct = 0
		} else if pct > 1 {
			pct = 1
		}
		rl.DrawRectangle(tdrX, tdrY, int32(float32(barWidth)*pct), barHeight, rl.Purple)
	}

	drawBar(280, 42, 120, 14, p.Mana, p.MaxMana, rl.NewColor(60, 120, 220, 255), rl.NewColor(30, 60, 110, 255))
	rl.DrawText(fmt.Sprintf("Mana %d/%d", p.Mana, p.MaxMana), 410, 44, 16, rl.RayWhite)

	rl.DrawText(fmt.Sprintf("Or : %d", p.Gold), 560, 44, 16, rl.NewColor(214, 208, 0, 255))

	// Invasion timer
	minutes := int(g.InvasionTimer) / 60
	seconds := int(g.InvasionTimer) % 60
	timerColor := rl.NewColor(255, 100, 100, 255)
	if g.InvasionTimer > 10 {
		timerColor = rl.NewColor(255, 200, 100, 255)
	}
	rl.DrawText(fmt.Sprintf("Invasion ennemie dans %d:%02d", minutes, seconds), 650, 44, 16, timerColor)

	rl.DrawText(fmt.Sprintf("wave-%02d  XP %d/%d", g.InvasionWave, p.XP, p.XPToNext), 920, 44, 16, rl.NewColor(200, 160, 255, 255))

	rl.DrawRectangle(0, ScreenHeight-72, ScreenWidth, 72, rl.NewColor(8, 10, 18, 235))
	rl.DrawLine(0, ScreenHeight-72, ScreenWidth, ScreenHeight-72, rl.NewColor(214, 208, 0, 180))
	var rightLines []struct {
		text     string
		fontSize int
		color    rl.Color
	}

	if g.Interaction != "" {
		if strings.Contains(g.Interaction, "Marchand") || strings.Contains(g.Interaction, "Forgeron") {
			rightLines = append(rightLines, struct {
				text     string
				fontSize int
				color    rl.Color
			}{g.Interaction, 20, rl.NewColor(120, 200, 255, 255)})
		} else {
			rl.DrawText(g.Interaction, 18, int32(ScreenHeight-62), 20, rl.NewColor(120, 200, 255, 255))
		}
	}

	rightLines = append(rightLines, struct {
		text     string
		fontSize int
		color    rl.Color
	}{"WASD:déplacer  E:interagir  I:inventaire  ,:carte  Échap : menu", 18, rl.Gray})

	if g.Mode == ModeShop || g.Mode == ModeForge || strings.Contains(g.BottomMessage, "Aristée") {
		rightLines = append(rightLines, struct {
			text     string
			fontSize int
			color    rl.Color
		}{g.BottomMessage, 18, rl.RayWhite})
	} else {
		rl.DrawText(g.BottomMessage, 18, int32(ScreenHeight-36), 18, rl.RayWhite)
	}

	if len(rightLines) > 0 {
		drawHUDTextRightStack(rightLines)
	}
}

func drawHUDTextRightStack(lines []struct {
	text     string
	fontSize int
	color    rl.Color
}) {
	y := int32(ScreenHeight - 36)
	for i := len(lines) - 1; i >= 0; i-- {
		line := lines[i]
		drawHUDTextRight(line.text, line.fontSize, y, line.color)
		y -= int32(line.fontSize + 4)
	}
}

func drawHUDTextRight(text string, fontSize int, y int32, color rl.Color) {
	width := int32(rl.MeasureText(text, int32(fontSize)))
	rl.DrawText(text, ScreenWidth-width-18, y, int32(fontSize), color)
}

func drawGreekKeyLine(x, y, width, size int, color rl.Color) {
	if width <= 0 || size <= 0 {
		return
	}

	step := size * 2
	for px := x; px+step <= x+width; px += step {
		x0 := int32(px)
		x1 := int32(px + size)
		x2 := int32(px + size/2)
		y0 := int32(y)
		y1 := int32(y + size)

		rl.DrawLine(x0, y0, x1, y0, color)
		rl.DrawLine(x1, y0, x1, y1, color)
		rl.DrawLine(x1, y1, x2, y1, color)
		rl.DrawLine(x2, y1, x2, y0+int32(size/2), color)
	}
}

func (g *Game) drawMiniMap(x, y, width, height int) {
	rl.DrawRectangle(int32(x), int32(y), int32(width), int32(height), rl.NewColor(10, 14, 28, 200))
	rl.DrawRectangleLines(int32(x), int32(y), int32(width), int32(height), rl.NewColor(214, 208, 0, 255))
	mapWidth := float32(g.CurrentMap.Width)
	mapHeight := float32(g.CurrentMap.Height)
	tileSize := float32(width-16) / mapWidth
	if float32(height-16)/mapHeight < tileSize {
		tileSize = float32(height-16) / mapHeight
	}
	if tileSize < 1 {
		tileSize = 1
	}
	mapW := mapWidth * tileSize
	mapH := mapHeight * tileSize
	mapX := float32(x) + (float32(width)-mapW)/2
	mapY := float32(y) + (float32(height)-mapH)/2

	for ty := 0; ty < g.CurrentMap.Height; ty++ {
		for tx := 0; tx < g.CurrentMap.Width; tx++ {
			c := mapTileColor(g.CurrentMap.Tiles[ty][tx])
			rl.DrawRectangle(int32(mapX+float32(tx)*tileSize), int32(mapY+float32(ty)*tileSize), int32(tileSize+0.999), int32(tileSize+0.999), c)
		}
	}

	playerTx := int(g.Player.X) / TileSize
	playerTy := int(g.Player.Y) / TileSize
	px := mapX + float32(playerTx)*tileSize
	py := mapY + float32(playerTy)*tileSize
	markerSize := int32(tileSize + 2.999)
	rl.DrawRectangle(int32(px)-1, int32(py)-1, markerSize, markerSize, rl.NewColor(60, 140, 220, 255))

	// Dessiner les ennemis sur la mini-carte avec des points rouges
	for _, enemy := range g.Enemies {
		if enemy.IsDead {
			continue
		}

		// Convertir position monde → position mini-map
		enemyTx := int(enemy.X) / TileSize
		enemyTy := int(enemy.Y) / TileSize
		ex := mapX + float32(enemyTx)*tileSize
		ey := mapY + float32(enemyTy)*tileSize

		// Dessiner un petit carré rouge (4×4 px)
		rl.DrawRectangle(int32(ex), int32(ey), 4, 4, rl.Red)
	}

	rl.DrawText("Mini-carte", int32(x+12), int32(y+12), 14, rl.LightGray)
}

func (g *Game) DrawMapOverlay() {
	overlayWidth := ScreenWidth - 40
	overlayHeight := ScreenHeight - 96
	overlayX := 20
	overlayY := 78
	drawOverlayPanel(overlayX, overlayY, overlayWidth, overlayHeight, "Carte du monde")
	g.drawMapPreview(overlayX+24, overlayY+72, overlayWidth-48, overlayHeight-120)
	legendX := overlayX + overlayWidth - 220
	legendY := overlayY + 86
	rl.DrawText("Légende:", int32(legendX), int32(legendY), 18, rl.LightGray)
	rl.DrawRectangle(int32(legendX), int32(legendY+28), 16, 16, rl.NewColor(60, 140, 220, 255))
	rl.DrawText("Joueur", int32(legendX+24), int32(legendY+44), 16, rl.LightGray)
	rl.DrawRectangle(int32(legendX), int32(legendY+54), 16, 16, rl.NewColor(180, 120, 50, 200))
	rl.DrawText("Bâtiment", int32(legendX+24), int32(legendY+70), 16, rl.LightGray)
	rl.DrawRectangle(int32(legendX), int32(legendY+80), 16, 16, rl.NewColor(40, 100, 40, 220))
	rl.DrawText("Arbre", int32(legendX+24), int32(legendY+96), 16, rl.LightGray)
	rl.DrawRectangle(int32(legendX), int32(legendY+106), 16, 16, rl.NewColor(100, 180, 240, 200))
	rl.DrawText("Sortie / warp", int32(legendX+24), int32(legendY+122), 16, rl.LightGray)
	rl.DrawText(",: fermer la carte", int32(overlayX+24), int32(overlayY+overlayHeight-36), 18, rl.LightGray)
}

func (g *Game) drawMapPreview(x, y, width, height int) {
	mapWidth := float32(g.CurrentMap.Width)
	mapHeight := float32(g.CurrentMap.Height)
	tileSize := float32(width) / mapWidth
	if float32(height)/mapHeight < tileSize {
		tileSize = float32(height) / mapHeight
	}
	offsetX := float32(x) + float32(width)/2 - (mapWidth*tileSize)/2
	offsetY := float32(y) + float32(height)/2 - (mapHeight*tileSize)/2

	for ty := 0; ty < g.CurrentMap.Height; ty++ {
		for tx := 0; tx < g.CurrentMap.Width; tx++ {
			c := mapTileColor(g.CurrentMap.Tiles[ty][tx])
			rl.DrawRectangle(int32(offsetX+float32(tx)*tileSize), int32(offsetY+float32(ty)*tileSize), int32(tileSize+0.999), int32(tileSize+0.999), c)
		}
	}

	for _, b := range g.CurrentMap.Buildings {
		bx := float32(b.WorldX) / float32(TileSize)
		by := float32(b.WorldY) / float32(TileSize)
		c := mapObjectColor(b.AssetID)
		rl.DrawRectangle(int32(offsetX+bx*tileSize), int32(offsetY+by*tileSize), int32(tileSize+0.999), int32(tileSize+0.999), c)
	}

	for _, w := range g.CurrentMap.Warps {
		wx := float32(w.X)
		wy := float32(w.Y)
		rl.DrawRectangle(int32(offsetX+wx*tileSize), int32(offsetY+wy*tileSize), int32(tileSize+0.999), int32(tileSize+0.999), rl.NewColor(100, 180, 240, 220))
	}

	playerX := g.Player.X / float32(TileSize)
	playerY := g.Player.Y / float32(TileSize)
	markerSize := int32(tileSize + 3.999)
	px := int32(offsetX+playerX*tileSize) - 1
	py := int32(offsetY+playerY*tileSize) - 1
	rl.DrawRectangle(px, py, markerSize, markerSize, rl.NewColor(60, 140, 220, 255))

	// Dessiner les ennemis sur la map du monde avec des points rouges
	for _, enemy := range g.Enemies {
		if enemy.IsDead {
			continue
		}

		// Convertir position monde → position map
		enemyX := enemy.X / float32(TileSize)
		enemyY := enemy.Y / float32(TileSize)
		ex := int32(offsetX + enemyX*tileSize)
		ey := int32(offsetY + enemyY*tileSize)

		// Dessiner un petit carré rouge (4×4 px)
		rl.DrawRectangle(ex, ey, 4, 4, rl.Red)
	}
}

func mapTileColor(tile TileType) rl.Color {
	switch tile {
	case TileSand:
		return rl.NewColor(220, 200, 130, 255)
	case TileGrass:
		return rl.NewColor(75, 140, 60, 255)
	case TileStone:
		return rl.NewColor(140, 140, 140, 255)
	case TileWater:
		return rl.NewColor(70, 110, 200, 255)
	case TileWood:
		return rl.NewColor(120, 90, 50, 255)
	case TileRoadA, TileRoadB, TileRoute80:
		return rl.NewColor(105, 105, 105, 255)
	default:
		return rl.NewColor(80, 100, 130, 255)
	}
}

func mapObjectColor(assetID int) rl.Color {
	switch assetID {
	case 31, 32, 33, 34:
		return rl.NewColor(40, 100, 40, 220)
	default:
		return rl.NewColor(180, 120, 50, 200)
	}
}

func drawBar(x, y, width, height, value, max int, fillColor, backColor rl.Color) {
	rl.DrawRectangle(int32(x), int32(y), int32(width), int32(height), backColor)
	if max > 0 && value > 0 {
		percent := float32(value) / float32(max)
		if percent > 1 {
			percent = 1
		}
		rl.DrawRectangle(int32(x), int32(y), int32(float32(width)*percent), int32(height), fillColor)
	}
	rl.DrawRectangleLines(int32(x), int32(y), int32(width), int32(height), rl.NewColor(220, 220, 220, 255))
}

func drawGreekPanel(x, y, width, height int, title string) {
	panel := rl.NewColor(24, 20, 14, 200)
	border := rl.NewColor(220, 190, 50, 255)
	accent := rl.NewColor(235, 210, 110, 255)

	rl.DrawRectangle(int32(x+10), int32(y+10), int32(width-20), int32(height-20), panel)
	rl.DrawRectangleLinesEx(rl.NewRectangle(float32(x+10), float32(y+10), float32(width-20), float32(height-20)), 2, border)

	rl.DrawRectangle(int32(x+16), int32(y+18), int32(width-32), 2, accent)
	rl.DrawRectangle(int32(x+16), int32(y+height-20), int32(width-32), 2, accent)

	rl.DrawText(title, int32(x+26), int32(y+26), 28, border)
}

func (g *Game) drawMenuBackgroundScreen() {
	if g.MenuBackground.ID != 0 {
		src := rl.NewRectangle(0, 0, float32(g.MenuBackground.Width), float32(g.MenuBackground.Height))
		dest := rl.NewRectangle(0, 0, ScreenWidth, ScreenHeight)
		origin := rl.NewVector2(0, 0)
		rl.DrawTexturePro(g.MenuBackground, src, dest, origin, 0, rl.White)
		rl.DrawRectangle(0, 0, ScreenWidth, ScreenHeight, rl.NewColor(0, 0, 0, 90))
	}
}

func (g *Game) DrawMainMenu() {
	g.drawMenuBackgroundScreen()
	drawGreekPanel(340, 160, 600, 360, "Tactifight")
	options := []string{"Démarrer", "Choisir une classe", "Quitter"}
	for i, opt := range options {
		color := rl.Gray
		if g.MenuIndex == i {
			color = rl.Gold
		}
		rl.DrawText(opt, 520, int32(240+60*i), 32, color)
	}
}

func (g *Game) DrawClassSelect() {
	drawOverlayPanel(220, 140, 840, 420, "Choix de classe")
	classes := []string{"Assassin", "Sentinelle", "Tank"}
	for i, class := range classes {
		color := rl.Gray
		if g.ClassIndex == i {
			color = rl.Gold
		}
		rl.DrawText(class, 520, int32(240+60*i), 32, color)
	}
	rl.DrawText("Entrée pour valider, Échap pour retourner", 320, 520, 18, rl.LightGray)
}

func (g *Game) DrawInventoryOverlay() {
	drawOverlayPanel(160, 100, 960, 520, "Inventaire")

	weaponRect, armorRect, potionRect, gridRects := inventoryOverlayRects()
	mouseX, mouseY := rl.GetMouseX(), rl.GetMouseY()

	// Afficher les équipements
	weaponHeader := "Arme"
	weaponTitle := "Aucune"
	weaponSubtitle := "Vide"
	weaponIcon := rl.Texture2D{}
	weaponValue := ""
	if g.Player.Equipment.Weapon != "" {
		if item, ok := entities.ItemsDB[g.Player.Equipment.Weapon]; ok {
			weaponTitle = item.Name
		}
		weaponIcon = g.ItemIcons[g.Player.Equipment.Weapon]
		totalAttack := g.Player.WeaponLevel + g.Player.WeaponBuffBonus
		if g.Player.WeaponBuffBonus > 0 {
			weaponValue = fmt.Sprintf("+%d ATK (+%d bonus)", totalAttack, g.Player.WeaponBuffBonus)
		} else {
			weaponValue = fmt.Sprintf("+%d ATK", g.Player.WeaponLevel)
		}
		weaponSubtitle = "Clic pour déséquiper"
	}
	drawEquipmentSlot(weaponRect, weaponHeader, weaponTitle, weaponSubtitle, weaponValue, weaponIcon, mouseX, mouseY)

	armorHeader := "Armure"
	armorTitle := "Aucune"
	armorSubtitle := "Vide"
	armorIcon := rl.Texture2D{}
	armorValue := ""
	if g.Player.Equipment.Armor != "" {
		if item, ok := entities.ItemsDB[g.Player.Equipment.Armor]; ok {
			armorTitle = item.Name
		}
		armorIcon = g.ItemIcons[g.Player.Equipment.Armor]
		armorValue = fmt.Sprintf("+%d DEF", g.Player.ArmorLevel)
		armorSubtitle = "Clic pour déséquiper"
	}
	drawEquipmentSlot(armorRect, armorHeader, armorTitle, armorSubtitle, armorValue, armorIcon, mouseX, mouseY)

	potionCount := countInventoryType(g.Player.Inventory, "heal") + countInventoryType(g.Player.Inventory, "mana") + countInventoryType(g.Player.Inventory, "strength") + countInventoryType(g.Player.Inventory, "poison")
	drawInventorySlot(potionRect, "Potions", fmt.Sprintf("%d disponibles", potionCount), mouseX, mouseY)

	rl.DrawText("Objets disponibles:", int32(gridRects[0].X), int32(gridRects[0].Y-28), 20, rl.NewColor(230, 220, 180, 255))
	groups := aggregateInventory(g.Player.Inventory)
	for i, slot := range gridRects {
		itemName := "Vide"
		itemKey := ""
		itemIcon := rl.Texture2D{}
		subtitle := ""
		if i < len(groups) {
			itemKey = groups[i].Key
			item, ok := entities.ItemsDB[itemKey]
			if ok {
				itemName = item.Name
				itemIcon = g.ItemIcons[itemKey]
			} else {
				itemName = entities.FormatTitle(itemKey)
			}
			subtitle = fmt.Sprintf("x%d", groups[i].Count)
		}
		renderInventoryGridSlotWithFlash(slot, itemName, subtitle, itemKey, itemIcon, mouseX, mouseY, i < len(groups), false, i < len(groups) && g.isFlashingRed(groups[i].FirstIndex))
	}

	// Afficher le tooltip si le curseur est sur un objet équipé
	if g.Player.Equipment.Weapon != "" && mouseOverRect(weaponRect, mouseX, mouseY) {
		g.DrawItemTooltip(g.Player.Equipment.Weapon, mouseX, mouseY)
	} else if g.Player.Equipment.Armor != "" && mouseOverRect(armorRect, mouseX, mouseY) {
		g.DrawItemTooltip(g.Player.Equipment.Armor, mouseX, mouseY)
	} else {
		// Afficher le tooltip si le curseur est sur un objet dans l'inventaire
		for i, slot := range gridRects {
			if i < len(groups) && mouseOverRect(slot, mouseX, mouseY) {
				g.DrawItemTooltip(groups[i].Key, mouseX, mouseY)
				break
			}
		}
	}

	rl.DrawText("Cliquez sur un objet pour l'utiliser ou l'équiper.", 200, 500, 18, rl.LightGray)
	rl.DrawText("Échap pour fermer.", 200, 520, 18, rl.LightGray)
}

func inventoryOverlayRects() (rl.Rectangle, rl.Rectangle, rl.Rectangle, []rl.Rectangle) {
	weaponRect := rl.Rectangle{X: 220, Y: 150, Width: 200, Height: 120}
	armorRect := rl.Rectangle{X: 470, Y: 150, Width: 200, Height: 120}
	potionRect := rl.Rectangle{X: 720, Y: 150, Width: 200, Height: 120}

	gridRects := make([]rl.Rectangle, 10)
	gridX := float32(200)
	gridY := float32(300)
	slotSize := float32(140)
	gap := float32(18)
	for i := 0; i < 10; i++ {
		col := i % 5
		row := i / 5
		gridRects[i] = rl.Rectangle{
			X:      gridX + float32(col)*(slotSize+gap),
			Y:      gridY + float32(row)*(slotSize+gap),
			Width:  slotSize,
			Height: slotSize,
		}
	}
	return weaponRect, armorRect, potionRect, gridRects
}

func drawInventorySlot(rect rl.Rectangle, title, value string, mouseX, mouseY int32) {
	bg := rl.NewColor(20, 24, 32, 220)
	border := rl.NewColor(220, 200, 80, 255)
	if mouseOverRect(rect, mouseX, mouseY) {
		border = rl.NewColor(120, 200, 255, 255)
	}
	rl.DrawRectangleRec(rect, bg)
	rl.DrawRectangleLinesEx(rect, 2, border)
	rl.DrawText(title, int32(rect.X+14), int32(rect.Y+14), 20, rl.NewColor(230, 220, 180, 255))
	rl.DrawText(value, int32(rect.X+14), int32(rect.Y+44), 18, rl.LightGray)
}

func drawEquipmentSlot(rect rl.Rectangle, header, title, subtitle, value string, iconTex rl.Texture2D, mouseX, mouseY int32) {
	bg := rl.NewColor(20, 24, 32, 220)
	border := rl.NewColor(220, 200, 80, 255)
	if mouseOverRect(rect, mouseX, mouseY) {
		border = rl.NewColor(120, 200, 255, 255)
	}
	rl.DrawRectangleRec(rect, bg)
	rl.DrawRectangleLinesEx(rect, 2, border)
	rl.DrawText(header, int32(rect.X+14), int32(rect.Y+14), 20, rl.NewColor(230, 220, 180, 255))

	if iconTex.ID != 0 {
		size := float32(68)
		src := rl.NewRectangle(0, 0, float32(iconTex.Width), float32(iconTex.Height))
		dst := rl.NewRectangle(rect.X+rect.Width/2-size/2, rect.Y+rect.Height/2-size/2-8, size, size)
		rl.DrawTexturePro(iconTex, src, dst, rl.NewVector2(0, 0), 0, rl.White)
		rl.DrawText(title, int32(rect.X+10), int32(rect.Y+rect.Height-48), 16, rl.LightGray)
		rl.DrawText(subtitle, int32(rect.X+10), int32(rect.Y+rect.Height-30), 14, rl.NewColor(170, 170, 170, 255))
		rl.DrawText(value, int32(rect.X+10), int32(rect.Y+rect.Height-14), 16, rl.NewColor(214, 208, 0, 255))
		return
	}

	rl.DrawText(title, int32(rect.X+14), int32(rect.Y+44), 18, rl.LightGray)
	if subtitle != "" {
		rl.DrawText(subtitle, int32(rect.X+14), int32(rect.Y+70), 16, rl.NewColor(170, 170, 170, 255))
	}
	if value != "" {
		rl.DrawText(value, int32(rect.X+14), int32(rect.Y+90), 16, rl.NewColor(214, 208, 0, 255))
	}
}

func renderInventoryGridSlot(rect rl.Rectangle, title, subtitle, _ string, iconTex rl.Texture2D, mouseX, mouseY int32, filled, selected bool) {
	renderInventoryGridSlotWithFlash(rect, title, subtitle, "", iconTex, mouseX, mouseY, filled, selected, false)
}

func renderInventoryGridSlotWithFlash(rect rl.Rectangle, title, subtitle, _ string, iconTex rl.Texture2D, mouseX, mouseY int32, filled, selected, flashingRed bool) {
	bg := rl.NewColor(18, 22, 28, 200)
	border := rl.NewColor(80, 80, 100, 255)
	textColor := rl.NewColor(170, 170, 170, 255)
	if !filled {
		textColor = rl.NewColor(110, 110, 120, 255)
	}
	if mouseOverRect(rect, mouseX, mouseY) || selected {
		border = rl.NewColor(120, 200, 255, 255)
	}
	if flashingRed {
		border = rl.NewColor(255, 50, 50, 255)
	}
	rl.DrawRectangleRec(rect, bg)
	rl.DrawRectangleLinesEx(rect, 2, border)

	if iconTex.ID != 0 {
		size := float32(72)
		src := rl.NewRectangle(0, 0, float32(iconTex.Width), float32(iconTex.Height))
		dst := rl.NewRectangle(rect.X+rect.Width/2-size/2, rect.Y+12, size, size)
		rl.DrawTexturePro(iconTex, src, dst, rl.NewVector2(0, 0), 0, rl.White)
		rl.DrawText(title, int32(rect.X+10), int32(rect.Y+rect.Height-26), 16, textColor)
		if subtitle != "" {
			rl.DrawText(subtitle, int32(rect.X+10), int32(rect.Y+rect.Height-12), 14, rl.NewColor(214, 208, 0, 255))
		}
		return
	}

	if title == "Vide" {
		rl.DrawText(title, int32(rect.X+10), int32(rect.Y+rect.Height/2-10), 16, textColor)
		return
	}

	text := title
	if len(text) > 18 {
		text = text[:18]
	}
	rl.DrawText(text, int32(rect.X+10), int32(rect.Y+rect.Height/2-20), 16, textColor)
	if subtitle != "" {
		rl.DrawText(subtitle, int32(rect.X+10), int32(rect.Y+rect.Height-22), 14, rl.NewColor(214, 208, 0, 255))
	}
}

func mouseOverRect(rect rl.Rectangle, mouseX, mouseY int32) bool {
	return mouseX >= int32(rect.X) && mouseX <= int32(rect.X+rect.Width) && mouseY >= int32(rect.Y) && mouseY <= int32(rect.Y+rect.Height)
}

func countInventoryType(inventory []string, typ string) int {
	count := 0
	for _, key := range inventory {
		item, ok := entities.ItemsDB[key]
		if ok && item.Type == typ {
			count++
		}
	}
	return count
}

func drawOverlayPanel(x, y, width, height int, title string) {
	drawGreekPanel(x, y, width, height, title)
}

func (g *Game) DrawShopOverlay() {
	drawOverlayPanel(160, 100, 960, 520, "Boutique")
	stock := systems.GetMerchantStock(g.CurrentMerchantName)
	_, _, _, gridRects := inventoryOverlayRects()
	mouseX, mouseY := rl.GetMouseX(), rl.GetMouseY()

	rl.DrawText("Objets disponibles:", int32(gridRects[0].X), int32(gridRects[0].Y-28), 20, rl.NewColor(230, 220, 180, 255))

	for i, slot := range gridRects {
		if i < len(stock) {
			entry := stock[i]
			item, ok := entities.ItemsDB[entry.ItemKey]
			name := entry.ItemKey
			itemIcon := rl.Texture2D{}
			if ok {
				name = item.Name
				itemIcon = g.ItemIcons[entry.ItemKey]
			}
			renderInventoryGridSlot(slot, name, fmt.Sprintf("%d or", entry.Price), entry.ItemKey, itemIcon, mouseX, mouseY, true, i == g.ShopIndex)
		} else {
			renderInventoryGridSlot(slot, "Vide", "", "", rl.Texture2D{}, mouseX, mouseY, false, false)
		}
	}

	// Afficher le tooltip si le curseur est sur un objet
	for i, slot := range gridRects {
		if i < len(stock) && mouseOverRect(slot, mouseX, mouseY) {
			g.DrawItemTooltip(stock[i].ItemKey, mouseX, mouseY)
			break
		}
	}

	rl.DrawText("Entrée pour acheter.", 200, int32(gridRects[len(gridRects)-1].Y+gridRects[len(gridRects)-1].Height+20), 18, rl.LightGray)
	rl.DrawText("A : quitter le marchand", 200, int32(gridRects[len(gridRects)-1].Y+gridRects[len(gridRects)-1].Height+40), 18, rl.LightGray)
}

func (g *Game) drawTokenHint() {
	tokenCount := 0
	for _, it := range g.Player.Inventory {
		if it == "jeton de combat" {
			tokenCount++
		}
	}
	msg := fmt.Sprintf("T - Échanger jetons de combat → or (%d jeton(s), %d or/u)", tokenCount, systems.TokenValue)
	c := rl.NewColor(255, 220, 60, 200)
	if tokenCount == 0 {
		c = rl.Gray
	}
	rl.DrawText(msg, 200, int32(ScreenHeight-46), 16, c)
}

func (g *Game) DrawSellOverlay() {
	drawOverlayPanel(160, 100, 960, 520, "Vendre")
	_, _, _, gridRects := inventoryOverlayRects()
	mouseX, mouseY := rl.GetMouseX(), rl.GetMouseY()

	rl.DrawText("Objets à vendre:", int32(gridRects[0].X), int32(gridRects[0].Y-28), 20, rl.NewColor(230, 220, 180, 255))

	for i, slot := range gridRects {
		if i < len(g.Player.Inventory) {
			itemKey := g.Player.Inventory[i]
			item, ok := entities.ItemsDB[itemKey]
			name := itemKey
			itemIcon := rl.Texture2D{}
			price := 0
			if ok {
				name = item.Name
				itemIcon = g.ItemIcons[itemKey]
				price = systems.GetSellPrice(itemKey)
			}
			renderInventoryGridSlot(slot, name, fmt.Sprintf("%d or", price), itemKey, itemIcon, mouseX, mouseY, true, i == g.SellIndex)
		} else {
			renderInventoryGridSlot(slot, "Vide", "", "", rl.Texture2D{}, mouseX, mouseY, false, false)
		}
	}

	// Afficher le tooltip si le curseur est sur un objet
	for i, slot := range gridRects {
		if i < len(g.Player.Inventory) && mouseOverRect(slot, mouseX, mouseY) {
			g.DrawItemTooltip(g.Player.Inventory[i], mouseX, mouseY)
			break
		}
	}

	rl.DrawText("Entrée pour vendre.", 200, int32(gridRects[len(gridRects)-1].Y+gridRects[len(gridRects)-1].Height+20), 18, rl.LightGray)
	rl.DrawText("A : quitter le marchand", 200, int32(gridRects[len(gridRects)-1].Y+gridRects[len(gridRects)-1].Height+40), 18, rl.LightGray)
}

func (g *Game) DrawForgeOverlay() {
	drawOverlayPanel(160, 100, 960, 520, "Forge")
	y := 150
	for i, recipe := range systems.ForgeRecipes {
		item, ok := entities.ItemsDB[recipe.ResultKey]
		name := recipe.ResultKey
		if ok {
			name = item.Name
		}
		rl.DrawText(fmt.Sprintf("%d) %s - %d or", i+1, name, recipe.GoldCost), 200, int32(y+30*i), 20, rl.RayWhite)
	}
	rl.DrawText("A : quitter le marchand", 200, int32(y+30*len(systems.ForgeRecipes)+40), 18, rl.LightGray)
}

func (g *Game) DrawBattle() {
	if g.Combat == nil {
		rl.DrawText("Aucun combat en cours.", 320, 340, 28, rl.Red)
		return
	}

	// Dessiner le fond Greek Sanctuary en plein écran
	if g.CombatBackground.ID != 0 {
		src := rl.NewRectangle(0, 0, float32(g.CombatBackground.Width), float32(g.CombatBackground.Height))
		dst := rl.NewRectangle(0, 0, ScreenWidth, ScreenHeight)
		rl.DrawTexturePro(g.CombatBackground, src, dst, rl.NewVector2(0, 0), 0, rl.White)
	}

	w := g.Combat
	title := fmt.Sprintf("Combat — Vague %d/%d", w.WaveIndex+1, w.TotalWaves)
	if w.Phase == systems.WavePhaseAllDone {
		title = fmt.Sprintf("Combat terminé (%d vague(s))", w.TotalWaves)
	} else if w.Phase == systems.WavePhaseBetweenWave {
		title = fmt.Sprintf("Vague %d/%d terminée — prochaine vague ?", w.WaveIndex, w.TotalWaves)
	}
	rl.DrawText(title, 120, 90, 28, rl.NewColor(255, 220, 120, 255))

	playerPanelX, playerPanelY := int32(120), int32(140)
	playerPanelW, playerPanelH := int32(360), int32(380)
	enemyPanelX, enemyPanelY := int32(800), int32(140)
	enemyPanelW := int32(360)

	playerCenterX := float32(playerPanelX + playerPanelW/2)
	playerCenterY := float32(ScreenHeight - 120)
	enemyCenterX := float32(enemyPanelX + enemyPanelW/2)
	enemyCenterY := float32(ScreenHeight - 120)

	// Player side
	rl.DrawText("Votre Héros", playerPanelX+20, playerPanelY+28, 24, rl.NewColor(220, 200, 120, 255))
	drawCombatPlayer(playerCenterX, playerCenterY)

	drawBar(int(playerPanelX+24), int(playerPanelY+250), 312, 20, g.Player.HP, g.Player.MaxHP, rl.NewColor(255, 90, 90, 255), rl.NewColor(60, 20, 20, 255))
	rl.DrawText(fmt.Sprintf("PV %d/%d", g.Player.HP, g.Player.MaxHP), playerPanelX+24, playerPanelY+278, 18, rl.RayWhite)
	drawBar(int(playerPanelX+24), int(playerPanelY+308), 312, 20, g.Player.Mana, g.Player.MaxMana, rl.NewColor(80, 130, 255, 255), rl.NewColor(20, 30, 80, 255))
	rl.DrawText(fmt.Sprintf("Mana %d/%d", g.Player.Mana, g.Player.MaxMana), playerPanelX+24, playerPanelY+336, 18, rl.RayWhite)

	// Enemy side
	if w.Phase == systems.WavePhaseInCombat && w.Current != nil {
		cs := w.Current
		if g.ActiveEnemy != nil {
			g.drawCombatEnemy(g.ActiveEnemy, enemyCenterX, enemyCenterY)
		} else {
			rl.DrawRectangleRounded(rl.NewRectangle(float32(enemyPanelX+80), float32(enemyPanelY+70), 200, 200), 0.2, 6, rl.NewColor(140, 50, 50, 255))
		}

		enemyColor := rl.RayWhite
		if cs.Enemy.HP <= cs.Enemy.MaxHP/4 {
			enemyColor = rl.NewColor(255, 120, 120, 255)
		}
		rl.DrawText(fmt.Sprintf("%s", cs.Enemy.Name), enemyPanelX+20, enemyPanelY+28, 24, enemyColor)
		drawBar(int(enemyPanelX+24), int(enemyPanelY+250), 312, 20, cs.Enemy.HP, cs.Enemy.MaxHP, rl.NewColor(220, 70, 70, 255), rl.NewColor(40, 15, 15, 255))
		rl.DrawText(fmt.Sprintf("PV %d/%d", cs.Enemy.HP, cs.Enemy.MaxHP), enemyPanelX+24, enemyPanelY+278, 18, rl.RayWhite)
	}

	if w.Phase == systems.WavePhaseInCombat && w.Current != nil {
		cs := w.Current
		hasSpells := len(g.Player.Skills) > 0
		mousePos := rl.GetMousePosition()
		mouseX := int32(mousePos.X)
		mouseY := int32(mousePos.Y)
		if cs.SubMenu == "" {
			buttons := getBattleActionRects(hasSpells)
			labels := getBattleActionLabels(hasSpells)
			for i, btn := range buttons {
				hisOver := mouseOverRect(btn, mouseX, mouseY)
				btnColor := rl.NewColor(42, 52, 78, 220)
				border := rl.NewColor(170, 170, 180, 140)
				textColor := rl.LightGray
				if hisOver {
					btnColor = rl.NewColor(70, 100, 170, 230)
					textColor = rl.White
				}
				rl.DrawRectangleRounded(btn, 0.18, 8, btnColor)
				rl.DrawRectangleRoundedLines(btn, 0.18, 8, border)
				rl.DrawText(labels[i], int32(btn.X+16), int32(btn.Y+12), 20, textColor)
			}
		} else {
			panelX := float32(playerPanelX)
			panelY := float32(playerPanelY + playerPanelH - 220)
			rl.DrawRectangleRounded(rl.NewRectangle(panelX, panelY, 360, 180), 0.18, 8, rl.NewColor(12, 16, 28, 210))
			rl.DrawRectangleRoundedLines(rl.NewRectangle(panelX, panelY, 360, 180), 0.18, 8, rl.NewColor(200, 200, 220, 120))
			title := "Choisissez"
			if cs.SubMenu == "spells" {
				title = "Sorts disponibles"
			} else if cs.SubMenu == "items" {
				title = "Objets disponibles"
			}
			rl.DrawText(title, int32(panelX+18), int32(panelY+22), 20, rl.NewColor(220, 220, 200, 255))
			list := []string{}
			groups := []inventoryGroup{}
			if cs.SubMenu == "spells" {
				list = g.Player.Skills
			} else if cs.SubMenu == "items" {
				groups = aggregateInventory(g.Player.Inventory)
				list = make([]string, len(groups))
				for i, group := range groups {
					if item, ok := entities.ItemsDB[group.Key]; ok {
						list[i] = fmt.Sprintf("%s x%d", item.Name, group.Count)
					} else {
						list[i] = fmt.Sprintf("%s x%d", entities.FormatTitle(group.Key), group.Count)
					}
				}
			}
			for i, entry := range list {
				rect := rl.NewRectangle(panelX+16, panelY+40+float32(i)*42, 328, 36)
				selected := i == g.MenuIndex
				hisOver := mouseOverRect(rect, mouseX, mouseY)
				btnColor := rl.NewColor(28, 34, 52, 220)
				if selected || hisOver {
					btnColor = rl.NewColor(62, 82, 132, 220)
				}
				rl.DrawRectangleRounded(rect, 0.15, 6, btnColor)
				rl.DrawRectangleRoundedLines(rect, 0.15, 6, rl.NewColor(180, 200, 220, 120))
				rl.DrawText(entry, int32(rect.X+12), int32(rect.Y+8), 18, rl.White)
			}
		}
	}

	// Combat log removed for a cleaner UI
}

func (g *Game) DrawItemTooltip(itemKey string, mouseX, mouseY int32) {
	item, exists := entities.ItemsDB[itemKey]
	if !exists {
		return
	}

	tooltipWidth := int32(220)
	tooltipHeight := int32(140)
	tooltipX := mouseX + 20
	tooltipY := mouseY - 60

	if tooltipX+tooltipWidth > ScreenWidth {
		tooltipX = mouseX - tooltipWidth - 20
	}
	if tooltipY < 0 {
		tooltipY = 10
	}
	if tooltipY+tooltipHeight > ScreenHeight {
		tooltipY = ScreenHeight - tooltipHeight - 10
	}

	bgColor := rl.NewColor(40, 40, 50, 240)
	borderColor := rl.NewColor(220, 200, 80, 255)
	rl.DrawRectangleRounded(rl.NewRectangle(float32(tooltipX), float32(tooltipY), float32(tooltipWidth), float32(tooltipHeight)), 0.1, 4, bgColor)
	rl.DrawRectangleRoundedLines(rl.NewRectangle(float32(tooltipX), float32(tooltipY), float32(tooltipWidth), float32(tooltipHeight)), 0.1, 4, borderColor)

	rl.DrawText(item.Name, tooltipX+10, tooltipY+10, 18, rl.NewColor(230, 220, 180, 255))
	rl.DrawText("Type: "+item.Type, tooltipX+10, tooltipY+34, 14, rl.LightGray)

	stats := []string{}
	switch item.Type {
	case "weapon":
		if w, ok := entities.WeaponDB[itemKey]; ok {
			stats = append(stats, fmt.Sprintf("Dégâts: %d", w.Attack))
			stats = append(stats, fmt.Sprintf("Effet: %s", strings.Title(w.Effect)))
			stats = append(stats, fmt.Sprintf("Niveau: %d", w.Tier))
		} else {
			stats = append(stats, fmt.Sprintf("Dégâts: %d", item.Effect))
		}
	case "armor":
		if a, ok := entities.ArmorDB[itemKey]; ok {
			stats = append(stats, fmt.Sprintf("Défense: %d", a.BonusDefense))
			stats = append(stats, fmt.Sprintf("PV bonus: +%d", a.BonusHP))
			stats = append(stats, fmt.Sprintf("Niveau: %d", a.Tier))
		} else {
			stats = append(stats, fmt.Sprintf("Défense: %d", item.Effect))
		}
	case "heal":
		stats = append(stats, fmt.Sprintf("Soin: %d PV", item.Effect))
		stats = append(stats, "Type: Consommable")
	case "mana":
		stats = append(stats, fmt.Sprintf("Mana: %d", item.Effect))
		stats = append(stats, "Type: Consommable")
	case "gear":
		if a, ok := entities.ArmorDB[itemKey]; ok {
			stats = append(stats, fmt.Sprintf("Défense: %d", a.BonusDefense))
			stats = append(stats, fmt.Sprintf("PV bonus: +%d", a.BonusHP))
			stats = append(stats, fmt.Sprintf("Niveau: %d", a.Tier))
		}
	default:
		stats = append(stats, fmt.Sprintf("Effet: %d", item.Effect))
	}

	for i, line := range stats {
		rl.DrawText(line, tooltipX+10, tooltipY+55+int32(i*16), 13, rl.NewColor(200, 200, 200, 255))
	}
}

func (g *Game) DrawPauseOverlay() {
	drawOverlayPanel(360, 220, 560, 280, "Pause")
	rl.DrawText("P : reprendre", 420, 295, 22, rl.RayWhite)
	rl.DrawText("Échap : quitter le jeu", 420, 330, 22, rl.NewColor(255, 100, 100, 255))
}

// DrawEnemies dessine tous les ennemis
func (g *Game) DrawEnemies() {
	for _, enemy := range g.Enemies {
		if enemy.IsDead {
			continue
		}

		// Vérifier si l'ennemi a des sprites d'animation
		if len(enemy.AnimMove) > 0 && enemy.FrameIndex < len(enemy.AnimMove) {
			// Utiliser les sprites du nécrom
			currentSprite := enemy.AnimMove[enemy.FrameIndex]

			// Scale pour rendre le nécrom plus grand que le joueur
			scale := float32(1.8) // 80% plus grand

			// Rectangle source (texture entière du sprite 160x128)
			src := rl.NewRectangle(0, 0, float32(currentSprite.Width), float32(currentSprite.Height))

			// Flip horizontal selon la direction
			if enemy.FacingLeft {
				// Inverser horizontalement en utilisant une largeur négative
				src.Width = -src.Width
			}

			// Rectangle destination avec scale appliqué
			dst := rl.NewRectangle(
				enemy.X,
				enemy.Y,
				float32(currentSprite.Width)*scale,
				float32(currentSprite.Height)*scale,
			)

			// Origine au centre pour un bon alignement
			origin := rl.NewVector2(dst.Width/2, dst.Height/2)

			// Dessiner le sprite du nécrom avec rl.DrawTexturePro
			rl.DrawTexturePro(currentSprite, src, dst, origin, 0, rl.White)
		} else {
			// Fallback : dessiner un rectangle rouge si pas de sprites
			scaledWidth := enemy.Width * enemy.Scale
			scaledHeight := enemy.Height * enemy.Scale
			rl.DrawRectangle(int32(enemy.X), int32(enemy.Y), int32(scaledWidth), int32(scaledHeight), rl.Red)
		}

		// Dessiner la barre de vie (ajustée pour le scale)
		barWidth := float32(30) * enemy.Scale
		barHeight := float32(4) * enemy.Scale
		barX := enemy.X
		barY := enemy.Y - 8*enemy.Scale

		// Fond de la barre
		rl.DrawRectangle(int32(barX), int32(barY), int32(barWidth), int32(barHeight), rl.NewColor(100, 0, 0, 255))

		// Vie actuelle
		healthPercent := float32(enemy.HP) / float32(enemy.MaxHP)
		healthWidth := barWidth * healthPercent
		rl.DrawRectangle(int32(barX), int32(barY), int32(healthWidth), int32(barHeight), rl.NewColor(200, 0, 0, 255))

		// Bordure de la barre
		rl.DrawRectangleLinesEx(rl.NewRectangle(float32(barX), float32(barY), float32(barWidth), float32(barHeight)), 1, rl.Black)
	}
}

func (g *Game) drawCombatEnemy(enemy *entities.Enemy, centerX, centerY float32) {
	if enemy == nil || len(enemy.CurrentAnim) == 0 {
		return
	}
	enemy.UpdateAnimation(rl.GetFrameTime()) // pour update (a faire pour toutes les anims que l'ennemi fera ) car action non loop
	currentSprite := enemy.CurrentAnim[enemy.FrameIndex%len(enemy.CurrentAnim)]
	src := rl.NewRectangle(0, 0, float32(currentSprite.Width), float32(currentSprite.Height))
	if enemy.FacingLeft {
		src.Width = -src.Width
	}
	drawScale := enemy.Scale * 1.45
	dst := rl.NewRectangle(centerX-float32(currentSprite.Width)*drawScale/2, centerY-float32(currentSprite.Height)*drawScale/2, float32(currentSprite.Width)*drawScale, float32(currentSprite.Height)*drawScale)
	origin := rl.NewVector2(0, 0)
	rl.DrawTexturePro(currentSprite, src, dst, origin, 0, rl.White)
}

func drawCombatPlayer(centerX, centerY float32) {
	// Corps plus grand et plus visible, sans ombre
	rl.DrawCircle(int32(centerX), int32(centerY+20), 62, rl.NewColor(235, 220, 190, 255))
	rl.DrawCircle(int32(centerX), int32(centerY-40), 34, rl.NewColor(210, 140, 100, 255))
	rl.DrawRectangle(int32(centerX-32), int32(centerY-16), 64, 48, rl.NewColor(180, 110, 80, 255))
	rl.DrawTriangle(
		rl.NewVector2(centerX-28, centerY-16),
		rl.NewVector2(centerX+28, centerY-16),
		rl.NewVector2(centerX, centerY+40),
		rl.NewColor(130, 80, 60, 255),
	)
	rl.DrawCircle(int32(centerX-20), int32(centerY-36), 10, rl.NewColor(90, 90, 100, 255))
	rl.DrawCircle(int32(centerX+20), int32(centerY-36), 10, rl.NewColor(90, 90, 100, 255))
}

func getBattleActionRects(hasSpells bool) []rl.Rectangle {
	buttonWidth := float32(180)
	buttonHeight := float32(44)
	buttonY := float32(220)
	count := 3
	if hasSpells {
		count = 4
	}
	rects := make([]rl.Rectangle, count)
	for i := 0; i < count; i++ {
		rects[i] = rl.Rectangle{X: 220 + float32(i)*200, Y: buttonY, Width: buttonWidth, Height: buttonHeight}
	}
	return rects
}

func getBattleActionLabels(hasSpells bool) []string {
	if hasSpells {
		return []string{"Attaque", "Sort", "Objet", "Fuir"}
	}
	return []string{"Attaque", "Objet", "Fuir"}
}
