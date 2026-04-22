package game

import (
	"fmt"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func dist(x1, y1, x2, y2 float32) float32 {
	dx := x2 - x1
	dy := y2 - y1
	return float32(math.Sqrt(float64(dx*dx + dy*dy)))
}

func itoa(n int) string { return fmt.Sprintf("%d", n) }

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
