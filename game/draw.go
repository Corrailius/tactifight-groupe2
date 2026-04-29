package game

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
	"tactifight/game/features/combat"
	"tactifight/game/features/crafting"
	"tactifight/game/features/merchant"
	"tactifight/game/io/rendering"
)

func (g *Game) DrawWorld() {
	rl.BeginMode2D(g.Camera)
	for y := 0; y < g.CurrentMap.Height; y++ {
		for x := 0; x < g.CurrentMap.Width; x++ {
			drawTile(x, y, g.CurrentMap.Tiles[y][x])
		}
	}
	g.drawWarps()
	g.drawNPCs()
	g.drawPlayer()
	rl.EndMode2D()
	g.DrawHUD()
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
		col := npc.Color.(rl.Color)
		rl.DrawRectangleRounded(
			rl.Rectangle{X: npc.X - 10, Y: npc.Y - 12, Width: 20, Height: 24},
			0.25, 8, col,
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

	rl.DrawRectangle(0, 0, rendering.ScreenWidth, 68, rl.NewColor(8, 10, 18, 230))
	rl.DrawLine(0, 68, rendering.ScreenWidth, 68, rl.NewColor(214, 208, 0, 180))
	rl.DrawText(fmt.Sprintf("TACTIFIGHT | %s | Étage %d", g.CurrentMap.Name, p.Etage), 18, 10, 22, rl.NewColor(214, 208, 0, 255))

	rendering.DrawBar(18, 42, 140, 14, p.HP, p.MaxHP, rl.NewColor(80, 200, 100, 255), rl.NewColor(40, 80, 50, 255))
	rl.DrawText(fmt.Sprintf("PV %d/%d", p.HP, p.MaxHP), 168, 44, 16, rl.RayWhite)

	rendering.DrawBar(280, 42, 120, 14, p.Mana, p.MaxMana, rl.NewColor(60, 120, 220, 255), rl.NewColor(30, 60, 110, 255))
	rl.DrawText(fmt.Sprintf("Mana %d/%d", p.Mana, p.MaxMana), 410, 44, 16, rl.RayWhite)

	rl.DrawText(fmt.Sprintf("Or %d", p.Gold), 560, 44, 16, rl.NewColor(214, 208, 0, 255))
	rl.DrawText(fmt.Sprintf("Cristaux %d  Minerais %d", p.Cristaux, p.Minerais), 650, 44, 16, rl.LightGray)
	rl.DrawText(fmt.Sprintf("Niv.%d  XP %d/%d", p.Level, p.XP, p.XPToNext), 920, 44, 16, rl.NewColor(200, 160, 255, 255))

	rl.DrawRectangle(0, rendering.ScreenHeight-72, rendering.ScreenWidth, 72, rl.NewColor(8, 10, 18, 235))
	rl.DrawLine(0, rendering.ScreenHeight-72, rendering.ScreenWidth, rendering.ScreenHeight-72, rl.NewColor(214, 208, 0, 180))
	if g.Interaction != "" {
		rl.DrawText(g.Interaction, 18, int32(rendering.ScreenHeight-62), 20, rl.NewColor(120, 200, 255, 255))
	}
	rl.DrawText(g.BottomMessage, 18, int32(rendering.ScreenHeight-36), 18, rl.RayWhite)
}

func (g *Game) DrawMainMenu() {
	rl.DrawRectangleGradientV(0, 0, rendering.ScreenWidth, rendering.ScreenHeight,
		rl.NewColor(8, 10, 18, 255), rl.NewColor(30, 20, 40, 255))
	for i := 0; i < 200; i++ {
		rl.DrawPixel(int32((i*73)%rendering.ScreenWidth), int32((i*41)%rendering.ScreenHeight), rl.NewColor(255, 255, 255, 180))
	}
	rl.DrawText("TACTIFIGHT", 390, 120, 72, rl.NewColor(214, 208, 0, 255))
	rl.DrawText("LES SABLES COSMIQUES", 360, 205, 34, rl.RayWhite)

	options := []string{"Continuer", "Nouvelle partie", "Quitter"}
	for i, label := range options {
		col := rl.LightGray
		prefix := "  "
		if i == g.MenuIndex {
			col = rl.NewColor(120, 200, 255, 255)
			prefix = "> "
		}
		rl.DrawText(prefix+label, 500, int32(330+i*70), 38, col)
	}
	rl.DrawText("Flèches : naviguer  |  Entrée : valider", 450, 590, 22, rl.Gray)
}

func (g *Game) DrawClassSelect() {
	rl.DrawRectangleGradientV(0, 0, rendering.ScreenWidth, rendering.ScreenHeight,
		rl.NewColor(8, 10, 18, 255), rl.NewColor(30, 20, 40, 255))
	rendering.DrawOverlayPanel("CHOISISSEZ VOTRE CLASSE")

	type classInfo struct {
		name string
		desc string
	}
	classes := []classInfo{
		{"Assassin", "80 PV  |  100 Mana  |  Initiative 150  — Attaque rapide, fragile"},
		{"Sentinelle", "100 PV  |  80 Mana  |  Initiative 125  — Équilibré"},
		{"Tank", "120 PV  |  70 Mana  |  Initiative 100  — Résistant, lent"},
	}
	for i, cl := range classes {
		col := rl.LightGray
		prefix := "  "
		if i == g.ClassIndex {
			col = rl.NewColor(120, 200, 255, 255)
			prefix = "> "
		}
		rl.DrawText(prefix+cl.name, 340, int32(240+i*80), 32, col)
		rl.DrawText(cl.desc, 380, int32(276+i*80), 18, rl.Fade(col, 0.7))
	}
	rl.DrawText("Flèches : choisir  |  Entrée : confirmer  |  Échap : retour", 340, 510, 20, rl.Gray)
}

func (g *Game) DrawInventoryOverlay() {
	p := &g.Player
	rendering.DrawOverlayPanel("INVENTAIRE")

	rl.DrawText(fmt.Sprintf("Classe : %s   Niv. %d", p.Class, p.Level), 350, 185, 22, rl.LightGray)
	rl.DrawText(fmt.Sprintf("Arme Niv.%d   Armure Niv.%d", p.WeaponLevel, p.ArmorLevel), 350, 212, 20, rl.LightGray)
	rl.DrawText(fmt.Sprintf("Équip. : [%s] [%s] [%s]",
		rendering.OrDash(p.Equipment.Head), rendering.OrDash(p.Equipment.Torso), rendering.OrDash(p.Equipment.Feet)),
		350, 236, 18, rl.NewColor(200, 160, 255, 255))
	rl.DrawText(fmt.Sprintf("Sorts  : %s", rendering.JoinStrings(p.Skills)), 350, 258, 18, rl.NewColor(160, 220, 255, 255))

	rl.DrawText(fmt.Sprintf("Inventaire (%d/%d)", len(p.Inventory), p.InventoryCapacity), 350, 290, 22, rl.RayWhite)
	for i, itm := range p.Inventory {
		col := rl.LightGray
		prefix := "  "
		if i == g.MenuIndex {
			col = rl.NewColor(120, 200, 255, 255)
			prefix = "> "
			rl.DrawRectangle(340, int32(316+i*30), 580, 28, rl.NewColor(30, 40, 70, 180))
		}
		rl.DrawText(fmt.Sprintf("%s%d. %s", prefix, i+1, itm), 350, int32(320+i*30), 20, col)
	}
	rl.DrawText("↑↓ naviguer  |  Entrée : utiliser  |  I/Q/Échap : fermer", 350, 540, 18, rl.Gray)
}

func (g *Game) DrawShopOverlay() {
	rendering.DrawOverlayPanel("MARCHAND")
	p := &g.Player
	rl.DrawText(fmt.Sprintf("Or : %d", p.Gold), 350, 190, 24, rl.NewColor(214, 208, 0, 255))

	for i, entry := range merchant.MerchantStock {
		col := rl.LightGray
		prefix := "  "
		if i == g.ShopIndex {
			col = rl.NewColor(120, 200, 255, 255)
			prefix = "> "
			rl.DrawRectangle(340, int32(228+i*38), 580, 34, rl.NewColor(30, 40, 70, 180))
		}
		rl.DrawText(
			fmt.Sprintf("%s%d. %-30s %d or", prefix, i+1, entry.ItemKey, entry.Price),
			350, int32(232+i*38), 20, col,
		)
	}
	rl.DrawText("↑↓ naviguer  |  Entrée : acheter  |  Q/Échap : fermer", 350, 545, 18, rl.Gray)
}

func (g *Game) DrawForgeOverlay() {
	rendering.DrawOverlayPanel("FORGE")
	p := &g.Player
	rl.DrawText(fmt.Sprintf("Or : %d   Cristaux : %d   Minerais : %d", p.Gold, p.Cristaux, p.Minerais),
		350, 190, 20, rl.LightGray)

	rl.DrawText("Recettes :", 350, 218, 22, rl.RayWhite)
	for i, r := range crafting.ForgeRecipes {
		col := rl.LightGray
		prefix := "  "
		if i == g.ForgeIndex {
			col = rl.NewColor(120, 200, 255, 255)
			prefix = "> "
			rl.DrawRectangle(340, int32(244+i*36), 580, 32, rl.NewColor(30, 40, 70, 180))
		}
		rl.DrawText(
			fmt.Sprintf("%s%d. %-24s (%d or)  mat: %s",
				prefix, i+1, r.ResultKey, r.GoldCost, rendering.JoinStrings(r.Materials)),
			350, int32(248+i*36), 18, col,
		)
	}

	rl.DrawText("────────────────────────────────", 350, 398, 18, rl.DarkGray)
	rl.DrawText(fmt.Sprintf("1 - Upgrade arme   (35 or + 2 cristaux)  Niv.%d", p.WeaponLevel), 350, 416, 18, rl.LightGray)
	rl.DrawText(fmt.Sprintf("2 - Upgrade armure (35 or + 2 minerais)  Niv.%d", p.ArmorLevel), 350, 440, 18, rl.LightGray)
	rl.DrawText("3 - Réparation complète (20 or)", 350, 464, 18, rl.LightGray)
	rl.DrawText("↑↓ recettes  |  Entrée : fabriquer  |  1/2/3 : upgrade  |  Q/Échap : fermer", 350, 540, 16, rl.Gray)
}

func (g *Game) DrawPauseOverlay() {
	rl.DrawRectangle(0, 0, rendering.ScreenWidth, rendering.ScreenHeight, rl.NewColor(0, 0, 0, 140))
	rendering.DrawOverlayPanel("PAUSE")
	rl.DrawText("P ou Échap pour reprendre", 480, 360, 28, rl.RayWhite)
}

func (g *Game) DrawBattle() {
	if g.Combat == nil {
		return
	}
	cs := g.Combat
	p := cs.Player

	rl.DrawRectangleGradientV(0, 0, rendering.ScreenWidth, rendering.ScreenHeight,
		rl.NewColor(18, 12, 18, 255), rl.NewColor(55, 30, 25, 255))
	rl.DrawText("TACTIFIGHT — COMBAT", 420, 30, 42, rl.NewColor(214, 208, 0, 255))

	rl.DrawRectangleRounded(rl.Rectangle{X: 60, Y: 110, Width: 380, Height: 260}, 0.05, 8, rl.NewColor(15, 18, 30, 220))
	rl.DrawText(p.Name, 80, 130, 28, rl.RayWhite)
	rl.DrawText(p.Class, 80, 160, 18, rl.LightGray)
	rendering.DrawBar(80, 188, 300, 18, p.HP, p.MaxHP, rl.NewColor(80, 200, 100, 255), rl.NewColor(40, 80, 50, 255))
	rl.DrawText(fmt.Sprintf("PV %d/%d", p.HP, p.MaxHP), 80, 210, 16, rl.LightGray)
	rendering.DrawBar(80, 232, 300, 18, p.Mana, p.MaxMana, rl.NewColor(60, 120, 220, 255), rl.NewColor(30, 60, 110, 255))
	rl.DrawText(fmt.Sprintf("Mana %d/%d", p.Mana, p.MaxMana), 80, 254, 16, rl.LightGray)
	rl.DrawText(fmt.Sprintf("Niv.%d  Arme Niv.%d  Armure Niv.%d", p.Level, p.WeaponLevel, p.ArmorLevel), 80, 278, 16, rl.LightGray)
	if p.PoisonTurns > 0 {
		rl.DrawText(fmt.Sprintf("☠️ Empoisonné (%d tours)", p.PoisonTurns), 80, 302, 16, rl.NewColor(160, 240, 100, 255))
	}

	en := &cs.Enemy
	rl.DrawRectangleRounded(rl.Rectangle{X: 840, Y: 110, Width: 380, Height: 260}, 0.05, 8, rl.NewColor(15, 18, 30, 220))
	rl.DrawText(en.Name, 860, 130, 28, rl.NewColor(255, 120, 120, 255))
	rendering.DrawBar(860, 168, 300, 18, en.HP, en.MaxHP, rl.NewColor(220, 70, 70, 255), rl.NewColor(100, 30, 30, 255))
	rl.DrawText(fmt.Sprintf("PV %d/%d", en.HP, en.MaxHP), 860, 190, 16, rl.LightGray)
	rl.DrawText(fmt.Sprintf("ATK %d  DEF %d", en.Attack, en.Defense), 860, 214, 16, rl.LightGray)
	if en.PoisonTurns > 0 {
		rl.DrawText(fmt.Sprintf("☠️ Empoisonné (%d tours)", en.PoisonTurns), 860, 238, 16, rl.NewColor(160, 240, 100, 255))
	}

	rl.DrawRectangleRounded(rl.Rectangle{X: 60, Y: 400, Width: 380, Height: 200}, 0.04, 8, rl.NewColor(8, 10, 18, 230))
	switch cs.SubMenu {
	case "spell":
		rendering.DrawSubMenu("SORTS", cs.SpellIndex, g.Player.Skills)
	case "item":
		rendering.DrawSubMenu("INVENTAIRE", cs.ItemIndex, g.Player.Inventory)
	default:
		actions := []string{"⚔️  Attaquer", "🔮  Lancer un sort", "🎒  Utiliser un objet", "🏃  Fuir"}
		for i, a := range actions {
			col := rl.LightGray
			if i == cs.ActionIndex {
				col = rl.NewColor(120, 200, 255, 255)
				rl.DrawRectangle(60, int32(412+i*44), 380, 40, rl.NewColor(30, 40, 70, 180))
			}
			rl.DrawText(a, 80, int32(418+i*44), 22, col)
		}
	}

	rl.DrawRectangleRounded(rl.Rectangle{X: 460, Y: 400, Width: 760, Height: 200}, 0.04, 8, rl.NewColor(8, 10, 18, 230))
	for i, line := range cs.Log {
		rl.DrawText(line, 480, int32(412+i*22), 18, rl.RayWhite)
	}

	switch cs.Phase {
	case combat.PhaseVictory:
		rendering.DrawPhaseOverlay("🏆 VICTOIRE !", rl.NewColor(40, 160, 60, 200), "Appuie sur Entrée pour continuer")
	case combat.PhaseDefeat:
		rendering.DrawPhaseOverlay("💀 DÉFAITE", rl.NewColor(160, 40, 40, 200), "Appuie sur Entrée pour ressusciter")
	case combat.PhaseFled:
		rendering.DrawPhaseOverlay("🏃 FUITE !", rl.NewColor(40, 80, 160, 200), "")
	}
}

func drawTile(tx, ty int, tile TileType) {
	x, y := int32(tx*TileSize), int32(ty*TileSize)
	switch tile {
	case TileSand:
		rl.DrawRectangle(x, y, TileSize, TileSize, rl.NewColor(188, 162, 92, 255))
		rl.DrawPixel(x+6, y+8, rl.NewColor(210, 190, 120, 255))
	case TileMetal:
		rl.DrawRectangle(x, y, TileSize, TileSize, rl.NewColor(88, 96, 116, 255))
		rl.DrawLine(x, y+16, x+TileSize, y+16, rl.NewColor(120, 128, 150, 255))
		rl.DrawLine(x+16, y, x+16, y+TileSize, rl.NewColor(120, 128, 150, 255))
	case TileWall:
		rl.DrawRectangle(x, y, TileSize, TileSize, rl.NewColor(56, 42, 68, 255))
		rl.DrawRectangle(x+4, y+4, TileSize-8, TileSize-8, rl.NewColor(76, 58, 90, 255))
	case TileEnergy:
		rl.DrawRectangle(x, y, TileSize, TileSize, rl.NewColor(40, 120, 210, 255))
		rl.DrawCircle(x+8, y+10, 2, rl.NewColor(120, 220, 255, 200))
	case TileCrystal:
		rl.DrawRectangle(x, y, TileSize, TileSize, rl.NewColor(112, 88, 54, 255))
		rl.DrawTriangle(
			rl.Vector2{X: float32(x + 12), Y: float32(y + 24)},
			rl.Vector2{X: float32(x + 16), Y: float32(y + 6)},
			rl.Vector2{X: float32(x + 22), Y: float32(y + 24)},
			rl.NewColor(120, 255, 220, 255),
		)
	case TileDanger:
		rl.DrawRectangle(x, y, TileSize, TileSize, rl.NewColor(154, 126, 62, 255))
		rl.DrawCircle(x+16, y+16, 5, rl.NewColor(220, 90, 90, 180))
	case TilePad:
		rl.DrawRectangle(x, y, TileSize, TileSize, rl.NewColor(70, 82, 100, 255))
		rl.DrawCircleLines(x+16, y+16, 8, rl.NewColor(100, 200, 255, 255))
	case TileRoad:
		rl.DrawRectangle(x, y, TileSize, TileSize, rl.NewColor(160, 142, 90, 255))
		rl.DrawLine(x, y+16, x+TileSize, y+16, rl.NewColor(190, 175, 120, 255))
	default:
		rl.DrawRectangle(x, y, TileSize, TileSize, rl.Black)
	}
}
