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
		int32(rl.GetScreenWidth()),
		int32(rl.GetScreenHeight()),
		20,
		rl.DarkGray,
		gui.SectionDirectionHorizontal,
		[]gui.Button{
			{
				InnerPadding:    0,
				BackgroundColor: rl.Blue,
			},
			{
				InnerPadding:    0,
				BackgroundColor: rl.Red,
			},
			{
				InnerPadding:    0,
				BackgroundColor: rl.Green,
			},
		},
	)

	fmt.Printf("%+v\n", section)

	for !rl.WindowShouldClose() {
		section.ParentWidth = int32(rl.GetScreenWidth())
		section.ParentHeight = int32(rl.GetScreenHeight())

		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)

		section.Draw(0, 0)

		rl.EndDrawing()
	}
}
