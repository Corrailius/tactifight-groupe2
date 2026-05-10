package game

import rl "github.com/gen2brain/raylib-go/raylib"

// Limites cité / place centrale (utilisées aussi par draw.go pour le fond marbre)
const (
	greekCityX1 = 16
	greekCityY1 = 24
	greekCityX2 = 168
	greekCityY2 = 148 // un peu plus d'espace au sud avant la mer (150)

	greekPlazaX1 = 60
	greekPlazaY1 = 18
	greekPlazaX2 = 136
	greekPlazaY2 = 78

	greekRoadTop = 20
	greekRoadMid = 70
	greekRoadBot = 120
	greekRoadW   = 4
)

func placeBuilding(assetID, tx, ty int, collides bool) Building {
	return Building{
		AssetID:  assetID,
		WorldX:   tx * TileSize,
		WorldY:   ty * TileSize,
		Collides: collides,
		Visible:  true,
	}
}

// Cité selon schéma : routes TileRoute80, place pierre Agora (43) + Grande place (42),
// boutiques 2–4 sans blocage collision (sprites plus larges qu'une tuile),
// désert / forêt / mer / port inchangés.
func BuildGreekCityMap() *GameMap {
	w, h := 240, 180

	tiles := makeTiles(w, h, TileGrass)

	fillRect(tiles, 0, 150, w-1, h-1, TileWater)
	fillRect(tiles, 70, 144, 170, 149, TileWood)

	fillRect(tiles, 0, 0, 35, h-1, TileSand)
	fillRect(tiles, 170, 0, w-1, h-1, TileGrass)

	cx1, cy1 := greekCityX1, greekCityY1
	cx2, cy2 := greekCityX2, greekCityY2

	plazaX1, plazaY1 := greekPlazaX1, greekPlazaY1
	plazaX2, plazaY2 := greekPlazaX2, greekPlazaY2

	hyTop := greekRoadTop
	hyMid := greekRoadMid
	hyBot := greekRoadBot
	roadW := greekRoadW

	fillRect(tiles, cx1, cy1, cx2, cy2, TileStone)

	vFull := []int{26, 46, 66, 118, 146}
	for _, vx := range vFull {
		fillRect(tiles, vx, cy1+4, vx+roadW-1, cy2-4, TileRoute80)
	}

	// Axe vertical médian coupé par la place (nord / sud)
	vCenter := 84
	fillRect(tiles, vCenter, cy1+4, vCenter+roadW-1, plazaY1-1, TileRoute80)
	fillRect(tiles, vCenter, plazaY2+1, vCenter+roadW-1, cy2-4, TileRoute80)

	// Délimitation fine de la cité avec des routes aux bords.
	fillRect(tiles, cx1, cy1, cx2, cy1, TileRoute80)
	fillRect(tiles, cx1, cy1, cx1, cy2, TileRoute80)
	fillRect(tiles, cx2, cy1, cx2, cy2, TileRoute80)

	for _, hy := range []int{hyTop, hyMid, hyBot} {
		fillRect(tiles, cx1, hy, cx2, hy+roadW-1, TileRoute80)
	}

	spurLeftX := 54
	fillRect(tiles, spurLeftX, hyTop+roadW, spurLeftX+roadW-1, plazaY1+8, TileRoute80)
	spurRightX := 114
	fillRect(tiles, spurRightX, hyTop+roadW, spurRightX+roadW-1, plazaY1+8, TileRoute80)

	fillRect(tiles, plazaX1, plazaY1, plazaX2, plazaY2, TileStone)

	for y := cy1; y <= cy2; y++ {
		for x := cx1; x <= cx2; x++ {
			if tiles[y][x] == TileStone && !inRect(x, y, plazaX1, plazaY1, plazaX2, plazaY2) {
				tiles[y][x] = TileRoadA
			}
		}
	}

	buildings := []Building{}

	// Pas de fortifications pour le moment.

	// Grands monuments : pas de collision pleine texture (sinon la place est impraticable).
	buildings = append(buildings, placeBuilding(43, 88, 30, false))
	buildings = append(buildings, placeBuilding(42, 82, 46, false))

	// Boutiques : même raison (hitbox sprite » tuile).
	buildings = append(buildings, placeBuilding(2, 72, 64, false))
	buildings = append(buildings, placeBuilding(3, 96, 64, false))
	buildings = append(buildings, placeBuilding(4, 120, 64, false))

	houseAssets := []int{19, 20, 21, 22, 23}
	houses := [][2]int{
		// Rangée supérieure
		{18, 12}, {34, 12}, {54, 12}, {88, 12}, {124, 12}, {152, 12},
		// Maisons autour de la place et dans les quartiers centraux
		{18, 44}, {18, 56}, {34, 44}, {34, 56},
		{60, 44}, {60, 56}, {100, 44}, {100, 56},
		{154, 44}, {154, 56},
		// Quartier sud central
		{72, 100}, {88, 100}, {104, 100},
		// Bas de la cité
		{30, 128}, {34, 136}, {58, 128}, {62, 136},
		{88, 128}, {92, 136}, {118, 128}, {122, 136},
		{18, 92}, {18, 112}, {154, 92}, {154, 112},
	}
	for i, p := range houses {
		buildings = append(buildings, placeBuilding(houseAssets[i%len(houseAssets)], p[0], p[1], true))
	}

	treeAssets := []int{31, 32, 33, 34}
	t := 0
	for y := 8; y <= 146; y += 14 {
		for x := 172; x <= 232; x += 8 {
			if t >= 90 {
				break
			}
			buildings = append(buildings, placeBuilding(treeAssets[t%len(treeAssets)], x, y, true))
			t++
		}
		if t >= 90 {
			break
		}
	}

	npcs := []NPC{
		{
			Name:      "Aristée",
			Role:      "Marchand",
			X:         float32(72*TileSize + TileSize/2),
			Y:         float32(65*TileSize + TileSize/2),
			Color:     rl.NewColor(200, 140, 60, 255),
			Dialogues: []string{"Bienvenue ! Je vends les meilleurs équipements de la cité."},
		},
		{
			Name:      "Calliope",
			Role:      "Marchand",
			X:         float32(96*TileSize + TileSize/2),
			Y:         float32(65*TileSize + TileSize/2),
			Color:     rl.NewColor(180, 160, 70, 255),
			Dialogues: []string{"Tout ce dont vous avez besoin pour votre prochaine aventure !"},
		},
		{
			Name:      "Thésée",
			Role:      "Marchand",
			X:         float32(120*TileSize + TileSize/2),
			Y:         float32(65*TileSize + TileSize/2),
			Color:     rl.NewColor(170, 120, 90, 255),
			Dialogues: []string{"Approchez, soldat ; mes armes sont à la hauteur !"},
		},
	}

	return &GameMap{
		Name:        "Cité Grecque",
		Width:       w,
		Height:      h,
		Tiles:       tiles,
		Warps:       nil,
		NPCs:        npcs,
		DangerZones: make(map[[2]int]bool),
		Buildings:   buildings,
	}
}

func inRect(x, y, x1, y1, x2, y2 int) bool {
	return x >= x1 && x <= x2 && y >= y1 && y <= y2
}
