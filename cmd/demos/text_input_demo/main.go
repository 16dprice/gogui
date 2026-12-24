package main

import (
	"project2/gui"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func main() {
	rl.SetConfigFlags(rl.FlagWindowResizable | rl.FlagVsyncHint)
	rl.SetTargetFPS(60)

	rl.InitWindow(800, 600, "Text Input Demo")
	defer rl.CloseWindow()

	textInput := gui.TextInput{
		InnerPadding:    5,
		BackgroundColor: rl.White,
		Text:            "FIRST TEXT",
		FontSize:        30,
		TextColor:       rl.Red,
	}

	for !rl.WindowShouldClose() {
		rl.SetMouseCursor(rl.MouseCursorDefault)

		textInput.Update(50, 50, 600, 400)

		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)

		textInput.Draw()

		rl.DrawFPS(10, 10)

		rl.EndDrawing()
	}
}
