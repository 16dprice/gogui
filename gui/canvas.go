package gui

import (
	"image/color"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type GUIElement interface {
	Update()
	Draw(x, y, width, height int32)
}

type SectionDirection int

const (
	SectionDirectionVertical   SectionDirection = iota
	SectionDirectionHorizontal SectionDirection = 1
)

type Section struct {
	InnerPadding    int32
	BackgroundColor color.RGBA
	Direction       SectionDirection
	Children        []GUIElement
}

func (s *Section) Update() {}

func (s *Section) Draw(x, y, width, height int32) {
	rl.DrawRectangle(
		x, y,
		width, height,
		s.BackgroundColor,
	)

	totalAvailableHeight := height - 2*s.InnerPadding
	totalAvailableWidth := width - 2*s.InnerPadding

	if s.Direction == SectionDirectionVertical {
		heightPerChild := float32(totalAvailableHeight) / float32(len(s.Children))

		for idx, child := range s.Children {
			child.Draw(
				x+s.InnerPadding,
				y+int32(idx*int(heightPerChild))+s.InnerPadding,
				totalAvailableWidth,
				int32(heightPerChild),
			)
		}
	} else {
		widthPerChild := float32(totalAvailableWidth) / float32(len(s.Children))

		for idx, child := range s.Children {
			child.Draw(
				x+int32(idx*int(widthPerChild))+s.InnerPadding,
				y+s.InnerPadding,
				int32(widthPerChild),
				totalAvailableHeight,
			)
		}
	}
}

func isMouseOverRec(rec rl.Rectangle) bool {
	mouse := rl.GetMousePosition()
	return rl.CheckCollisionPointRec(mouse, rec)
}

func isClicked(rec rl.Rectangle) bool {
	mouse := rl.GetMousePosition()
	if rl.CheckCollisionPointRec(mouse, rec) {
		if rl.IsMouseButtonPressed(rl.MouseLeftButton) {
			return true
		}
	}

	return false
}

func isAnythingClicked() bool {
	return rl.IsMouseButtonPressed(rl.MouseLeftButton)
}

type Button struct {
	BackgroundColor color.RGBA
	OnClick         func(b *Button)
}

func (b *Button) Update() {}

func (b *Button) Draw(x, y, width, height int32) {
	buttonRec := rl.NewRectangle(float32(x), float32(y), float32(width), float32(height))
	rl.DrawRectangleRec(buttonRec, b.BackgroundColor)

	if isClicked(buttonRec) {
		b.OnClick(b)
	}
}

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

func (ti *TextInput) Update() {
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

func (ti *TextInput) Draw(x, y, width, height int32) {
	ti.currentTopLeftX = x
	ti.currentTopLeftY = y
	ti.currentWidth = width
	ti.currentHeight = height

	textInputRec := ti.getDrawRec()
	rl.DrawRectangleRec(textInputRec, ti.BackgroundColor)

	candidates := wordWrapCandidates(ti.Text)
	lines := wordWrapLines(candidates, width-2*ti.InnerPadding, ti.FontSize)

	heightOffset := ti.InnerPadding
	var lastHeightOffset int32 = 0
	var lastTextWidth int32 = 0
	for _, l := range lines {
		spacing := float32(ti.FontSize) / 10
		textSize := rl.MeasureTextEx(
			rl.GetFontDefault(), l, float32(ti.FontSize), spacing,
		)

		// don't render outside of text box
		if int32(textSize.Y)+heightOffset > height {
			break
		}

		rl.DrawText(
			l,
			x+ti.InnerPadding, y+heightOffset, // heightOffset already has inner padding included on first pass
			ti.FontSize, ti.TextColor,
		)

		lastTextWidth = int32(textSize.X)
		lastHeightOffset = heightOffset

		heightOffset += int32(textSize.Y)
	}

	if ti.isFocused {
		rl.DrawText(
			"|",
			x+ti.InnerPadding+lastTextWidth, y+lastHeightOffset,
			ti.FontSize, rl.Black,
		)
	}
}

// This function returns the lines that should be rendered.
// This function assumes that each candidate is not longer
// than the width that is given.
func wordWrapLines(
	candidates []string,
	width int32,
	fontSize int32,
) []string {
	lines := []string{""}
	currentLineIdx := 0

	for _, c := range candidates {
		nextLine := lines[currentLineIdx] + c
		nextLineWidth := rl.MeasureText(nextLine, fontSize)

		// If the line plus the candidate is longer than our allowed width, put it
		// on a new line. Else, the current line gets updated with the candidate.
		if nextLineWidth > width {
			currentLineIdx += 1
			lines = append(lines, c)
		} else {
			lines[currentLineIdx] = nextLine
		}
	}

	return lines
}

// This function will return an array of strings
// where each string in the array is determined to
// a place where a wrap can happen.
func wordWrapCandidates(
	text string,
) []string {
	splits := strings.SplitAfter(text, " ")
	return splits
}
