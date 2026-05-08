package game

// Limites cité / place centrale (utilisées aussi par draw.go pour le fond marbre)
const (
	greekCityX1 = 16
	greekCityY1 = 8
	greekCityX2 = 168
	greekCityY2 = 148 // un peu plus d'espace au sud avant la mer (150)

	greekPlazaX1 = 68
	greekPlazaY1 = 24
	greekPlazaX2 = 116
	greekPlazaY2 = 68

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
func buildGreekCityMap() *GameMap {
	w, h := 240, 180

	tiles := makeTiles(w, h, TileGrass)

	fillRect(tiles, 0, 150, w-1, h-1, TileWater)
	fillRect(tiles, 70, 144, 170, 149, TileWood)

	fillRect(tiles, 0, 0, 15, h-1, TileSand)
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

	// Murailles
	buildings = append(buildings, placeBuilding(74, cx1+2, cy1+1, true))
	buildings = append(buildings, placeBuilding(72, cx2-6, cy1+1, true))
	buildings = append(buildings, placeBuilding(76, cx1+2, cy2-10, true))
	buildings = append(buildings, placeBuilding(75, cx2-6, cy2-10, true))
	for x := cx1 + 10; x <= cx2-14; x += 8 {
		buildings = append(buildings, placeBuilding(77, x, cy1+1, true))
	}
	for x := cx1 + 10; x <= cx2-14; x += 8 {
		buildings = append(buildings, placeBuilding(79, x, cy2-10, true))
	}
	for y := cy1 + 12; y <= cy2-22; y += 10 {
		buildings = append(buildings, placeBuilding(78, cx1+1, y, true))
		buildings = append(buildings, placeBuilding(78, cx2-8, y, true))
	}

	// Grands monuments : pas de collision pleine texture (sinon la place est impraticable).
	buildings = append(buildings, placeBuilding(43, 88, 30, false))
	buildings = append(buildings, placeBuilding(42, 82, 46, false))

	// Boutiques : même raison (hitbox sprite » tuile).
	buildings = append(buildings, placeBuilding(2, 48, 28, false))
	buildings = append(buildings, placeBuilding(3, 48, 54, false))
	buildings = append(buildings, placeBuilding(4, 124, 28, false))

	houseAssets := []int{19, 20, 21, 22, 23}
	houses := [][2]int{
		{28, 12}, {54, 12}, {88, 12}, {124, 12}, {152, 12},
		{32, 44}, {32, 92},
		{154, 44}, {154, 92},
		{138, 38},
		{30, 128}, {34, 136},
		{58, 128}, {62, 136},
		{88, 128}, {92, 136},
		{118, 128}, {122, 136},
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

	return &GameMap{
		Name:        "Cité Grecque",
		Width:       w,
		Height:      h,
		Tiles:       tiles,
		Warps:       nil,
		NPCs:        nil,
		DangerZones: make(map[[2]int]bool),
		Buildings:   buildings,
	}
}

func inRect(x, y, x1, y1, x2, y2 int) bool {
	return x >= x1 && x <= x2 && y >= y1 && y <= y2
}
