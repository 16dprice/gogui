package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"project2/internal/gui"
)

func main() {
	rl.SetConfigFlags(rl.FlagWindowResizable | rl.FlagVsyncHint)
	rl.SetTargetFPS(60)

	rl.InitWindow(800, 600, "Basic scene")
	defer rl.CloseWindow()

	var fontSize int32 = 16
	font := rl.LoadFontEx("assets/fonts/droid_sans_mono/DroidSansMono.ttf", fontSize, nil)
	defer rl.UnloadFont(font)

	rl.SetTextureFilter(font.Texture, rl.FilterPoint)

	theme := gui.MochaCatppuccinTheme{}

	cell := gui.NewCell(
		5,
		theme.Base(),
		font,
		fontSize,
		theme.Text(),
		theme.Rosewater(),
		theme.Lavender(),
	)

	section := gui.Section{
		InnerPadding:    10,
		BackgroundColor: theme.Mantle(),
		Direction:       gui.SectionDirectionVertical,
		Children:        []gui.GUIElement{&cell},
	}

	for !rl.WindowShouldClose() {
		rl.SetMouseCursor(rl.MouseCursorDefault)
		section.Update(0, 0, int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight()))

		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)
		section.Draw()
		rl.DrawFPS(int32(rl.GetScreenWidth())-80, int32(rl.GetScreenHeight())-20)

		rl.EndDrawing()
	}
}
