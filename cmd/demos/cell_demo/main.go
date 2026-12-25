package main

import (
	"project2/internal/gui"
	"project2/internal/gui/theme"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func main() {
	rl.SetConfigFlags(rl.FlagWindowResizable | rl.FlagVsyncHint)
	rl.SetTargetFPS(60)

	rl.InitWindow(800, 600, "Text Input Demo")
	defer rl.CloseWindow()

	theme.SetGlobalTheme(theme.FromCatppuccinTheme(&theme.MochaCatppuccinTheme{}))

	cell := gui.NewCell(5, rl.GetFontDefault(), 30)

	for !rl.WindowShouldClose() {
		rl.SetMouseCursor(rl.MouseCursorDefault)

		cell.Update(50, 50, 600, 400)

		rl.BeginDrawing()
		rl.ClearBackground(theme.GetGlobalTheme().BackgroundPane)

		cell.Draw()

		rl.DrawFPS(10, 10)

		rl.EndDrawing()
	}
}
