package game

func placeBuilding(assetID, tx, ty int, collides bool) Building {
	return Building{
		AssetID:  assetID,
		WorldX:   tx * TileSize,
		WorldY:   ty * TileSize,
		Collides: collides,
		Visible:  true,
	}
}

// Map grecque en vue de dessus, organisée comme le blockout.
func buildGreekCityMap() *GameMap {
	w, h := 240, 180

	tiles := makeTiles(w, h, TileGrass)

	// Mer + port
	fillRect(tiles, 0, 150, w-1, h-1, TileWater)
	fillRect(tiles, 70, 144, 170, 149, TileWood)

	// Ville 2x plus grande (gros axes pour circulation fluide)
	fillRect(tiles, 16, 8, 162, 146, TileStone)
	fillRect(tiles, 22, 14, 156, 140, TileRoadA)
	fillRect(tiles, 36, 14, 42, 140, TileRoadB)
	fillRect(tiles, 58, 14, 64, 140, TileRoadB)
	fillRect(tiles, 80, 14, 86, 140, TileRoadB)
	fillRect(tiles, 102, 14, 108, 140, TileRoadB)
	fillRect(tiles, 124, 14, 130, 140, TileRoadB)
	fillRect(tiles, 146, 14, 152, 140, TileRoadB)
	fillRect(tiles, 22, 30, 156, 36, TileRoadB)
	fillRect(tiles, 22, 52, 156, 58, TileRoadB)
	fillRect(tiles, 22, 74, 156, 80, TileRoadB)
	fillRect(tiles, 22, 96, 156, 102, TileRoadB)
	fillRect(tiles, 22, 118, 156, 124, TileRoadB)

	// Bord gauche désert, bord droit forêt comme ton blockout
	fillRect(tiles, 0, 0, 15, h-1, TileSand)
	fillRect(tiles, 170, 0, w-1, h-1, TileGrass)

	// Obstacles: bâtiments et décor uniquement (sans murailles 24/25).
	buildings := []Building{}

	// Ville: maisons uniquement dans la zone urbaine (pas en forêt).
	houseAssets := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}
	i := 0
	for y := 16; y <= 136; y += 12 {
		for x := 24; x <= 138; x += 12 {
			// Maisons uniquement sur les dalles claires de ville.
			if tiles[y][x] != TileRoadA {
				continue
			}
			assetID := houseAssets[i%len(houseAssets)]
			buildings = append(buildings, placeBuilding(assetID, x, y, true))
			i++
		}
	}

	// Forêt droite: arbres uniquement (densité renforcée).
	treeAssets := []int{19, 20, 21, 22, 23}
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
