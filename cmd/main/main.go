package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"project2/gui"
)

func main() {
	rl.SetConfigFlags(rl.FlagWindowResizable | rl.FlagVsyncHint)
	rl.SetTargetFPS(60)

	rl.InitWindow(800, 600, "Basic scene")
	defer rl.CloseWindow()

	theme := gui.MochaCatppuccinTheme{}

	section := gui.Section{
		InnerPadding:    20,
		BackgroundColor: theme.Mantle(),
		Direction:       gui.SectionDirectionVertical,
		Children: []gui.GUIElement{
			&gui.TextInput{
				InnerPadding:    5,
				BackgroundColor: theme.Base(),
				Text:            "",
				FontSize:        20,
				TextColor:       theme.Text(),
				CursorColor:     theme.Rosewater(),
			},
		},
	}

	for !rl.WindowShouldClose() {
		section.Update(0, 0, int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight()))

		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)
		section.Draw()
		rl.DrawFPS(int32(rl.GetScreenWidth())-80, int32(rl.GetScreenHeight())-20)

		rl.EndDrawing()
	}
}
