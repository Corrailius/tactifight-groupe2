package game

import (
	"fmt"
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

	g.drawWarps()
	g.drawNPCs()
	g.drawPlayer()
	rl.EndMode2D()
	g.DrawHUD()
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

// --- le reste de ton ancien draw.go inchangé ---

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

func (g *Game) DrawHUD() {
	p := &g.Player

	rl.DrawRectangle(0, 0, ScreenWidth, 68, rl.NewColor(8, 10, 18, 230))
	rl.DrawLine(0, 68, ScreenWidth, 68, rl.NewColor(214, 208, 0, 180))
	rl.DrawText(fmt.Sprintf("TACTIFIGHT | %s | Étage %d", g.CurrentMap.Name, p.Etage), 18, 10, 22, rl.NewColor(214, 208, 0, 255))

	drawBar(18, 42, 140, 14, p.HP, p.MaxHP, rl.NewColor(80, 200, 100, 255), rl.NewColor(40, 80, 50, 255))
	rl.DrawText(fmt.Sprintf("PV %d/%d", p.HP, p.MaxHP), 168, 44, 16, rl.RayWhite)

	drawBar(280, 42, 120, 14, p.Mana, p.MaxMana, rl.NewColor(60, 120, 220, 255), rl.NewColor(30, 60, 110, 255))
	rl.DrawText(fmt.Sprintf("Mana %d/%d", p.Mana, p.MaxMana), 410, 44, 16, rl.RayWhite)

	rl.DrawText(fmt.Sprintf("Or %d", p.Gold), 560, 44, 16, rl.NewColor(214, 208, 0, 255))
	rl.DrawText(fmt.Sprintf("Cristaux %d  Minerais %d", p.Cristaux, p.Minerais), 650, 44, 16, rl.LightGray)
	rl.DrawText(fmt.Sprintf("Niv.%d  XP %d/%d", p.Level, p.XP, p.XPToNext), 920, 44, 16, rl.NewColor(200, 160, 255, 255))

	rl.DrawRectangle(0, ScreenHeight-72, ScreenWidth, 72, rl.NewColor(8, 10, 18, 235))
	rl.DrawLine(0, ScreenHeight-72, ScreenWidth, ScreenHeight-72, rl.NewColor(214, 208, 0, 180))
	if g.Interaction != "" {
		rl.DrawText(g.Interaction, 18, int32(ScreenHeight-62), 20, rl.NewColor(120, 200, 255, 255))
	}
	rl.DrawText("WASD:déplacer  E:interagir  I:inventaire  Échap:pause", 18, int32(ScreenHeight-36), 18, rl.Gray)
	rl.DrawText(g.BottomMessage, 18, int32(ScreenHeight-36), 18, rl.RayWhite)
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

func drawOverlayPanel(x, y, width, height int, title string) {
	rl.DrawRectangle(int32(x), int32(y), int32(width), int32(height), rl.NewColor(12, 14, 22, 220))
	rl.DrawRectangleLines(int32(x), int32(y), int32(width), int32(height), rl.NewColor(214, 208, 0, 255))
	rl.DrawText(title, int32(x+18), int32(y+18), 24, rl.NewColor(214, 208, 0, 255))
}

func (g *Game) DrawMainMenu() {
	drawOverlayPanel(340, 160, 600, 360, "Tactifight")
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
	y := 150
	if len(g.Player.Inventory) == 0 {
		rl.DrawText("Inventaire vide.", 200, int32(y), 22, rl.LightGray)
		return
	}
	for i, item := range g.Player.Inventory {
		rl.DrawText(item, 200, int32(y+30*i), 20, rl.RayWhite)
	}
}

func (g *Game) DrawShopOverlay() {
	drawOverlayPanel(160, 100, 960, 520, "Boutique")
	y := 150
	for i, entry := range systems.MerchantStock {
		item, ok := entities.ItemsDB[entry.ItemKey]
		name := entry.ItemKey
		if ok {
			name = item.Name
		}
		rl.DrawText(fmt.Sprintf("%d) %s - %d or", i+1, name, entry.Price), 200, int32(y+30*i), 20, rl.RayWhite)
	}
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
}

func (g *Game) DrawBattle() {
	if g.Combat == nil {
		rl.DrawText("Aucun combat en cours.", 320, 340, 28, rl.Red)
		return
	}
	drawOverlayPanel(100, 80, 1080, 560, "Combat")
	rl.DrawText(fmt.Sprintf("Joueur : %d/%d PV  Mana : %d/%d", g.Player.HP, g.Player.MaxHP, g.Player.Mana, g.Player.MaxMana), 140, 130, 20, rl.RayWhite)
	rl.DrawText(fmt.Sprintf("Ennemi : %s - %d/%d PV", g.Combat.Enemy.Name, g.Combat.Enemy.HP, g.Combat.Enemy.MaxHP), 140, 160, 20, rl.RayWhite)
	for i, msg := range g.Combat.Log {
		rl.DrawText(msg, 140, int32(220+28*i), 20, rl.LightGray)
	}
}

func (g *Game) DrawPauseOverlay() {
	drawOverlayPanel(360, 220, 560, 280, "Pause")
	rl.DrawText("Appuyez sur Échap pour reprendre.", 420, 310, 22, rl.RayWhite)
}
