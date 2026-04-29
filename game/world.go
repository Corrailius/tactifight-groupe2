package game

import (
	"fmt"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
	"tactifight/game/features/combat"
	"tactifight/game/model/enemy"
)

// ---- World update ----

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

// ---- Movement & collision ----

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

// ---- Tile events ----

func (g *Game) checkDangerTile(tx, ty int) {
	if g.CurrentMap.DangerZones[[2]int{tx, ty}] && g.Rng.Intn(100) < 18 {
		mob := enemy.RandomMonster(g.Player.Etage, g.Rng)
		g.Combat = combat.NewCombat(&g.Player, mob, g.Rng)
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

// ---- Interaction ----

func (g *Game) updateContextHint() {
	ptx := int(g.Player.X) / TileSize
	pty := int(g.Player.Y) / TileSize
	for _, npc := range g.CurrentMap.NPCs {
		if worldDist(g.Player.X, g.Player.Y, npc.X, npc.Y) <= InteractDist {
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
		if worldDist(g.Player.X, g.Player.Y, npc.X, npc.Y) > InteractDist {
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
			g.BottomMessage = npc.Name + " : Carburant " + fmt.Sprintf("%d", g.Player.Cristaux)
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

// ---- Map builders ----

func parseTiles(rows []string) [][]TileType {
	tiles := make([][]TileType, len(rows))
	for y, row := range rows {
		tiles[y] = make([]TileType, len(row))
		for x, ch := range row {
			switch ch {
			case 'S':
				tiles[y][x] = TileSand
			case 'M':
				tiles[y][x] = TileMetal
			case 'W':
				tiles[y][x] = TileWall
			case 'E':
				tiles[y][x] = TileEnergy
			case 'C':
				tiles[y][x] = TileCrystal
			case 'D':
				tiles[y][x] = TileDanger
			case 'P':
				tiles[y][x] = TilePad
			case 'R':
				tiles[y][x] = TileRoad
			default:
				tiles[y][x] = TileVoid
			}
		}
	}
	return tiles
}

func buildStationMap() *GameMap {
	raw := []string{
		"WWWWWWWWWWWWWWWWWWWWWWWW",
		"WMMMMMMMMMMMMMMMMMMMMMMW",
		"WMMMMMMMMMMMMMMMMMMMMMMW",
		"WMMMWMMMWMMMMWMMMWMMMMMW",
		"WMMMWMMMWMMMMWMMMWMMMMMW",
		"WMMMMMMMMRRRRMMMMMMMMMMW",
		"WMMMMMMMMRRRRMMMMMMMMMMW",
		"WMMMMMMMMRRRRMMMMMMMMMMW",
		"WMMMMMPPPPRRRRMMMMPPPPMW",
		"WMMMMMPPPPRRRRMMMMPPPPMW",
		"WMMMMMMMMRRRRMMMMMMMMMMW",
		"WMMMMMMMMRRRRMMMMMMMMMMW",
		"WMMMMMMMMRRRRMMMMMMMMMMW",
		"WMMMMMMMMMMMMMMMMMMMMMMW",
		"WMMMMMMMMMMMMMMMMMMMMMMW",
		"WWWWWWWWWWWWWWWWWWWWWWWW",
	}
	return &GameMap{
		Name:        "Station Orbitale",
		Width:       len(raw[0]),
		Height:      len(raw),
		Tiles:       parseTiles(raw),
		DangerZones: map[[2]int]bool{},
		Warps: []Warp{
			{X: 12, Y: 8, TargetMap: "Sables Cosmiques", TargetX: 2, TargetY: 7, Label: "Prendre le portail"},
		},
		NPCs: []NPC{
			{Name: "Nox", Role: "Marchand", X: float32(5*TileSize + 16), Y: float32(5*TileSize + 16),
				Color: rl.NewColor(255, 170, 60, 255), Dialogues: []string{"Bienvenue."}},
			{Name: "Vera", Role: "Forgeron", X: float32(10*TileSize + 16), Y: float32(5*TileSize + 16),
				Color: rl.NewColor(170, 120, 255, 255), Dialogues: []string{"La forge est prête."}},
			{Name: "Lira", Role: "Maître de classe", X: float32(12*TileSize + 16), Y: float32(11*TileSize + 16),
				Color: rl.NewColor(120, 220, 255, 255), Dialogues: []string{"Choisis bien ta voie."}},
			{Name: "Sol", Role: "Pilote", X: float32(15*TileSize + 16), Y: float32(5*TileSize + 16),
				Color: rl.NewColor(80, 200, 255, 255), Dialogues: []string{"Hangar opérationnel."}},
			{Name: "Kael", Role: "Guide", X: float32(8*TileSize + 16), Y: float32(11*TileSize + 16),
				Color: rl.NewColor(100, 240, 140, 255), Dialogues: []string{"Explore le désert."}},
		},
	}
}

func buildDesertMap() *GameMap {
	raw := []string{
		"WWWWWWWWWWWWWWWWWWWWWWWW",
		"WSSSSSSSSSSSSSSSSSSSSSSW",
		"WSSSCCCCSSSSSSSSSSSSSSSW",
		"WSSSCCCCSSSSSSSSSCCCSSSW",
		"WSSSSSSSSSSSEEEESCCCSSSW",
		"WSSSSSSSRRRREEEESSSSSSSW",
		"WSSSSSSSRRRRSSSSSSSSSSSW",
		"WPSSSSSSRRRRSSSSDDDDDSSW",
		"WSSSSSSSSSSSSSSSDDDDDSSW",
		"WSSSSSSSSSSSCCSSDDDDDSSW",
		"WSSSSSSDDDDSSCCSSSSSSSSW",
		"WSSSSSSDDDDSSSSSSSSSSSSW",
		"WSSSSSSSSSSSSSSSSSSSSSSW",
		"WSSSSSSSSSSSSSSSSSSSSSSW",
		"WSSSSSSSSSSSSSSSSSSSSSSW",
		"WWWWWWWWWWWWWWWWWWWWWWWW",
	}
	dz := map[[2]int]bool{}
	for y, row := range raw {
		for x, ch := range row {
			if ch == 'D' {
				dz[[2]int{x, y}] = true
			}
		}
	}
	return &GameMap{
		Name:        "Sables Cosmiques",
		Width:       len(raw[0]),
		Height:      len(raw),
		Tiles:       parseTiles(raw),
		DangerZones: dz,
		Warps: []Warp{
			{X: 1, Y: 7, TargetMap: "Station Orbitale", TargetX: 12, TargetY: 9, Label: "Retour station"},
		},
		NPCs: []NPC{
			{Name: "Rho", Role: "Éclaireur", X: float32(6*TileSize + 16), Y: float32(6*TileSize + 16),
				Color: rl.NewColor(240, 240, 120, 255), Dialogues: []string{"Attention aux drones."}},
			{Name: "Mira", Role: "Récupératrice", X: float32(14*TileSize + 16), Y: float32(9*TileSize + 16),
				Color: rl.NewColor(255, 120, 180, 255), Dialogues: []string{"Les cristaux valent cher."}},
		},
	}
}

// ---- Helpers ----

func worldDist(x1, y1, x2, y2 float32) float32 {
	dx := x2 - x1
	dy := y2 - y1
	return float32(math.Sqrt(float64(dx*dx + dy*dy)))
}
