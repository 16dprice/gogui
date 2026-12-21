package main

import (
	"project2/gui"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func main() {
	rl.SetConfigFlags(rl.FlagWindowResizable | rl.FlagVsyncHint)
	rl.SetTargetFPS(60)

	rl.InitWindow(800, 600, "text input scene")
	defer rl.CloseWindow()

	button := &gui.Button{
		InnerPadding:    0,
		BackgroundColor: rl.SkyBlue,
		OnClick: func(b *gui.Button) {
			switch b.BackgroundColor {
			case rl.SkyBlue:
				b.BackgroundColor = rl.Red
			case rl.Red:
				b.BackgroundColor = rl.SkyBlue
			}
		},
	}

	for !rl.WindowShouldClose() {
		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)

		button.Draw(50, 50, 200, 100)

		rl.DrawFPS(10, 10)

		rl.EndDrawing()
	}
}
