package gui

import (
	"image/color"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type TextInput struct {
	BaseGUIElement

	InnerPadding    int32
	BackgroundColor color.RGBA
	Text            string
	Font            rl.Font
	FontSize        int32
	TextColor       color.RGBA
	CursorColor     color.RGBA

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
		if rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressedRepeat(rl.KeyEnter) {
			ti.Text += "\n"
		}
		if rl.IsKeyPressed(rl.KeyTab) || rl.IsKeyPressedRepeat(rl.KeyTab) {
			ti.Text += "\t"
		}
	}
}

func (ti *TextInput) Draw() {
	textInputRec := ti.getDrawRec()
	rl.DrawRectangleRec(textInputRec, ti.BackgroundColor)

	var lastHeightOffset int32 = ti.InnerPadding
	var heightOffset int32 = lastHeightOffset
	var lastTextWidth int32 = 0
	spacing := float32(ti.FontSize) / 10

	textLines := strings.SplitAfter(ti.Text, "\n")
	for i, textLine := range textLines {
		candidates := wordWrapCandidates(textLine)
		wordWrapLines := wordWrapLines(candidates, ti.currentWidth-2*ti.InnerPadding, ti.Font, float32(ti.FontSize), float32(spacing))

		for i, l := range wordWrapLines {
			textSize := rl.MeasureTextEx(
				ti.Font, l, float32(ti.FontSize), spacing,
			)

			// don't render outside of text box
			if int32(textSize.Y)+heightOffset > ti.currentHeight {
				break
			}

			rl.DrawTextEx(
				ti.Font,
				l,
				rl.Vector2{
					X: float32(ti.currentTopLeftX + ti.InnerPadding),
					Y: float32(ti.currentTopLeftY + heightOffset), // heightOffset already has inner padding included on first pass
				},
				float32(ti.FontSize),
				spacing,
				ti.TextColor,
			)

			lastTextWidth = int32(textSize.X)
			lastHeightOffset = heightOffset

			if i != len(wordWrapLines)-1 {
				heightOffset += ti.FontSize
			}
		}

		if i != len(textLines)-1 {
			heightOffset += ti.FontSize
			lastHeightOffset = heightOffset
		}
	}

	if ti.isFocused {
		rl.DrawRectangle(
			ti.currentTopLeftX+ti.InnerPadding+lastTextWidth+2, ti.currentTopLeftY+lastHeightOffset,
			4, ti.FontSize,
			ti.CursorColor,
		)
	}
}
