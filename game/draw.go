package game

// This file contains all Draw* methods for the Game type.
// They are defined here (same package as game.go) so they can access
// all Game fields directly without any import cycle.
//
// Split across logical sections:
//   - DrawWorld / DrawHUD / tiles / NPCs / player
//   - DrawMainMenu / DrawClassSelect / DrawPauseOverlay
//   - DrawInventoryOverlay / DrawShopOverlay / DrawForgeOverlay
//   - DrawBattle

import (
	"fmt"

	"tactifight/systems"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// ═══════════════════════════════════════════════════════════════
//  WORLD
// ═══════════════════════════════════════════════════════════════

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

// ── HUD ───────────────────────────────────────────────────────

func (g *Game) DrawHUD() {
	p := &g.Player

	// Top bar
	rl.DrawRectangle(0, 0, ScreenWidth, 68, rl.NewColor(8, 10, 18, 230))
	rl.DrawLine(0, 68, ScreenWidth, 68, rl.NewColor(214, 208, 0, 180))
	rl.DrawText(fmt.Sprintf("TACTIFIGHT | %s | Étage %d", g.CurrentMap.Name, p.Etage), 18, 10, 22, rl.NewColor(214, 208, 0, 255))

	// HP bar
	drawBar(18, 42, 140, 14, p.HP, p.MaxHP, rl.NewColor(80, 200, 100, 255), rl.NewColor(40, 80, 50, 255))
	rl.DrawText(fmt.Sprintf("PV %d/%d", p.HP, p.MaxHP), 168, 44, 16, rl.RayWhite)

	// Mana bar
	drawBar(280, 42, 120, 14, p.Mana, p.MaxMana, rl.NewColor(60, 120, 220, 255), rl.NewColor(30, 60, 110, 255))
	rl.DrawText(fmt.Sprintf("Mana %d/%d", p.Mana, p.MaxMana), 410, 44, 16, rl.RayWhite)

	rl.DrawText(fmt.Sprintf("Or %d", p.Gold), 560, 44, 16, rl.NewColor(214, 208, 0, 255))
	rl.DrawText(fmt.Sprintf("Cristaux %d  Minerais %d", p.Cristaux, p.Minerais), 650, 44, 16, rl.LightGray)
	rl.DrawText(fmt.Sprintf("Niv.%d  XP %d/%d", p.Level, p.XP, p.XPToNext), 920, 44, 16, rl.NewColor(200, 160, 255, 255))

	// Bottom message bar
	rl.DrawRectangle(0, ScreenHeight-72, ScreenWidth, 72, rl.NewColor(8, 10, 18, 235))
	rl.DrawLine(0, ScreenHeight-72, ScreenWidth, ScreenHeight-72, rl.NewColor(214, 208, 0, 180))
	if g.Interaction != "" {
		rl.DrawText(g.Interaction, 18, int32(ScreenHeight-62), 20, rl.NewColor(120, 200, 255, 255))
	}
	rl.DrawText("WASD:déplacer  E:interagir  I:inventaire  Échap:pause", 18, int32(ScreenHeight-36), 18, rl.Gray)
	rl.DrawText(g.BottomMessage, 18, int32(ScreenHeight-36), 18, rl.RayWhite)
}

// ═══════════════════════════════════════════════════════════════
//  MAIN MENU
// ═══════════════════════════════════════════════════════════════

func (g *Game) DrawMainMenu() {
	rl.DrawRectangleGradientV(0, 0, ScreenWidth, ScreenHeight,
		rl.NewColor(8, 10, 18, 255), rl.NewColor(30, 20, 40, 255))
	// Starfield
	for i := 0; i < 200; i++ {
		rl.DrawPixel(int32((i*73)%ScreenWidth), int32((i*41)%ScreenHeight), rl.NewColor(255, 255, 255, 180))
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

// ═══════════════════════════════════════════════════════════════
//  CLASS SELECT
// ═══════════════════════════════════════════════════════════════

func (g *Game) DrawClassSelect() {
	rl.DrawRectangleGradientV(0, 0, ScreenWidth, ScreenHeight,
		rl.NewColor(8, 10, 18, 255), rl.NewColor(30, 20, 40, 255))
	drawOverlayPanel("CHOISISSEZ VOTRE CLASSE")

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

// ═══════════════════════════════════════════════════════════════
//  OVERLAYS  (rendered on top of the world)
// ═══════════════════════════════════════════════════════════════

func (g *Game) DrawInventoryOverlay() {
	p := &g.Player
	drawOverlayPanel("INVENTAIRE")

	rl.DrawText(fmt.Sprintf("Classe : %s   Niv. %d", p.Class, p.Level), 350, 185, 22, rl.LightGray)
	rl.DrawText(fmt.Sprintf("Arme Niv.%d   Armure Niv.%d", p.WeaponLevel, p.ArmorLevel), 350, 212, 20, rl.LightGray)
	rl.DrawText(fmt.Sprintf("Équip. : [%s] [%s] [%s]",
		orDash(p.Equipment.Head), orDash(p.Equipment.Torso), orDash(p.Equipment.Feet)),
		350, 236, 18, rl.NewColor(200, 160, 255, 255))
	rl.DrawText(fmt.Sprintf("Sorts  : %s", joinStrings(p.Skills)), 350, 258, 18, rl.NewColor(160, 220, 255, 255))

	rl.DrawText(fmt.Sprintf("Inventaire (%d/%d)", len(p.Inventory), p.InventoryCapacity), 350, 290, 22, rl.RayWhite)
	for i, item := range p.Inventory {
		col := rl.LightGray
		prefix := "  "
		if i == g.MenuIndex {
			col = rl.NewColor(120, 200, 255, 255)
			prefix = "> "
			rl.DrawRectangle(340, int32(316+i*30), 580, 28, rl.NewColor(30, 40, 70, 180))
		}
		rl.DrawText(fmt.Sprintf("%s%d. %s", prefix, i+1, item), 350, int32(320+i*30), 20, col)
	}
	rl.DrawText("↑↓ naviguer  |  Entrée : utiliser  |  I/Q/Échap : fermer", 350, 540, 18, rl.Gray)
}

func (g *Game) DrawShopOverlay() {
	drawOverlayPanel("MARCHAND")
	p := &g.Player
	rl.DrawText(fmt.Sprintf("Or : %d", p.Gold), 350, 190, 24, rl.NewColor(214, 208, 0, 255))

	for i, entry := range systems.MerchantStock {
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
	drawOverlayPanel("FORGE")
	p := &g.Player
	rl.DrawText(fmt.Sprintf("Or : %d   Cristaux : %d   Minerais : %d", p.Gold, p.Cristaux, p.Minerais),
		350, 190, 20, rl.LightGray)

	rl.DrawText("Recettes :", 350, 218, 22, rl.RayWhite)
	for i, r := range systems.ForgeRecipes {
		col := rl.LightGray
		prefix := "  "
		if i == g.ForgeIndex {
			col = rl.NewColor(120, 200, 255, 255)
			prefix = "> "
			rl.DrawRectangle(340, int32(244+i*36), 580, 32, rl.NewColor(30, 40, 70, 180))
		}
		rl.DrawText(
			fmt.Sprintf("%s%d. %-24s (%d or)  mat: %s",
				prefix, i+1, r.ResultKey, r.GoldCost, joinStrings(r.Materials)),
			350, int32(248+i*36), 18, col,
		)
	}

	// Weapon / armor upgrades
	rl.DrawText("────────────────────────────────", 350, 398, 18, rl.DarkGray)
	rl.DrawText(fmt.Sprintf("1 - Upgrade arme   (35 or + 2 cristaux)  Niv.%d", p.WeaponLevel), 350, 416, 18, rl.LightGray)
	rl.DrawText(fmt.Sprintf("2 - Upgrade armure (35 or + 2 minerais)  Niv.%d", p.ArmorLevel), 350, 440, 18, rl.LightGray)
	rl.DrawText("3 - Réparation complète (20 or)", 350, 464, 18, rl.LightGray)
	rl.DrawText("↑↓ recettes  |  Entrée : fabriquer  |  1/2/3 : upgrade  |  Q/Échap : fermer", 350, 540, 16, rl.Gray)
}

func (g *Game) DrawPauseOverlay() {
	rl.DrawRectangle(0, 0, ScreenWidth, ScreenHeight, rl.NewColor(0, 0, 0, 140))
	drawOverlayPanel("PAUSE")
	rl.DrawText("P ou Échap pour reprendre", 480, 360, 28, rl.RayWhite)
}

// ═══════════════════════════════════════════════════════════════
//  BATTLE SCREEN
// ═══════════════════════════════════════════════════════════════

func (g *Game) DrawBattle() {
	if g.Combat == nil {
		return
	}
	cs := g.Combat
	p := cs.Player

	rl.DrawRectangleGradientV(0, 0, ScreenWidth, ScreenHeight,
		rl.NewColor(18, 12, 18, 255), rl.NewColor(55, 30, 25, 255))
	rl.DrawText("TACTIFIGHT — COMBAT", 420, 30, 42, rl.NewColor(214, 208, 0, 255))

	// ── Player card ──
	rl.DrawRectangleRounded(rl.Rectangle{X: 60, Y: 110, Width: 380, Height: 260}, 0.05, 8, rl.NewColor(15, 18, 30, 220))
	rl.DrawText(p.Name, 80, 130, 28, rl.RayWhite)
	rl.DrawText(p.Class, 80, 160, 18, rl.LightGray)
	drawBar(80, 188, 300, 18, p.HP, p.MaxHP, rl.NewColor(80, 200, 100, 255), rl.NewColor(40, 80, 50, 255))
	rl.DrawText(fmt.Sprintf("PV %d/%d", p.HP, p.MaxHP), 80, 210, 16, rl.LightGray)
	drawBar(80, 232, 300, 18, p.Mana, p.MaxMana, rl.NewColor(60, 120, 220, 255), rl.NewColor(30, 60, 110, 255))
	rl.DrawText(fmt.Sprintf("Mana %d/%d", p.Mana, p.MaxMana), 80, 254, 16, rl.LightGray)
	rl.DrawText(fmt.Sprintf("Niv.%d  Arme Niv.%d  Armure Niv.%d", p.Level, p.WeaponLevel, p.ArmorLevel), 80, 278, 16, rl.LightGray)
	if p.PoisonTurns > 0 {
		rl.DrawText(fmt.Sprintf("☠️ Empoisonné (%d tours)", p.PoisonTurns), 80, 302, 16, rl.NewColor(160, 240, 100, 255))
	}

	// ── Enemy card ──
	en := &cs.Enemy
	rl.DrawRectangleRounded(rl.Rectangle{X: 840, Y: 110, Width: 380, Height: 260}, 0.05, 8, rl.NewColor(15, 18, 30, 220))
	rl.DrawText(en.Name, 860, 130, 28, rl.NewColor(255, 120, 120, 255))
	drawBar(860, 168, 300, 18, en.HP, en.MaxHP, rl.NewColor(220, 70, 70, 255), rl.NewColor(100, 30, 30, 255))
	rl.DrawText(fmt.Sprintf("PV %d/%d", en.HP, en.MaxHP), 860, 190, 16, rl.LightGray)
	rl.DrawText(fmt.Sprintf("ATK %d  DEF %d", en.Attack, en.Defense), 860, 214, 16, rl.LightGray)
	if en.PoisonTurns > 0 {
		rl.DrawText(fmt.Sprintf("☠️ Empoisonné (%d tours)", en.PoisonTurns), 860, 238, 16, rl.NewColor(160, 240, 100, 255))
	}

	// ── Action menu ──
	rl.DrawRectangleRounded(rl.Rectangle{X: 60, Y: 400, Width: 380, Height: 200}, 0.04, 8, rl.NewColor(8, 10, 18, 230))
	switch cs.SubMenu {
	case "spell":
		drawSubMenu("SORTS", cs.SpellIndex, g.Player.Skills)
	case "item":
		drawSubMenu("INVENTAIRE", cs.ItemIndex, g.Player.Inventory)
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

	// ── Battle log ──
	rl.DrawRectangleRounded(rl.Rectangle{X: 460, Y: 400, Width: 760, Height: 200}, 0.04, 8, rl.NewColor(8, 10, 18, 230))
	for i, line := range cs.Log {
		rl.DrawText(line, 480, int32(412+i*22), 18, rl.RayWhite)
	}

	// ── Phase overlays ──
	switch cs.Phase {
	case systems.PhaseVictory:
		drawPhaseOverlay("🏆 VICTOIRE !", rl.NewColor(40, 160, 60, 200), "Appuie sur Entrée pour continuer")
	case systems.PhaseDefeat:
		drawPhaseOverlay("💀 DÉFAITE", rl.NewColor(160, 40, 40, 200), "Appuie sur Entrée pour ressusciter")
	case systems.PhaseFled:
		drawPhaseOverlay("🏃 FUITE !", rl.NewColor(40, 80, 160, 200), "")
	}
}

// ═══════════════════════════════════════════════════════════════
//  SHARED DRAW HELPERS
// ═══════════════════════════════════════════════════════════════

func drawBar(x, y, w, h int32, cur, max int, fill, bg rl.Color) {
	rl.DrawRectangle(x, y, w, h, bg)
	if max > 0 {
		filled := int32(float32(cur) / float32(max) * float32(w))
		if filled < 0 {
			filled = 0
		}
		rl.DrawRectangle(x, y, filled, h, fill)
	}
	rl.DrawRectangleLines(x, y, w, h, rl.Fade(rl.White, 0.2))
}

func drawOverlayPanel(title string) {
	rl.DrawRectangle(0, 0, ScreenWidth, ScreenHeight, rl.NewColor(0, 0, 0, 120))
	rl.DrawRectangleRounded(rl.Rectangle{X: 220, Y: 150, Width: 840, Height: 440}, 0.04, 10, rl.NewColor(12, 15, 24, 240))
	rl.DrawRectangleRoundedLinesEx(rl.Rectangle{X: 220, Y: 150, Width: 840, Height: 440}, 0.04, 10, 2, rl.NewColor(214, 208, 0, 200))
	rl.DrawText(title, 540, 165, 30, rl.NewColor(214, 208, 0, 255))
}

func drawSubMenu(title string, sel int, items []string) {
	rl.DrawText(title, 80, 412, 20, rl.NewColor(214, 208, 0, 255))
	if len(items) == 0 {
		rl.DrawText("(vide)", 80, 440, 18, rl.Gray)
		return
	}
	for i, item := range items {
		if i > 6 {
			break
		}
		col := rl.LightGray
		if i == sel {
			col = rl.NewColor(120, 200, 255, 255)
			rl.DrawRectangle(70, int32(434+i*26), 360, 24, rl.NewColor(30, 40, 70, 180))
		}
		rl.DrawText(fmt.Sprintf("%d. %s", i+1, item), 80, int32(438+i*26), 18, col)
	}
	rl.DrawText("↑↓ naviguer  Entrée confirmer  Échap annuler", 80, 565, 14, rl.Gray)
}

func drawPhaseOverlay(title string, bg rl.Color, sub string) {
	rl.DrawRectangle(300, 270, 680, 160, bg)
	rl.DrawRectangleLines(300, 270, 680, 160, rl.White)
	rl.DrawText(title, 460, 296, 42, rl.White)
	if sub != "" {
		rl.DrawText(sub, 380, 356, 22, rl.Fade(rl.White, 0.85))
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

// ── String helpers used only for drawing ─────────────────────

func orDash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}

func joinStrings(ss []string) string {
	if len(ss) == 0 {
		return "(aucun)"
	}
	out := ""
	for i, s := range ss {
		if i > 0 {
			out += ", "
		}
		out += s
	}
	return out
}
