package main

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"

	"project2/gui"
)

func main() {
	rl.SetConfigFlags(rl.FlagWindowResizable | rl.FlagVsyncHint)
	rl.InitWindow(800, 600, "Basic scene")
	defer rl.CloseWindow()

	section := gui.NewSection(
		20,
		rl.DarkGray,
		gui.SectionDirectionHorizontal,
		[]gui.GUIElement{
			&gui.Button{
				InnerPadding:    0,
				BackgroundColor: rl.Blue,
			},
			&gui.Button{
				InnerPadding:    0,
				BackgroundColor: rl.Red,
			},
			gui.NewSection(
				10,
				rl.DarkGray,
				gui.SectionDirectionVertical,
				[]gui.GUIElement{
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
			),
		},
	)

	fmt.Printf("%+v\n", section)

	for !rl.WindowShouldClose() {
		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)

		section.Draw(0, 0, int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight()))

		rl.EndDrawing()
	}
}
