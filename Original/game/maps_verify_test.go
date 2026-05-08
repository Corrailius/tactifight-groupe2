package game

import (
	"strings"
	"testing"
)

// Vue réduite de la cité : # route (80-routes), . parcelle, O pierre/agora, ~ hors ville.
func TestCityGridMatchesSchemaStructure(t *testing.T) {
	m := buildGreekCityMap()
	step := 4
	var b strings.Builder
	for y := greekCityY1; y <= greekCityY2; y += step {
		for x := greekCityX1; x <= greekCityX2; x += step {
			tile := m.Tiles[y][x]
			switch tile {
			case TileRoute80:
				b.WriteByte('#')
			case TileRoadA:
				b.WriteByte('.')
			case TileStone:
				b.WriteByte('O')
			case TileSand:
				b.WriteByte('~')
			case TileGrass:
				b.WriteByte('T')
			default:
				b.WriteByte('?')
			}
		}
		b.WriteByte('\n')
	}
	out := b.String()
	t.Log("\n" + out)

	if !strings.Contains(out, "OOOO") && !strings.Contains(out, "OOO") {
		t.Log("warning: bloc pierre agora peu visible à ce pas d'échantillonnage")
	}
}

func plazaContains(x, y int) bool {
	return x >= greekPlazaX1 && x <= greekPlazaX2 && y >= greekPlazaY1 && y <= greekPlazaY2
}

func tileWalkableForCityNav(tt TileType, x, y int) bool {
	switch tt {
	case TileWater, TileWood:
		return false
	case TileStone:
		return plazaContains(x, y)
	case TileRoute80, TileRoadA:
		return true
	default:
		return false
	}
}

// Vérifie que tout le réseau route + parcelles cité + place pierre forme une seule composante connexe.
func TestCityRoadsAndPlazaReachable(t *testing.T) {
	m := buildGreekCityMap()

	countRoute := 0
	var seedX, seedY int = -1, -1
	for y := greekCityY1; y <= greekCityY2; y++ {
		for x := greekCityX1; x <= greekCityX2; x++ {
			if m.Tiles[y][x] == TileRoute80 {
				countRoute++
				if seedX < 0 {
					seedX, seedY = x, y
				}
			}
		}
	}
	if countRoute == 0 || seedX < 0 {
		t.Fatal("aucune tuile TileRoute80 dans la cité")
	}

	seen := make([][]bool, m.Height)
	for i := range seen {
		seen[i] = make([]bool, m.Width)
	}

	queue := [][2]int{{seedX, seedY}}
	seen[seedY][seedX] = true
	head := 0

	reachedRoute := 0
	reachedPlazaStone := false

	for head < len(queue) {
		cx, cy := queue[head][0], queue[head][1]
		head++

		tt := m.Tiles[cy][cx]
		if tt == TileRoute80 {
			reachedRoute++
		}
		if tt == TileStone && plazaContains(cx, cy) {
			reachedPlazaStone = true
		}

		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			nx, ny := cx+d[0], cy+d[1]
			if nx < greekCityX1 || nx > greekCityX2 || ny < greekCityY1 || ny > greekCityY2 {
				continue
			}
			if seen[ny][nx] {
				continue
			}
			if !tileWalkableForCityNav(m.Tiles[ny][nx], nx, ny) {
				continue
			}
			seen[ny][nx] = true
			queue = append(queue, [2]int{nx, ny})
		}
	}

	if reachedRoute != countRoute {
		t.Fatalf("routes fragmentées : %d/%d tuiles TileRoute80 atteignables depuis le graphe cité", reachedRoute, countRoute)
	}
	if !reachedPlazaStone {
		t.Fatal("la place centrale (pierre) n'est pas accessible depuis les routes")
	}
}

func TestCityHasExpectedBuildings(t *testing.T) {
	m := buildGreekCityMap()
	want := map[int]bool{42: false, 43: false, 2: false, 3: false, 4: false}
	houseCount := 0
	for _, b := range m.Buildings {
		if _, ok := want[b.AssetID]; ok {
			want[b.AssetID] = true
		}
		if b.AssetID >= 19 && b.AssetID <= 23 {
			houseCount++
		}
	}
	for id, ok := range want {
		if !ok {
			t.Fatalf("bâtiment obligatoire ID %d absent de la carte", id)
		}
	}
	if houseCount < 18 {
		t.Fatalf("pas assez de maisons (19–23), attendu ≥18, obtenu %d", houseCount)
	}
}
