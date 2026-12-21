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

	section := gui.Section{
		InnerPadding:    20,
		BackgroundColor: rl.DarkGray,
		Direction:       gui.SectionDirectionHorizontal,
		Children: []gui.GUIElement{
			&gui.Button{
				InnerPadding:    0,
				BackgroundColor: rl.Blue,
			},
			&gui.Button{
				InnerPadding:    0,
				BackgroundColor: rl.Red,
			},
			&gui.Section{
				InnerPadding:    10,
				BackgroundColor: rl.DarkGray,
				Direction:       gui.SectionDirectionVertical,
				Children: []gui.GUIElement{
					&gui.Button{
						InnerPadding:    0,
						BackgroundColor: rl.Blue,
					},
					&gui.Button{
						InnerPadding:    0,
						BackgroundColor: rl.Red,
					},
					&gui.Button{
						InnerPadding:    0,
						BackgroundColor: rl.Green,
					},
				},
			},
		},
	}

	for !rl.WindowShouldClose() {
		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)

		section.Draw(0, 0, int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight()))

		rl.DrawFPS(10, 10)

		rl.EndDrawing()
	}
}
