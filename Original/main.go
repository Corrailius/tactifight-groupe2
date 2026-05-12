package main

import (
	"tactifight/Original/game"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func main() {
	rl.InitWindow(game.ScreenWidth, game.ScreenHeight, "Tactifight — La Chute des Démocraties")
	rl.SetExitKey(0)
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
