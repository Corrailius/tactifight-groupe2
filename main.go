package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"tactifight/game"
)

func main() {
	rl.InitWindow(game.ScreenWidth, game.ScreenHeight, "Tactifight — Les Sables Cosmiques")
	defer rl.CloseWindow()
	rl.SetTargetFPS(60)

	g := game.New()

	for !rl.WindowShouldClose() {
		dt := rl.GetFrameTime()
		g.Update(dt)

		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)
		g.Draw()
		rl.EndDrawing()
	}
}
