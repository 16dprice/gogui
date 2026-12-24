package gui

import (
	"image/color"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type Cell struct {
	BaseGUIElement

	InnerPadding    int32
	BackgroundColor color.RGBA
	Text            string
	Font            rl.Font
	FontSize        int32
	TextColor       color.RGBA
	CursorColor     color.RGBA
	Outlined        bool
	OutlineColor    color.RGBA

	isFocused       bool
	currentTopLeftX int32
	currentTopLeftY int32
	currentWidth    int32
	currentHeight   int32
}

func (c *Cell) getDrawRec() rl.Rectangle {
	return rl.NewRectangle(
		float32(c.currentTopLeftX),
		float32(c.currentTopLeftY),
		float32(c.currentWidth),
		float32(c.currentHeight),
	)
}

func (c *Cell) getOutlineRec() rl.Rectangle {
	return rl.NewRectangle(
		float32(c.currentTopLeftX)-1,
		float32(c.currentTopLeftY)-1,
		float32(c.currentWidth)+2,
		float32(c.currentHeight)+2,
	)
}

func (c *Cell) Update(
	x, y, width, height int32,
) {
	c.currentTopLeftX = x
	c.currentTopLeftY = y
	c.currentWidth = width
	c.currentHeight = height

	if isClicked(c.getDrawRec()) {
		c.isFocused = true
	} else if isAnythingClicked() {
		c.isFocused = false
	}

	if isMouseOverRec(c.getDrawRec()) {
		rl.SetMouseCursor(rl.MouseCursorIBeam)
	}

	if c.isFocused {
		key := rl.GetCharPressed()
		for key > 0 {
			if key >= 32 && key <= 125 {
				c.Text += string(key)
			}
			key = rl.GetCharPressed()
		}

		if rl.IsKeyPressed(rl.KeyBackspace) || rl.IsKeyPressedRepeat(rl.KeyBackspace) {
			if len(c.Text) > 0 {
				c.Text = c.Text[:len(c.Text)-1]
			}
		}
		if rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressedRepeat(rl.KeyEnter) {
			c.Text += "\n"
		}
		if rl.IsKeyPressed(rl.KeyTab) || rl.IsKeyPressedRepeat(rl.KeyTab) {
			c.Text += "\t"
		}
	}
}

func (c *Cell) Draw() {
	if c.Outlined {
		rl.DrawRectangleRec(c.getOutlineRec(), c.OutlineColor)
	}

	textInputRec := c.getDrawRec()
	rl.DrawRectangleRec(textInputRec, c.BackgroundColor)

	var lastHeightOffset int32 = c.InnerPadding
	var heightOffset int32 = lastHeightOffset
	var lastTextWidth int32 = 0
	spacing := float32(c.FontSize) / 10

	textLines := strings.SplitAfter(c.Text, "\n")
	for i, textLine := range textLines {
		candidates := wordWrapCandidates(textLine)
		wordWrapLines := wordWrapLines(candidates, c.currentWidth-2*c.InnerPadding, c.Font, float32(c.FontSize), float32(spacing))

		for i, l := range wordWrapLines {
			textSize := rl.MeasureTextEx(
				c.Font, l, float32(c.FontSize), spacing,
			)

			// don't render outside of text box
			if int32(textSize.Y)+heightOffset > c.currentHeight {
				break
			}

			rl.DrawTextEx(
				c.Font,
				l,
				rl.Vector2{
					X: float32(c.currentTopLeftX + c.InnerPadding),
					Y: float32(c.currentTopLeftY + heightOffset), // heightOffset already has inner padding included on first pass
				},
				float32(c.FontSize),
				spacing,
				c.TextColor,
			)

			lastTextWidth = int32(textSize.X)
			lastHeightOffset = heightOffset

			if i != len(wordWrapLines)-1 {
				heightOffset += c.FontSize
			}
		}

		if i != len(textLines)-1 {
			heightOffset += c.FontSize
			lastHeightOffset = heightOffset
		}
	}

	if c.isFocused {
		rl.DrawRectangle(
			c.currentTopLeftX+c.InnerPadding+lastTextWidth+2, c.currentTopLeftY+lastHeightOffset,
			2, c.FontSize,
			c.CursorColor,
		)
	}
}
