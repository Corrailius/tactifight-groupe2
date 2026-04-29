package exploration

// Exploration logic lives here: movement, collision, warp handling,
// danger-zone encounters, crystal collection, and context hints.
// The actual Game methods that call these helpers are in game/state_management.go
// and game/game_loop.go to avoid import cycles. This package exposes
// pure helper functions that take explicit parameters.

import "math"

// Dist returns the Euclidean distance between two 2-D points.
func Dist(x1, y1, x2, y2 float32) float32 {
	dx := x2 - x1
	dy := y2 - y1
	return float32(math.Sqrt(float64(dx*dx + dy*dy)))
}
