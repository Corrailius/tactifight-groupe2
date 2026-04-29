package rendering

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	ScreenWidth  = 1280
	ScreenHeight = 720
	TileSize     = 32
)

// DrawBar renders a filled progress bar (HP, Mana, etc.)
func DrawBar(x, y, w, h int32, cur, max int, fill, bg rl.Color) {
	rl.DrawRectangle(x, y, w, h, bg)
	if max > 0 {
		filled := int32(float32(cur) / float32(max) * float32(w))
		if filled < 0 {
			filled = 0
		}
		rl.DrawRectangle(x, y, filled, h, fill)
	}
	rl.DrawRectangleLines(x, y, w, h, rl.Fade(rl.White, 0.2))
}

// DrawOverlayPanel renders the common dark modal panel with a gold title.
func DrawOverlayPanel(title string) {
	rl.DrawRectangle(0, 0, ScreenWidth, ScreenHeight, rl.NewColor(0, 0, 0, 120))
	rl.DrawRectangleRounded(rl.Rectangle{X: 220, Y: 150, Width: 840, Height: 440}, 0.04, 10, rl.NewColor(12, 15, 24, 240))
	rl.DrawRectangleRoundedLinesEx(rl.Rectangle{X: 220, Y: 150, Width: 840, Height: 440}, 0.04, 10, 2, rl.NewColor(214, 208, 0, 200))
	rl.DrawText(title, 540, 165, 30, rl.NewColor(214, 208, 0, 255))
}

// DrawSubMenu renders a scrollable sub-menu inside the battle panel (spells/items).
func DrawSubMenu(title string, sel int, items []string) {
	rl.DrawText(title, 80, 412, 20, rl.NewColor(214, 208, 0, 255))
	if len(items) == 0 {
		rl.DrawText("(vide)", 80, 440, 18, rl.Gray)
		return
	}
	for i, itm := range items {
		if i > 6 {
			break
		}
		col := rl.LightGray
		if i == sel {
			col = rl.NewColor(120, 200, 255, 255)
			rl.DrawRectangle(70, int32(434+i*26), 360, 24, rl.NewColor(30, 40, 70, 180))
		}
		rl.DrawText(fmt.Sprintf("%d. %s", i+1, itm), 80, int32(438+i*26), 18, col)
	}
	rl.DrawText("↑↓ naviguer  Entrée confirmer  Échap annuler", 80, 565, 14, rl.Gray)
}

// DrawPhaseOverlay renders a victory/defeat/flee banner over the battle screen.
func DrawPhaseOverlay(title string, bg rl.Color, sub string) {
	rl.DrawRectangle(300, 270, 680, 160, bg)
	rl.DrawRectangleLines(300, 270, 680, 160, rl.White)
	rl.DrawText(title, 460, 296, 42, rl.White)
	if sub != "" {
		rl.DrawText(sub, 380, 356, 22, rl.Fade(rl.White, 0.85))
	}
}

// OrDash returns the string or an em-dash placeholder.
func OrDash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}

// JoinStrings joins a slice with commas, returning "(aucun)" when empty.
func JoinStrings(ss []string) string {
	if len(ss) == 0 {
		return "(aucun)"
	}
	out := ""
	for i, s := range ss {
		if i > 0 {
			out += ", "
		}
		out += s
	}
	return out
}
