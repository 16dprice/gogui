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

	textInput := gui.TextInput{
		InnerPadding:    5,
		BackgroundColor: rl.White,
		Text:            "FIRST TEXT   TEST WEEEEEEEEEE",
		FontSize:        30,
		TextColor:       rl.Red,
	}

	for !rl.WindowShouldClose() {
		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)

		textInput.Draw(50, 50, 400, 100)

		rl.DrawFPS(10, 10)

		rl.EndDrawing()
	}
}
