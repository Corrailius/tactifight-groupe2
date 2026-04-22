package game

import (
	"math/rand"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
	"tactifight/entities"
	"tactifight/systems"
)

const (
	ScreenWidth  = 1280
	ScreenHeight = 720
	TileSize     = 32
	PlayerSpeed  = 180.0
	InteractDist = 42.0
)

// ── Tile & map types (kept from original main.go) ─────────────────────────────

type TileType int

const (
	TileVoid    TileType = iota
	TileSand
	TileMetal
	TileWall
	TileEnergy
	TileCrystal
	TileDanger
	TilePad
	TileRoad
)

type Warp struct {
	X, Y      int
	TargetMap string
	TargetX   int
	TargetY   int
	Label     string
}

type NPC struct {
	Name      string
	Role      string
	X, Y      float32
	Color     rl.Color
	Dialogues []string
}

type GameMap struct {
	Name        string
	Width       int
	Height      int
	Tiles       [][]TileType
	Warps       []Warp
	NPCs        []NPC
	DangerZones map[[2]int]bool
}

// ── Game ──────────────────────────────────────────────────────────────────────

// Game is the top-level object passed around by main.go.
type Game struct {
	Mode          GameMode
	Maps          map[string]*GameMap
	CurrentMap    *GameMap
	Player        entities.Character
	Combat        *systems.CombatState // non-nil only during ModeBattle
	Camera        rl.Camera2D
	Interaction   string
	BottomMessage string
	Rng           *rand.Rand
	MenuIndex     int
	ClassIndex    int
	ShopIndex     int
	ForgeIndex    int
}

// New creates and returns a ready-to-use Game.
func New() *Game {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	station := buildStationMap()
	desert := buildDesertMap()

	g := &Game{
		Mode: ModeMainMenu,
		Maps: map[string]*GameMap{
			station.Name: station,
			desert.Name:  desert,
		},
		CurrentMap:    station,
		BottomMessage: "Appuie sur Entrée pour commencer.",
		Rng:           rng,
	}
	g.Camera = rl.Camera2D{Zoom: 2.0}
	return g
}

// ResetPlayer re-initialises the player for a new game.
func (g *Game) ResetPlayer(name, class string) {
	g.Player = entities.NewCharacter(name, class)
	g.Player.X = float32(6*TileSize + TileSize/2)
	g.Player.Y = float32(9*TileSize + TileSize/2)
	g.Player.World = g.Maps["Station Orbitale"].Name
	g.CurrentMap = g.Maps["Station Orbitale"]
}

// ── Update dispatcher ─────────────────────────────────────────────────────────

func (g *Game) Update(dt float32) {
	switch g.Mode {
	case ModeMainMenu:
		g.updateMainMenu()
	case ModeClassSelect:
		g.updateClassSelect()
	case ModeWorld:
		g.updateWorld(dt)
	case ModeInventory:
		g.updateInventory()
	case ModeShop:
		g.updateShop()
	case ModeForge:
		g.updateForge()
	case ModeBattle:
		g.updateBattle()
	case ModePause:
		g.updatePause()
	}
}

// ── Draw dispatcher ───────────────────────────────────────────────────────────

func (g *Game) Draw() {
	switch g.Mode {
	case ModeMainMenu:
		g.DrawMainMenu()
	case ModeClassSelect:
		g.DrawClassSelect()
	case ModeWorld:
		g.DrawWorld()
	case ModeInventory:
		g.DrawWorld()
		g.DrawInventoryOverlay()
	case ModeShop:
		g.DrawWorld()
		g.DrawShopOverlay()
	case ModeForge:
		g.DrawWorld()
		g.DrawForgeOverlay()
	case ModeBattle:
		g.DrawBattle()
	case ModePause:
		g.DrawWorld()
		g.DrawPauseOverlay()
	}
}

// ── Update implementations ───────────────────────────────────────────────────

func (g *Game) updateMainMenu() {
	if rl.IsKeyPressed(rl.KeyUp) {
		g.MenuIndex--
		if g.MenuIndex < 0 {
			g.MenuIndex = 2
		}
	}
	if rl.IsKeyPressed(rl.KeyDown) {
		g.MenuIndex++
		if g.MenuIndex > 2 {
			g.MenuIndex = 0
		}
	}
	if rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeySpace) {
		switch g.MenuIndex {
		case 0: // Continue
			g.Mode = ModeWorld
			g.BottomMessage = "Bienvenue dans Tactifight."
		case 1: // New game → pick class
			g.ClassIndex = 0
			g.Mode = ModeClassSelect
		case 2: // Quit
			rl.CloseWindow()
		}
	}
}

func (g *Game) updateClassSelect() {
	classes := []string{"Assassin", "Sentinelle", "Tank"}
	if rl.IsKeyPressed(rl.KeyUp) {
		g.ClassIndex--
		if g.ClassIndex < 0 {
			g.ClassIndex = len(classes) - 1
		}
	}
	if rl.IsKeyPressed(rl.KeyDown) {
		g.ClassIndex++
		if g.ClassIndex >= len(classes) {
			g.ClassIndex = 0
		}
	}
	if rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeySpace) {
		g.ResetPlayer("Commandant", classes[g.ClassIndex])
		g.BottomMessage = "Classe : " + classes[g.ClassIndex]
		g.Mode = ModeWorld
	}
	if rl.IsKeyPressed(rl.KeyEscape) {
		g.Mode = ModeMainMenu
	}
}

func (g *Game) updateWorld(dt float32) {
	g.Interaction = ""

	if rl.IsKeyPressed(rl.KeyEscape) {
		g.Mode = ModePause
		return
	}
	if rl.IsKeyPressed(rl.KeyI) {
		g.Mode = ModeInventory
		return
	}

	// Movement
	mx, my := float32(0), float32(0)
	if rl.IsKeyDown(rl.KeyLeft) || rl.IsKeyDown(rl.KeyA) {
		mx -= 1
	}
	if rl.IsKeyDown(rl.KeyRight) || rl.IsKeyDown(rl.KeyD) {
		mx += 1
	}
	if rl.IsKeyDown(rl.KeyUp) || rl.IsKeyDown(rl.KeyW) {
		my -= 1
	}
	if rl.IsKeyDown(rl.KeyDown) || rl.IsKeyDown(rl.KeyS) {
		my += 1
	}
	if mx != 0 || my != 0 {
		if mx != 0 && my != 0 {
			mx *= 0.7071
			my *= 0.7071
		}
		g.Player.FacingX = mx
		g.Player.FacingY = my
		oldTX := int(g.Player.X) / TileSize
		oldTY := int(g.Player.Y) / TileSize
		g.movePlayer(mx*PlayerSpeed*dt, my*PlayerSpeed*dt)
		newTX := int(g.Player.X) / TileSize
		newTY := int(g.Player.Y) / TileSize
		if oldTX != newTX || oldTY != newTY {
			g.checkDangerTile(newTX, newTY)
			g.checkCrystalTile(newTX, newTY)
		}
	}

	if rl.IsKeyPressed(rl.KeyE) {
		if !g.tryInteractNPC() {
			if !g.tryWarp() {
				g.BottomMessage = "Rien à faire ici."
			}
		}
	}

	g.updateContextHint()
	g.centerCamera()
}

func (g *Game) updateInventory() {
	if rl.IsKeyPressed(rl.KeyI) || rl.IsKeyPressed(rl.KeyQ) || rl.IsKeyPressed(rl.KeyEscape) {
		g.Mode = ModeWorld
		return
	}
	// Navigate items
	if rl.IsKeyPressed(rl.KeyUp) && g.MenuIndex > 0 {
		g.MenuIndex--
	}
	if rl.IsKeyPressed(rl.KeyDown) && g.MenuIndex < len(g.Player.Inventory)-1 {
		g.MenuIndex++
	}
	if rl.IsKeyPressed(rl.KeyEnter) && len(g.Player.Inventory) > 0 {
		msg := systems.UseItemOutOfCombat(&g.Player, g.MenuIndex)
		g.BottomMessage = msg
		// Clamp index after potential removal
		if g.MenuIndex >= len(g.Player.Inventory) && g.MenuIndex > 0 {
			g.MenuIndex--
		}
	}
}

func (g *Game) updateShop() {
	if rl.IsKeyPressed(rl.KeyQ) || rl.IsKeyPressed(rl.KeyEscape) {
		g.Mode = ModeWorld
		return
	}
	if rl.IsKeyPressed(rl.KeyUp) && g.ShopIndex > 0 {
		g.ShopIndex--
	}
	if rl.IsKeyPressed(rl.KeyDown) && g.ShopIndex < len(systems.MerchantStock)-1 {
		g.ShopIndex++
	}
	if rl.IsKeyPressed(rl.KeyEnter) {
		g.BottomMessage = systems.BuyItem(&g.Player, g.ShopIndex)
	}
}

func (g *Game) updateForge() {
	if rl.IsKeyPressed(rl.KeyQ) || rl.IsKeyPressed(rl.KeyEscape) {
		g.Mode = ModeWorld
		return
	}
	if rl.IsKeyPressed(rl.KeyUp) && g.ForgeIndex > 0 {
		g.ForgeIndex--
	}
	if rl.IsKeyPressed(rl.KeyDown) && g.ForgeIndex < len(systems.ForgeRecipes)-1 {
		g.ForgeIndex++
	}
	if rl.IsKeyPressed(rl.KeyEnter) {
		g.BottomMessage = systems.CraftItem(&g.Player, g.ForgeIndex)
	}
	// Weapon / armor upgrades via separate keys
	if rl.IsKeyPressed(rl.KeyOne) {
		g.BottomMessage = systems.UpgradeWeapon(&g.Player)
	}
	if rl.IsKeyPressed(rl.KeyTwo) {
		g.BottomMessage = systems.UpgradeArmor(&g.Player)
	}
	if rl.IsKeyPressed(rl.KeyThree) {
		g.BottomMessage = systems.RepairAll(&g.Player)
	}
}

func (g *Game) updateBattle() {
	if g.Combat == nil {
		g.Mode = ModeWorld
		return
	}
	cs := g.Combat

	switch cs.Phase {
	case systems.PhaseVictory:
		if rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeySpace) {
			if cs.BrigiteNext {
				boss := entities.NewBrigite()
				g.Combat = systems.NewCombat(&g.Player, boss, g.Rng)
			} else {
				g.Combat = nil
				g.Mode = ModeWorld
			}
		}
	case systems.PhaseDefeat:
		if rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeySpace) {
			cs.OnDefeat()
			g.Combat = nil
			g.CurrentMap = g.Maps["Station Orbitale"]
			g.Player.World = g.CurrentMap.Name
			g.Player.X = float32(12*TileSize + TileSize/2)
			g.Player.Y = float32(9*TileSize + TileSize/2)
			g.Mode = ModeWorld
			g.BottomMessage = "Défaite. Retour à la station."
		}
	case systems.PhaseFled:
		g.Combat = nil
		g.Mode = ModeWorld
	case systems.PhasePlayerTurn:
		g.updateBattlePlayerTurn()
	}
}

func (g *Game) updateBattlePlayerTurn() {
	cs := g.Combat

	if cs.SubMenu == "spell" {
		if rl.IsKeyPressed(rl.KeyUp) && cs.SpellIndex > 0 {
			cs.SpellIndex--
		}
		if rl.IsKeyPressed(rl.KeyDown) && cs.SpellIndex < len(g.Player.Skills)-1 {
			cs.SpellIndex++
		}
		if rl.IsKeyPressed(rl.KeyEnter) {
			cs.PlayerCastSpell(cs.SpellIndex)
		}
		if rl.IsKeyPressed(rl.KeyEscape) {
			cs.SubMenu = ""
		}
		return
	}

	if cs.SubMenu == "item" {
		if rl.IsKeyPressed(rl.KeyUp) && cs.ItemIndex > 0 {
			cs.ItemIndex--
		}
		if rl.IsKeyPressed(rl.KeyDown) && cs.ItemIndex < len(g.Player.Inventory)-1 {
			cs.ItemIndex++
		}
		if rl.IsKeyPressed(rl.KeyEnter) {
			cs.PlayerUseItem(cs.ItemIndex)
		}
		if rl.IsKeyPressed(rl.KeyEscape) {
			cs.SubMenu = ""
		}
		return
	}

	// Main action menu: 0=Attack 1=Spell 2=Item 3=Flee
	if rl.IsKeyPressed(rl.KeyUp) && cs.ActionIndex > 0 {
		cs.ActionIndex--
	}
	if rl.IsKeyPressed(rl.KeyDown) && cs.ActionIndex < 3 {
		cs.ActionIndex++
	}
	if rl.IsKeyPressed(rl.KeyEnter) {
		switch cs.ActionIndex {
		case 0:
			cs.PlayerAttack()
		case 1:
			cs.SubMenu = "spell"
			cs.SpellIndex = 0
		case 2:
			cs.SubMenu = "item"
			cs.ItemIndex = 0
		case 3:
			cs.PlayerFlee()
		}
	}
}

func (g *Game) updatePause() {
	if rl.IsKeyPressed(rl.KeyEscape) || rl.IsKeyPressed(rl.KeyP) {
		g.Mode = ModeWorld
	}
}

// ── World helpers ─────────────────────────────────────────────────────────────

func (g *Game) movePlayer(dx, dy float32) {
	if nx := g.Player.X + dx; !g.collides(nx, g.Player.Y) {
		g.Player.X = nx
	}
	if ny := g.Player.Y + dy; !g.collides(g.Player.X, ny) {
		g.Player.Y = ny
	}
}

func (g *Game) collides(px, py float32) bool {
	hw := g.Player.W / 2
	hh := g.Player.H / 2
	for _, p := range [4]rl.Vector2{
		{X: px - hw, Y: py - hh}, {X: px + hw, Y: py - hh},
		{X: px - hw, Y: py + hh}, {X: px + hw, Y: py + hh},
	} {
		if g.isBlocked(int(p.X)/TileSize, int(p.Y)/TileSize) {
			return true
		}
	}
	return false
}

func (g *Game) isBlocked(tx, ty int) bool {
	if tx < 0 || ty < 0 || tx >= g.CurrentMap.Width || ty >= g.CurrentMap.Height {
		return true
	}
	t := g.CurrentMap.Tiles[ty][tx]
	return t == TileWall || t == TileEnergy || t == TileVoid
}

func (g *Game) checkDangerTile(tx, ty int) {
	if g.CurrentMap.DangerZones[[2]int{tx, ty}] && g.Rng.Intn(100) < 18 {
		mob := entities.RandomMonster(g.Player.Etage, g.Rng)
		g.Combat = systems.NewCombat(&g.Player, mob, g.Rng)
		g.Mode = ModeBattle
	}
}

func (g *Game) checkCrystalTile(tx, ty int) {
	if ty < g.CurrentMap.Height && tx < g.CurrentMap.Width &&
		g.CurrentMap.Tiles[ty][tx] == TileCrystal && g.Rng.Intn(100) < 10 {
		g.Player.Cristaux++
		g.BottomMessage = "Cristal récupéré."
	}
}

func (g *Game) updateContextHint() {
	ptx := int(g.Player.X) / TileSize
	pty := int(g.Player.Y) / TileSize
	for _, npc := range g.CurrentMap.NPCs {
		if dist(g.Player.X, g.Player.Y, npc.X, npc.Y) <= InteractDist {
			g.Interaction = "E - Parler à " + npc.Name + " (" + npc.Role + ")"
			return
		}
	}
	for _, w := range g.CurrentMap.Warps {
		if w.X == ptx && w.Y == pty {
			g.Interaction = "E - " + w.Label
			return
		}
	}
}

func (g *Game) tryInteractNPC() bool {
	for _, npc := range g.CurrentMap.NPCs {
		if dist(g.Player.X, g.Player.Y, npc.X, npc.Y) > InteractDist {
			continue
		}
		switch npc.Role {
		case "Marchand":
			g.ShopIndex = 0
			g.Mode = ModeShop
			g.BottomMessage = npc.Name + " : Que voulez-vous acheter ?"
		case "Forgeron":
			g.ForgeIndex = 0
			g.Mode = ModeForge
			g.BottomMessage = npc.Name + " : Forge prête."
		case "Maître de classe":
			g.ClassIndex = 0
			g.Mode = ModeClassSelect
		case "Pilote":
			g.BottomMessage = npc.Name + " : Carburant " + itoa(g.Player.Cristaux)
		default:
			if len(npc.Dialogues) > 0 {
				g.BottomMessage = npc.Dialogues[0]
			}
		}
		return true
	}
	return false
}

func (g *Game) tryWarp() bool {
	ptx := int(g.Player.X) / TileSize
	pty := int(g.Player.Y) / TileSize
	for _, w := range g.CurrentMap.Warps {
		if w.X != ptx || w.Y != pty {
			continue
		}
		target, ok := g.Maps[w.TargetMap]
		if !ok {
			g.BottomMessage = "Destination introuvable."
			return true
		}
		g.CurrentMap = target
		g.Player.X = float32(w.TargetX*TileSize + TileSize/2)
		g.Player.Y = float32(w.TargetY*TileSize + TileSize/2)
		g.Player.World = target.Name
		g.BottomMessage = "Arrivée : " + target.Name
		return true
	}
	return false
}

func (g *Game) centerCamera() {
	g.Camera.Target = rl.Vector2{X: g.Player.X, Y: g.Player.Y}
	g.Camera.Offset = rl.Vector2{X: ScreenWidth / 2, Y: ScreenHeight / 2}
}
