package gui

import (
	"image/color"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type TextInput struct {
	InnerPadding    int32
	BackgroundColor color.RGBA
	Text            string
	FontSize        int32
	TextColor       color.RGBA

	isFocused       bool
	currentTopLeftX int32
	currentTopLeftY int32
	currentWidth    int32
	currentHeight   int32
}

func (ti *TextInput) getDrawRec() rl.Rectangle {
	return rl.NewRectangle(
		float32(ti.currentTopLeftX),
		float32(ti.currentTopLeftY),
		float32(ti.currentWidth),
		float32(ti.currentHeight),
	)
}

func (ti *TextInput) Update(
	x, y, width, height int32,
) {
	ti.currentTopLeftX = x
	ti.currentTopLeftY = y
	ti.currentWidth = width
	ti.currentHeight = height

	if isClicked(ti.getDrawRec()) {
		ti.isFocused = true
	} else if isAnythingClicked() {
		ti.isFocused = false
	}

	if isMouseOverRec(ti.getDrawRec()) {
		rl.SetMouseCursor(rl.MouseCursorIBeam)
	}

	if ti.isFocused {
		key := rl.GetCharPressed()
		for key > 0 {
			if key >= 32 && key <= 125 {
				ti.Text += string(key)
			}
			key = rl.GetCharPressed()
		}

		if rl.IsKeyPressed(rl.KeyBackspace) || rl.IsKeyPressedRepeat(rl.KeyBackspace) {
			if len(ti.Text) > 0 {
				ti.Text = ti.Text[:len(ti.Text)-1]
			}
		}
	}
}

func (ti *TextInput) Draw() {
	textInputRec := ti.getDrawRec()
	rl.DrawRectangleRec(textInputRec, ti.BackgroundColor)

	candidates := wordWrapCandidates(ti.Text)
	lines := wordWrapLines(candidates, ti.currentWidth-2*ti.InnerPadding, ti.FontSize)

	heightOffset := ti.InnerPadding
	var lastHeightOffset int32 = 0
	var lastTextWidth int32 = 0
	for _, l := range lines {
		spacing := float32(ti.FontSize) / 10
		textSize := rl.MeasureTextEx(
			rl.GetFontDefault(), l, float32(ti.FontSize), spacing,
		)

		// don't render outside of text box
		if int32(textSize.Y)+heightOffset > ti.currentHeight {
			break
		}

		rl.DrawText(
			l,
			ti.currentTopLeftX+ti.InnerPadding, ti.currentTopLeftY+heightOffset, // heightOffset already has inner padding included on first pass
			ti.FontSize, ti.TextColor,
		)

		lastTextWidth = int32(textSize.X)
		lastHeightOffset = heightOffset

		heightOffset += int32(textSize.Y)
	}

	if ti.isFocused {
		rl.DrawText(
			"|",
			ti.currentTopLeftX+ti.InnerPadding+lastTextWidth, ti.currentTopLeftY+lastHeightOffset,
			ti.FontSize, rl.Black,
		)
	}
}
