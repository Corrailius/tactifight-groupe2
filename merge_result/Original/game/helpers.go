package game

import (
    "fmt"
    "math"
)

// Distance entre deux points
func dist(x1, y1, x2, y2 float32) float32 {
    dx := x2 - x1
    dy := y2 - y1
    return float32(math.Sqrt(float64(dx*dx + dy*dy)))
}

func itoa(n int) string { return fmt.Sprintf("%d", n) }

// Crée une grille vide de w*h remplie avec un tile par défaut
func makeTiles(w, h int, defaultTile TileType) [][]TileType {
    tiles := make([][]TileType, h)
    for y := 0; y < h; y++ {
        tiles[y] = make([]TileType, w)
        for x := 0; x < w; x++ {
            tiles[y][x] = defaultTile
        }
    }
    return tiles
}

// Remplit un rectangle de tiles (utile pour désert, forêt, cité, eau…)
func fillRect(tiles [][]TileType, x1, y1, x2, y2 int, t TileType) {
    for y := y1; y <= y2; y++ {
        for x := x1; x <= x2; x++ {
            if y >= 0 && y < len(tiles) && x >= 0 && x < len(tiles[0]) {
                tiles[y][x] = t
            }
        }
    }
}
